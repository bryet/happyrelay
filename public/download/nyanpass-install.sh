#!/usr/bin/env bash
set -euo pipefail
umask 077

ROOT_DIR=/opt/hyperrelay
APP_DIR="$ROOT_DIR/node"
BIN_DIR="$APP_DIR/bin"
CONFIG_DIR="$APP_DIR/config"
KEY_DIR="$APP_DIR/keys"
CERT_DIR="$APP_DIR/certs"
SERVICE_DIR="$APP_DIR/systemd"
ENV_FILE="$CONFIG_DIR/node.env"
UNIT_FILE="$SERVICE_DIR/hyperrelay-node.service"
SYSTEM_UNIT_FILE=/etc/systemd/system/hyperrelay-node.service
READ_UNIT_FILE="$UNIT_FILE"
[[ -r "$READ_UNIT_FILE" ]] || READ_UNIT_FILE="$SYSTEM_UNIT_FILE"
READ_ENV_FILE="$CONFIG_DIR/node.env"
[[ -r "$READ_ENV_FILE" ]] || READ_ENV_FILE=/etc/hyperrelay/node.env
KEY_FILE="$KEY_DIR/release-signing.pub"
CA_BUNDLE="$CERT_DIR/node-ca-bundle.crt"
SERVICE=hyperrelay-node.service

fail() { printf '错误: %s\n' "$*" >&2; exit 1; }
usage() {
    printf '%s\n' '用法: hyperrelay-install.sh [-o|--inbound] -t TOKEN -u MASTER_URL'
    printf '%s\n' '可选: --public-key FILE --public-key-sha256 SHA256 --ca-cert FILE'
    printf '%s\n' '      --state-dir DIR --allow-targets CIDRS --ws-port PORT --tunnel-type TYPE'
    printf '%s\n' '      --trust-private-network --no-trust-private-network --mode preserve|1|2'
}
value_required() { [[ $# -ge 2 && -n "$2" && "$2" != -* ]] || fail "$1 缺少参数"; }
read_saved() {
    local file="$1" key="$2" line value
    [[ -r "$file" ]] || return 0
    while IFS= read -r line; do
        [[ "$line" == "$key="* ]] || continue
        value=${line#*=}
        value=${value#\"}; value=${value%\"}
        value=${value#\'}; value=${value%\'}
        printf '%s' "$value"
        return
    done < "$file"
}
previous_setting() {
    local key="$1" fallback="$2" value
    value=$(read_saved "$READ_ENV_FILE" "$key")
    if [[ -z "$value" && -r "$READ_UNIT_FILE" ]]; then
        value=$(sed -nE "s/^Environment=\"?$key=([01])\"?$/\1/p" "$READ_UNIT_FILE" | head -n 1)
    fi
    printf '%s' "${value:-$fallback}"
}

[[ $(id -u) == 0 ]] || fail '需要 root 权限，请使用 sudo 或切换到 root'
[[ $(uname -s) == Linux ]] || fail '目前仅支持 Linux systemd 节点'
for command in systemctl openssl install mktemp flock sha256sum od tr grep sed awk cp mv; do
    command -v "$command" >/dev/null || fail "缺少命令: $command"
done

TOKEN=''
URL=''
OUTBOUND=$(read_saved "$READ_ENV_FILE" NODE_OUTBOUND)
if [[ -z "$OUTBOUND" ]]; then
    OUTBOUND=0
    if [[ -r "$READ_UNIT_FILE" ]] && grep -Eq '^ExecStart=.*[[:space:]]-o([[:space:]]|$)' "$READ_UNIT_FILE"; then OUTBOUND=1; fi
fi
TRUST_DEFAULT=0
if [[ -r "$READ_UNIT_FILE" ]] && grep -Eq '^ExecStart=.*[[:space:]]-trust-private-network([[:space:]]|$)' "$READ_UNIT_FILE"; then TRUST_DEFAULT=1; fi
TRUST_PRIVATE=${HYPERRELAY_TRUST_PRIVATE_NETWORK:-$(previous_setting HYPERRELAY_TRUST_PRIVATE_NETWORK "$TRUST_DEFAULT")}
ALLOW_TARGETS=${HYPERRELAY_ALLOW_TARGETS:-$(read_saved "$READ_ENV_FILE" HYPERRELAY_ALLOW_TARGETS)}
STATE_DIR=${HYPERRELAY_STATE_DIR:-}
DATA_MIGRATE_FROM=""
STATE_EXPLICIT=0
[[ -z "$STATE_DIR" ]] || STATE_EXPLICIT=1
PUBLIC_KEY=${HYPERRELAY_RELEASE_PUBLIC_KEY:-$KEY_FILE}
KEY_EXPLICIT=0
[[ -z "${HYPERRELAY_RELEASE_PUBLIC_KEY:-}" ]] || KEY_EXPLICIT=1
KEY_SHA256=''
CA_CERT=${HYPERRELAY_CA_CERT:-}
NET_MODE=${NET_MODE:-preserve}
OFFLINE_DIR=''
WS_PORT=${HYPERRELAY_WS_PORT:-$(read_saved "$READ_ENV_FILE" HYPERRELAY_WS_PORT)}
TUNNEL_TYPE=${HYPERRELAY_TUNNEL_TYPE:-$(read_saved "$READ_ENV_FILE" HYPERRELAY_TUNNEL_TYPE)}
if [[ -r "$READ_UNIT_FILE" ]]; then
    [[ -n "$ALLOW_TARGETS" ]] || ALLOW_TARGETS=$(sed -nE 's/^ExecStart=.*[[:space:]]--?allow-targets[[:space:]]+([^[:space:]]+).*/\1/p' "$READ_UNIT_FILE" | head -n 1)
    [[ -n "$WS_PORT" ]] || WS_PORT=$(sed -nE 's/^ExecStart=.*[[:space:]]--?ws-port[[:space:]]+([0-9]+).*/\1/p' "$READ_UNIT_FILE" | head -n 1)
    [[ -n "$TUNNEL_TYPE" ]] || TUNNEL_TYPE=$(sed -nE 's/^ExecStart=.*[[:space:]]--?tunnel-type[[:space:]]+([a-zA-Z0-9_-]+).*/\1/p' "$READ_UNIT_FILE" | head -n 1)
fi
UPDATE_DEFAULT=1
[[ ! -e "$READ_UNIT_FILE" ]] || UPDATE_DEFAULT=0
REMOTE_UPDATE=${HYPERRELAY_REMOTE_UPDATE:-$(previous_setting HYPERRELAY_REMOTE_UPDATE "$UPDATE_DEFAULT")}
REMOTE_TERMINAL=${HYPERRELAY_REMOTE_TERMINAL:-$(previous_setting HYPERRELAY_REMOTE_TERMINAL 0)}

# Older console commands passed this unused positional argument.
if [[ "${1:-}" == rel_nodeclient ]]; then shift; fi
while (($#)); do
    case "$1" in
        -t) value_required "$@"; TOKEN=$2; shift 2 ;;
        -u) value_required "$@"; URL=$2; shift 2 ;;
        -o) OUTBOUND=1; shift ;;
        --inbound) OUTBOUND=0; shift ;;
        --trust-private-network) TRUST_PRIVATE=1; shift ;;
        --no-trust-private-network) TRUST_PRIVATE=0; shift ;;
        --allow-targets|-allow-targets)
            [[ $# -ge 2 ]] || fail "$1 缺少参数"; ALLOW_TARGETS=$2; shift 2 ;;
        --state-dir|-state-dir) value_required "$@"; STATE_DIR=$2; STATE_EXPLICIT=1; shift 2 ;;
        --public-key) value_required "$@"; PUBLIC_KEY=$2; KEY_EXPLICIT=1; shift 2 ;;
        --public-key-sha256) value_required "$@"; KEY_SHA256=$2; shift 2 ;;
        --ca-cert|-ca-cert|--cacert) value_required "$@"; CA_CERT=$2; shift 2 ;;
        --ws-port|-ws-port) value_required "$@"; WS_PORT=$2; shift 2 ;;
        --tunnel-type|-tunnel-type) value_required "$@"; TUNNEL_TYPE=$2; shift 2 ;;
        --mode|-m) value_required "$@"; NET_MODE=$2; shift 2 ;;
        --offline-directory) value_required "$@"; OFFLINE_DIR=$2; shift 2 ;;
        --help|-h) usage; exit 0 ;;
        *) fail "未知参数: $1" ;;
    esac
done

[[ "$TOKEN" =~ ^[a-zA-Z0-9_][a-zA-Z0-9_-]*$ && "$URL" =~ ^https?://[][a-zA-Z0-9._:/-]+$ ]] || { usage >&2; exit 1; }
URL="${URL%/}"
[[ "$URL" == https://* || "$TRUST_PRIVATE" == 1 ]] || fail 'HTTP 连接需显式指定 --trust-private-network；公网部署请使用 HTTPS'
[[ -z "$ALLOW_TARGETS" || "$ALLOW_TARGETS" =~ ^[0-9a-fA-F.:/@,]+$ ]] || fail '--allow-targets 格式无效'
[[ -z "$KEY_SHA256" || "$KEY_SHA256" =~ ^[0-9a-fA-F]{64}$ ]] || fail '公钥 SHA-256 格式无效'
[[ "$NET_MODE" == preserve || "$NET_MODE" == 1 || "$NET_MODE" == 2 ]] || fail '--mode 仅支持 preserve、1 或 2'
for flag in "$OUTBOUND" "$TRUST_PRIVATE" "$REMOTE_UPDATE" "$REMOTE_TERMINAL"; do
    [[ "$flag" == 0 || "$flag" == 1 ]] || fail '节点开关必须为 0 或 1'
done
[[ -z "$TUNNEL_TYPE" || "$TUNNEL_TYPE" =~ ^[a-zA-Z0-9_-]+$ ]] || fail '隧道协议格式无效'
if [[ -n "$WS_PORT" ]]; then
    [[ "$WS_PORT" =~ ^[0-9]{1,5}$ ]] && ((10#$WS_PORT >= 1 && 10#$WS_PORT <= 65535)) || fail '隧道端口必须为 1-65535'
    WS_PORT=$((10#$WS_PORT))
fi
case "$(uname -m)" in
    x86_64|amd64) ARCH=amd64; ELF_MACHINE=62 ;;
    aarch64|arm64) ARCH=arm64; ELF_MACHINE=183 ;;
    *) fail '不支持此系统架构' ;;
esac

PREVIOUS_STATE=$(read_saved "$READ_ENV_FILE" HYPERRELAY_STATE_DIR)
if [[ -z "$PREVIOUS_STATE" && -r "$READ_UNIT_FILE" ]] && grep -q -- '-state-dir' "$READ_UNIT_FILE"; then
    PREVIOUS_STATE=$(sed -nE 's/^ExecStart=.*--?state-dir[[:space:]]+([^[:space:]]+).*/\1/p' "$READ_UNIT_FILE" | head -n 1)
    PREVIOUS_STATE=${PREVIOUS_STATE#\"}; PREVIOUS_STATE=${PREVIOUS_STATE%\"}
    [[ "$PREVIOUS_STATE" == /* ]] || fail '无法解析旧服务的 journal 目录，请先核对现有配置'
fi
if [[ "$STATE_EXPLICIT" != 1 ]]; then
    if [[ -n "$PREVIOUS_STATE" && "$PREVIOUS_STATE" != "$APP_DIR"/* ]]; then
        DATA_MIGRATE_FROM="$PREVIOUS_STATE"
        STATE_DIR="$APP_DIR/data/state"
    else
        STATE_DIR="$PREVIOUS_STATE"
    fi
fi
[[ -z "$STATE_DIR" || "$STATE_DIR" =~ ^/[a-zA-Z0-9_./:-]+$ ]] || fail '--state-dir 必须为不含空格的绝对路径'
if [[ "$STATE_EXPLICIT" == 1 && -e "$READ_UNIT_FILE" && "$STATE_DIR" != "$PREVIOUS_STATE" ]]; then
    [[ -f "$STATE_DIR/traffic.json" && -f "$STATE_DIR/traffic.owner.json" ]] || fail '更换 journal 目录前，请先停服并使用 node traffic-migrate 显式迁移'
    if [[ -n "$PREVIOUS_STATE" && -f "$PREVIOUS_STATE/traffic.json" ]]; then
        grep -Eq '"migration"[[:space:]]*:[[:space:]]*1' "$PREVIOUS_STATE/traffic.json" || fail '旧 journal 尚未完成显式迁移'
    fi
fi

install -d "$ROOT_DIR"
exec 9>"$ROOT_DIR/.node-install.lock"
flock -n 9 || fail '另一项节点安装正在进行'
STAGE=$(mktemp -d "$ROOT_DIR/.node-install.XXXXXXXX")
BACKUP="$STAGE/backup"
mkdir "$BACKUP"
CHANGING=0
WAS_ACTIVE=0
WAS_ENABLED=0
systemctl is-active --quiet "$SERVICE" && WAS_ACTIVE=1
systemctl is-enabled --quiet "$SERVICE" && WAS_ENABLED=1
TARGETS=("$BIN_DIR/node" "$UNIT_FILE" "$ENV_FILE" "$KEY_FILE" "$CA_BUNDLE" "$SYSTEM_UNIT_FILE")
DATA_MOVED=0
LEGACY_BINARY=0
cleanup() {
    local status=$? index rollback_failed=0
    set +e
    if ((status != 0 && CHANGING == 1)); then
        printf '%s\n' '安装失败，正在恢复原二进制与服务配置；journal 保留。' >&2
        systemctl stop "$SERVICE" >/dev/null 2>&1 || rollback_failed=1
        if ((WAS_ENABLED == 0)); then systemctl disable "$SERVICE" >/dev/null 2>&1 || true; fi
        if ((DATA_MOVED == 1)); then
            "$STAGE/node" traffic-migrate --from "$STATE_DIR" --to "$DATA_MIGRATE_FROM" >/dev/null 2>&1 || rollback_failed=1
        fi
        for index in "${!TARGETS[@]}"; do
            if [[ -e "$BACKUP/$index" || -L "$BACKUP/$index" ]]; then
                rm -f -- "${TARGETS[$index]}"
                cp -a -- "$BACKUP/$index" "${TARGETS[$index]}" || rollback_failed=1
            else
                rm -f -- "${TARGETS[$index]}"
            fi
        done
        if ((LEGACY_BINARY == 1 && DATA_MOVED == 0)) && [[ -d "$APP_DIR/data" ]] && [[ -n "$(find "$APP_DIR/data" -name traffic.json -print -quit)" ]]; then
            # Runtime adoption may have transferred a default legacy journal.
            # Keep the new state and recovery binary instead of deleting it.
            rollback_failed=1
        fi
        if ((LEGACY_BINARY == 1 && rollback_failed == 0)); then
            rm -rf -- "$APP_DIR"
            mv "$STAGE/legacy-node" "$APP_DIR" || rollback_failed=1
        fi
        systemctl daemon-reload >/dev/null 2>&1 || rollback_failed=1
        if ((WAS_ACTIVE == 1)); then systemctl start "$SERVICE" >/dev/null 2>&1 || rollback_failed=1; fi
    fi
    if ((rollback_failed == 1)); then
        printf '恢复未完全成功，请保留并检查备份目录: %s\n' "$BACKUP" >&2
    else
        rm -rf -- "$STAGE"
    fi
}
trap cleanup EXIT

CURL_CA_ARGS=()
[[ -r "$KEY_FILE" || "$KEY_EXPLICIT" == 1 || ! -r /etc/hyperrelay/release-signing.pub ]] || PUBLIC_KEY=/etc/hyperrelay/release-signing.pub
if [[ -n "$CA_CERT" ]]; then
    [[ -r "$CA_CERT" ]] && openssl x509 -in "$CA_CERT" -noout >/dev/null 2>&1 || fail 'CA 证书不存在或无效'
    for bundle in /etc/ssl/certs/ca-certificates.crt /etc/pki/tls/certs/ca-bundle.crt; do
        if [[ -r "$bundle" ]]; then cat "$bundle" > "$STAGE/ca-bundle.crt"; break; fi
    done
    cat "$CA_CERT" >> "$STAGE/ca-bundle.crt"
    CURL_CA_ARGS=(--cacert "$STAGE/ca-bundle.crt")
elif [[ -r "$CA_BUNDLE" ]]; then
    cp "$CA_BUNDLE" "$STAGE/ca-bundle.crt"
    CURL_CA_ARGS=(--cacert "$STAGE/ca-bundle.crt")
elif [[ -r "$CERT_DIR/master-ca.crt" || -r /etc/hyperrelay/master-ca.crt ]]; then
    legacy_ca="$CERT_DIR/master-ca.crt"
    [[ -r "$legacy_ca" ]] || legacy_ca=/etc/hyperrelay/master-ca.crt
    for bundle in /etc/ssl/certs/ca-certificates.crt /etc/pki/tls/certs/ca-bundle.crt; do
        if [[ -r "$bundle" ]]; then cat "$bundle" > "$STAGE/ca-bundle.crt"; break; fi
    done
    cat "$legacy_ca" >> "$STAGE/ca-bundle.crt"
    CURL_CA_ARGS=(--cacert "$STAGE/ca-bundle.crt")
fi
download() {
    command -v curl >/dev/null || fail '在线下载需要 curl'
    local protocol='=https'
    [[ "$URL" == https://* ]] || protocol='=http'
    curl "${CURL_CA_ARGS[@]}" --proto "$protocol" --fail --silent --show-error \
        --connect-timeout 10 --max-time 120 --retry 2 "$1" -o "$2"
}

if [[ -r "$PUBLIC_KEY" ]]; then
    cp -- "$PUBLIC_KEY" "$STAGE/release-signing.pub"
elif ((KEY_EXPLICIT == 1)); then
    fail '显式指定的可信签名公钥不存在'
elif [[ "$URL" == https://* ]]; then
    # First installs fetch their trust anchor over verified HTTPS, including
    # installs whose node binary/signature are supplied by an offline archive.
    download "$URL/download/release-signing.pub" "$STAGE/release-signing.pub"
elif [[ -n "$OFFLINE_DIR" ]]; then
    [[ -n "$KEY_SHA256" && -r "$OFFLINE_DIR/release-signing.pub" ]] || fail '首次安装无法通过 HTTP 自动建立信任，请使用 HTTPS 主控'
    cp -- "$OFFLINE_DIR/release-signing.pub" "$STAGE/release-signing.pub"
else
    fail '首次安装无法通过 HTTP 自动建立信任，请使用 HTTPS 主控'
fi
openssl pkey -pubin -in "$STAGE/release-signing.pub" -noout >/dev/null 2>&1 || fail '签名公钥无效'
if [[ -n "$KEY_SHA256" ]]; then
    ACTUAL_KEY_SHA=$(sha256sum "$STAGE/release-signing.pub" | awk '{print $1}')
    [[ "$ACTUAL_KEY_SHA" == "${KEY_SHA256,,}" ]] || fail '签名公钥 SHA-256 不匹配'
fi

if [[ -n "$OFFLINE_DIR" ]]; then
    [[ "$OFFLINE_DIR" == /* ]] || fail '离线目录必须为绝对路径'
    cp -- "$OFFLINE_DIR/rel_nodeclient" "$STAGE/node"
    cp -- "$OFFLINE_DIR/rel_nodeclient.sig" "$STAGE/node.sig"
else
    download "$URL/download/node_linux_$ARCH" "$STAGE/node"
    download "$URL/download/node_linux_$ARCH.sig" "$STAGE/node.sig"
fi
openssl dgst -sha256 -verify "$STAGE/release-signing.pub" -signature "$STAGE/node.sig" "$STAGE/node" || fail '节点签名校验失败'
MAGIC=$(od -An -tx1 -N4 "$STAGE/node" | tr -d ' \n')
MACHINE=$(od -An -tu2 -j18 -N2 "$STAGE/node" | tr -d ' \n')
[[ "$MAGIC" == 7f454c46 && "$MACHINE" == "$ELF_MACHINE" ]] || fail '节点程序与本机 Linux 架构不匹配'
chmod 0755 "$STAGE/node"

# Carry forward unrelated environment settings, including direct resource limits.
if [[ -r "$READ_ENV_FILE" ]]; then
    grep -Ev '^(NODE_TOKEN|MASTER_URL|NODE_OUTBOUND|HYPERRELAY_TRUST_PRIVATE_NETWORK|HYPERRELAY_ALLOW_TARGETS|HYPERRELAY_STATE_DIR|HYPERRELAY_WS_PORT|HYPERRELAY_TUNNEL_TYPE|HYPERRELAY_REMOTE_UPDATE|HYPERRELAY_REMOTE_TERMINAL|HYPERRELAY_RELEASE_PUBLIC_KEY|SSL_CERT_FILE)=' "$READ_ENV_FILE" > "$STAGE/node.env" || {
        status=$?; ((status == 1)) || fail '无法读取原节点环境配置'
    }
fi
{
    printf 'NODE_TOKEN="%s"\nMASTER_URL="%s"\n' "$TOKEN" "$URL"
    printf 'NODE_OUTBOUND="%s"\nHYPERRELAY_TRUST_PRIVATE_NETWORK="%s"\n' "$OUTBOUND" "$TRUST_PRIVATE"
    printf 'HYPERRELAY_ALLOW_TARGETS="%s"\nHYPERRELAY_STATE_DIR="%s"\n' "$ALLOW_TARGETS" "$STATE_DIR"
    printf 'HYPERRELAY_WS_PORT="%s"\nHYPERRELAY_TUNNEL_TYPE="%s"\n' "$WS_PORT" "$TUNNEL_TYPE"
    printf 'HYPERRELAY_REMOTE_UPDATE="%s"\nHYPERRELAY_REMOTE_TERMINAL="%s"\n' "$REMOTE_UPDATE" "$REMOTE_TERMINAL"
    printf 'HYPERRELAY_RELEASE_PUBLIC_KEY="%s"\n' "$KEY_FILE"
    if [[ -f "$STAGE/ca-bundle.crt" ]]; then printf 'SSL_CERT_FILE="%s"\n' "$CA_BUNDLE"; fi
} >> "$STAGE/node.env"
chmod 0600 "$STAGE/node.env"
EXEC_START='ExecStart=/opt/hyperrelay/node/bin/node -t ${NODE_TOKEN} -u ${MASTER_URL}'
[[ "$OUTBOUND" == 0 ]] || EXEC_START+=' -o'
[[ "$TRUST_PRIVATE" == 0 ]] || EXEC_START+=' -trust-private-network'
[[ -z "$ALLOW_TARGETS" ]] || EXEC_START+=' -allow-targets ${HYPERRELAY_ALLOW_TARGETS}'
[[ -z "$WS_PORT" ]] || EXEC_START+=' -ws-port ${HYPERRELAY_WS_PORT}'
[[ -z "$TUNNEL_TYPE" ]] || EXEC_START+=' -tunnel-type ${HYPERRELAY_TUNNEL_TYPE}'
if [[ -r "$READ_UNIT_FILE" ]]; then
    # Preserve user/service limits and other unit settings; replace the managed command.
    awk -v command="$EXEC_START" -v environment="EnvironmentFile=$ENV_FILE" -v remote_update="$REMOTE_UPDATE" -v logfile="$APP_DIR/logs/node.log" '
        function managed() { print environment; print command; print "StandardOutput=append:" logfile; print "StandardError=append:" logfile; if (remote_update == 1) print "Restart=always"; inserted=1 }
        /^\[Service\]$/ { service=1; print; next }
        /^\[/ { if (service) { managed(); service=0 }; print; next }
        service && continuation { continuation=($0 ~ /\\$/); next }
        service && /^ExecStart=/ { continuation=($0 ~ /\\$/); next }
        service && /^Restart=/ && remote_update == 1 { next }
        service && /^(StandardOutput|StandardError)=/ { next }
        service && /^EnvironmentFile=.*\/node.env$/ { next }
        { print }
        END { if (service) managed(); if (!inserted) exit 1 }
    ' "$READ_UNIT_FILE" > "$STAGE/node.service" || fail '旧服务文件缺少有效的 Service 节'
else
    {
        printf '%s\n' '[Unit]' 'Description=HyperRelay Node Agent' 'After=network-online.target' 'Wants=network-online.target'
        printf '%s\n' '' '[Service]' 'Type=simple' 'WorkingDirectory=/opt/hyperrelay/node'
        printf '%s\n' "$EXEC_START" "EnvironmentFile=$ENV_FILE" 'Restart=always' 'RestartSec=5'
        printf '%s\n' 'TimeoutStopSec=60' 'LimitNOFILE=1048576' 'UMask=0077' 'NoNewPrivileges=true'
        printf '%s\n' "StandardOutput=append:$APP_DIR/logs/node.log" "StandardError=append:$APP_DIR/logs/node.log"
        printf '%s\n' '' '[Install]' 'WantedBy=multi-user.target'
    } > "$STAGE/node.service"
fi
atomic_install() {
    local source="$1" target="$2" mode="$3" temporary
    temporary=$(mktemp "$(dirname "$target")/.node-install.XXXXXXXX")
    install -m "$mode" -- "$source" "$temporary"
    mv -f -- "$temporary" "$target"
}
for index in "${!TARGETS[@]}"; do
    if [[ -e "${TARGETS[$index]}" || -L "${TARGETS[$index]}" ]]; then cp -a -- "${TARGETS[$index]}" "$BACKUP/$index"; fi
done
CHANGING=1
if ((WAS_ACTIVE == 1)); then systemctl stop "$SERVICE"; fi
if [[ -f "$APP_DIR" ]]; then
    mv "$APP_DIR" "$STAGE/legacy-node"
    LEGACY_BINARY=1
fi
install -d "$APP_DIR" "$BIN_DIR" "$CONFIG_DIR" "$KEY_DIR" "$CERT_DIR" "$SERVICE_DIR" "$APP_DIR/data" "$APP_DIR/logs"
if [[ -n "$DATA_MIGRATE_FROM" && -f "$DATA_MIGRATE_FROM/traffic.json" ]]; then
    "$STAGE/node" traffic-migrate --from "$DATA_MIGRATE_FROM" --to "$STATE_DIR"
    DATA_MOVED=1
fi
atomic_install "$STAGE/node" "$BIN_DIR/node" 0755
atomic_install "$STAGE/release-signing.pub" "$KEY_FILE" 0644
if [[ -f "$STAGE/ca-bundle.crt" ]]; then atomic_install "$STAGE/ca-bundle.crt" "$CA_BUNDLE" 0644; fi
atomic_install "$STAGE/node.env" "$ENV_FILE" 0600
atomic_install "$STAGE/node.service" "$UNIT_FILE" 0644
ln -sfn "$UNIT_FILE" "$SYSTEM_UNIT_FILE"
systemctl daemon-reload
LOG_OFFSET=0
[[ ! -f "$APP_DIR/logs/node.log" ]] || LOG_OFFSET=$(wc -c < "$APP_DIR/logs/node.log")
STARTED=$(date -u '+%Y-%m-%d %H:%M:%S UTC')
systemctl restart "$SERVICE"
READY=0
for ((attempt=0; attempt<30; attempt++)); do
    if systemctl is-active --quiet "$SERVICE"; then
        if [[ -f "$APP_DIR/logs/node.log" ]] && tail -c "+$((LOG_OFFSET+1))" "$APP_DIR/logs/node.log" | grep -F '鉴权成功！已接入主控' >/dev/null; then READY=1; break; fi
        if ! command -v journalctl >/dev/null; then
            READY=1; break
        fi
        invocation=$(systemctl show "$SERVICE" --property=InvocationID --value)
        if [[ "$invocation" =~ ^[0-9a-f]{32}$ ]]; then
            if journalctl "_SYSTEMD_INVOCATION_ID=$invocation" -o cat --no-pager 2>/dev/null | grep -F '鉴权成功！已接入主控' >/dev/null; then READY=1; break; fi
        elif journalctl -u "$SERVICE" --since "$STARTED" -o cat --no-pager 2>/dev/null | grep -F '鉴权成功！已接入主控' >/dev/null; then
            READY=1; break
        fi
    fi
    sleep 1
done
((READY == 1)) || fail '未确认节点回连，请检查 journalctl -u hyperrelay-node；已恢复原配置'
systemctl enable "$SERVICE"
CHANGING=0

# Global tuning is opt-in; normal deployments use the host's existing policy.
if [[ "$NET_MODE" != preserve ]]; then
    if command -v sysctl >/dev/null; then
        TCP_CC=cubic; QDISC=fq_codel
        if [[ "$NET_MODE" == 2 ]]; then
            command -v modprobe >/dev/null && modprobe tcp_bbr 2>/dev/null || true
            TCP_CC=bbr; QDISC=fq
        fi
        install -d /etc/sysctl.d
        network_config="$CONFIG_DIR/network.conf"
        network_stage=$(mktemp "$CONFIG_DIR/.network.XXXXXXXX")
        if [[ -r "$network_config" ]]; then
            grep -Ev '^[[:space:]]*net\.(core\.default_qdisc|ipv4\.tcp_congestion_control)[[:space:]]*=' "$network_config" > "$network_stage" || {
                status=$?; ((status == 1)) || fail '无法读取原网络配置'
            }
        fi
        printf 'net.core.default_qdisc=%s\nnet.ipv4.tcp_congestion_control=%s\n' "$QDISC" "$TCP_CC" >> "$network_stage"
        chmod 0644 "$network_stage"
        mv -f "$network_stage" "$network_config"
        ln -sfn "$network_config" /etc/sysctl.d/99-hyperrelay-node.conf
        sysctl -p "$network_config" >/dev/null 2>&1 || printf '%s\n' '部分内核调优项不受本机支持，请核对 sysctl 配置。' >&2
    fi
fi
printf 'HyperRelay 节点已安装并启动，主控: %s\n' "$URL"
printf '节点配置: %s（权限 0600）；journal 目录保持原设置。\n' "$ENV_FILE"
