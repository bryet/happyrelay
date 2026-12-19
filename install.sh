#!/bin/bash
set -euo pipefail


REPO="${HAPPYRELAY_REPO:-bryet/happyrelay}"
ROOT_DIR="/opt/happyrelay"
APP_DIR="${ROOT_DIR}/master"
BIN_DIR="${APP_DIR}/bin"
CONFIG_DIR="${APP_DIR}/config"
SERVICE_DIR="${APP_DIR}/systemd"
SECRETS_DIR="${APP_DIR}/keys"
BACKUP_DIR="${APP_DIR}/backups"
PUB_DIR="${APP_DIR}/keys"
DOWNLOAD_DIR="${APP_DIR}/public/download"
SERVICE_NAME="happyrelay-master"
VERSION="${HAPPYRELAY_VERSION:-}"
PORT="${HAPPYRELAY_PORT:-}"
DOMAIN="${HAPPYRELAY_DOMAIN:-}"
TLS_MODE="${HAPPYRELAY_TLS_MODE:-}"
TLS_IP="${HAPPYRELAY_TLS_IP:-}"
ADMIN_USER="${HAPPYRELAY_ADMIN:-admin}"
ADMIN_PASS="${HAPPYRELAY_ADMIN_PASS:-}"
LOCAL_TARBALL="${HAPPYRELAY_TARBALL:-}"
GH_PROXY="${GH_PROXY:-}"
NON_INTERACTIVE=0
WORK_DIR=""

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

log_info()  { echo -e "${CYAN}[happyrelay]${NC} $*"; }
log_ok()    { echo -e "${GREEN}[OK]${NC} $*"; }
log_warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*" >&2; }

usage() {
    cat << 'EOF'
happyrelay Master 一键安装 / 升级脚本

用法:
  bash install.sh [选项]
  bash <(curl -fsSL https://raw.githubusercontent.com/bryet/happyrelay/main/install.sh) [选项]

选项:
  --version <tag>       指定安装版本（如 v1.0.0，默认拉取 GitHub 最新 Release）
  --port <port>         指定主控监听端口（默认 18888）
  --domain <domain>     绑定域名并自动配置 Caddy HTTPS 反向代理（等价 --tls-mode domain）
  --tls-mode <mode>     HTTPS 模式: domain | ip-acme | self-signed | http
  --tls-ip <ip>         配合 ip-acme / self-signed 指定主控 IP（默认自动探测）
  --admin <username>    首次安装管理员用户名（默认 admin）
  --admin-pass <pass>   首次安装管理员密码（默认自动生成 18 位随机强密码）
  --tarball <path>      使用本地主控发布包，节点程序仍从同版本 GitHub Release 下载
  -y, --yes             非交互模式，直接采用参数或默认值
  -h, --help            显示帮助信息

环境变量:
  HAPPYRELAY_REPO        可选自定义发布仓库（默认 bryet/happyrelay）
  GH_PROXY              可选 GitHub 加速代理前缀（如 https://gh-proxy.com）
EOF
}

while [ $# -gt 0 ]; do
    case "$1" in
        --version) VERSION="${2:-}"; shift 2 ;;
        --port) PORT="${2:-}"; shift 2 ;;
        --domain) DOMAIN="${2:-}"; TLS_MODE="domain"; shift 2 ;;
        --tls-mode) TLS_MODE="${2:-}"; shift 2 ;;
        --tls-ip) TLS_IP="${2:-}"; shift 2 ;;
        --admin) ADMIN_USER="${2:-}"; shift 2 ;;
        --admin-pass) ADMIN_PASS="${2:-}"; shift 2 ;;
        --tarball) LOCAL_TARBALL="${2:-}"; shift 2 ;;
        -y|--yes) NON_INTERACTIVE=1; shift ;;
        -h|--help) usage; exit 0 ;;
        *) log_error "未知参数: $1"; usage; exit 1 ;;
    esac
done

if [ "$(id -u)" != "0" ]; then
    log_error "请使用 root 权限执行（例如 sudo bash ...）。"
    exit 1
fi

if ! command -v systemctl >/dev/null 2>&1; then
    log_error "一键安装需要 systemd；当前系统请使用原生二进制并自行配置进程管理。"
    exit 1
fi

proxy_url() {
    local url="$1"
    if [ -n "$GH_PROXY" ]; then
        echo "${GH_PROXY%/}/${url}"
    else
        echo "$url"
    fi
}

detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64) echo "amd64" ;;
        aarch64|arm64) echo "arm64" ;;
        *) log_error "不支持的 CPU 架构: $(uname -m)（仅支持 linux/amd64 与 linux/arm64）"; exit 1 ;;
    esac
}

ensure_deps() {
    local missing=()
    for cmd in curl tar openssl sha256sum od tr install; do
        if ! command -v "$cmd" >/dev/null 2>&1; then
            missing+=("$cmd")
        fi
    done
    if [ ${#missing[@]} -eq 0 ]; then
        return 0
    fi
    log_info "正在安装基础依赖: ${missing[*]}..."
    if command -v apt-get >/dev/null 2>&1; then
        DEBIAN_FRONTEND=noninteractive apt-get update -qq
        DEBIAN_FRONTEND=noninteractive apt-get install -y -qq curl tar openssl ca-certificates coreutils
    elif command -v dnf >/dev/null 2>&1; then
        dnf install -y -q curl tar openssl ca-certificates coreutils
    elif command -v yum >/dev/null 2>&1; then
        yum install -y -q curl tar openssl ca-certificates coreutils
    elif command -v pacman >/dev/null 2>&1; then
        pacman -Sy --noconfirm --needed curl tar openssl ca-certificates coreutils
    elif command -v zypper >/dev/null 2>&1; then
        zypper --non-interactive install -y curl tar openssl ca-certificates coreutils
    else
        log_error "无法自动安装依赖 (${missing[*]})，请手动安装后重试。"
        exit 1
    fi
}

resolve_latest_version() {
    if [ -n "$VERSION" ]; then
        echo "$VERSION"
        return 0
    fi
    local api_url tag
    api_url=$(proxy_url "https://api.github.com/repos/${REPO}/releases/latest")
    tag=$(curl -fsSL --max-time 15 "$api_url" 2>/dev/null | sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1 || true)
    if [ -z "$tag" ]; then
        # Fallback via HTTP redirect on releases/latest (avoids GitHub API rate limit)
        local redir
        redir=$(curl -fsSLI -o /dev/null -w '%{url_effective}' --max-time 15 "$(proxy_url "https://github.com/${REPO}/releases/latest")" 2>/dev/null || true)
        tag="${redir##*/}"
    fi
    if [ -z "$tag" ] || [ "$tag" = "latest" ] || [ "$tag" = "releases" ]; then
        log_error "无法获取 GitHub 最新发布版本号，请检查网络或使用 --version 指定版本（国内服务器可设置 GH_PROXY）。"
        exit 1
    fi
    echo "$tag"
}

backup_db() {
    local db="${APP_DIR}/data/data.db"
    if [ ! -f "$db" ]; then
        return 0
    fi
    install -d -m 0700 "$BACKUP_DIR"
    local out="${BACKUP_DIR}/data.db.$(date +%Y%m%d-%H%M%S)"
    if command -v python3 >/dev/null 2>&1; then
        python3 - "$db" "$out" <<'PY'
import sqlite3, sys
src = sqlite3.connect(sys.argv[1])
dst = sqlite3.connect(sys.argv[2])
src.backup(dst)
dst.close()
src.close()
PY
    elif command -v sqlite3 >/dev/null 2>&1; then
        sqlite3 "$db" ".backup '${out}'"
    else
        log_error "SQLite 一致性备份需要 python3 或 sqlite3，请安装后再升级。"
        return 1
    fi
    chmod 0600 "$out"
    log_ok "已备份现有数据库至: ${out}"
}

detect_public_ip() {
    local ip=""
    ip=$(curl -fsSL --max-time 4 https://api.ipify.org 2>/dev/null || curl -fsSL --max-time 4 https://ifconfig.me 2>/dev/null || true)
    if [ -z "$ip" ]; then
        ip=$(hostname -I 2>/dev/null | awk '{print $1}' || echo "127.0.0.1")
    fi
    echo "$ip"
}

validate_sqlite_config() {
    local line scheme
    local pattern="^[[:space:]]*['\"]?database-path['\"]?[[:space:]]*:[[:space:]]*['\"]?([[:alpha:]][[:alnum:]+.-]*):"
    while IFS= read -r line || [[ -n "$line" ]]; do
        if [[ "$line" =~ $pattern ]]; then
            scheme=${BASH_REMATCH[1]}
            case "$scheme" in
                sqlite|sqlite3|file) return 0 ;;
                *) log_error "数据库配置仅支持 SQLite，请先修改 ${CONFIG_DIR}/config.yml。"; return 1 ;;
            esac
        fi
    done < "${CONFIG_DIR}/config.yml"
}

validate_release_elf() {
    local file="$1" machine="$2" label="$3" magic actual
    if [ ! -s "$file" ]; then
        log_error "发布包缺少 ${label}: ${file}"
        return 1
    fi
    magic=$(od -An -tx1 -N6 "$file" | tr -d '[:space:]')
    actual=$(od -An -tu2 -j18 -N2 "$file" | tr -d '[:space:]')
    if [ "$magic" != 7f454c460201 ] || [ "$actual" != "$machine" ]; then
        log_error "发布包 ${label} 不是对应架构的 Linux 64 位程序。"
        return 1
    fi
}

validate_release_payload() {
    local stage="$1" arch="$2" machine
    case "$arch" in
        amd64) machine=62 ;;
        arm64) machine=183 ;;
        *) log_error "不支持的主控架构: ${arch}"; return 1 ;;
    esac
    validate_release_elf "$stage/master" "$machine" "主控程序" || return 1
    local file
    for file in offline.sh happyrelay.sh cert.sh public/download/happyrelay-install.sh public/download/happyrelay_config.json public/download/happyrelay_update.json; do
        if [ ! -s "$stage/$file" ]; then
            log_error "发布包缺少安装/分发文件: ${file}"
            return 1
        fi
    done
}

select_release_version() {
    local stage="$1" package_version=""
    if [ -s "$stage/VERSION" ]; then package_version=$(tr -d '\r\n' < "$stage/VERSION"); fi
    if [ -n "$VERSION" ] && [ -n "$package_version" ] && [ "$VERSION" != "$package_version" ]; then
        log_error "主控发布包版本与指定版本不一致，无法选择匹配的节点程序。"
        return 1
    fi
    VERSION="${VERSION:-$package_version}"
    if [ -z "$VERSION" ]; then
        log_error "本地主控发布包必须包含 VERSION，或通过 --version 指定节点 Release 版本。"
        return 1
    fi
}

sync_node_downloads() {
    local stage="$1" node_stage="${WORK_DIR}/node-releases" checksum="${WORK_DIR}/SHA256SUMS.txt"
    local release_url="https://github.com/${REPO}/releases/download/${VERSION}"
    local narch asset expected actual machine
    install -d -m 0700 "$node_stage" || return 1
    if [ ! -s "$checksum" ]; then
        curl -fLsS --connect-timeout 10 --max-time 120 --retry 3 "$(proxy_url "${release_url}/SHA256SUMS.txt")" -o "$checksum" || return 1
    fi
    for narch in amd64 arm64; do
        asset="node_linux_${narch}"
        expected=$(awk -v f="$asset" '$2 == f || $2 == ("*" f) {print $1; exit}' "$checksum") || return 1
        if [[ ! "$expected" =~ ^[0-9a-fA-F]{64}$ ]]; then
            log_error "GitHub Release 校验清单缺少节点程序: ${asset}"
            return 1
        fi
        log_info "主控已启动，正在下载 GitHub Release ${VERSION} 节点程序: ${asset}"
        curl -fLsS --connect-timeout 10 --max-time 120 --retry 3 "$(proxy_url "${release_url}/${asset}")" -o "$node_stage/$asset" || return 1
        actual=$(sha256sum "$node_stage/$asset" | awk '{print $1}') || return 1
        if [ "$actual" != "${expected,,}" ]; then
            log_error "GitHub Release 节点程序 SHA-256 校验失败: ${asset}"
            return 1
        fi
        machine=62
        [[ "$narch" != arm64 ]] || machine=183
        validate_release_elf "$node_stage/$asset" "$machine" "${narch} 节点程序" || return 1
    done

    local key_file="${SECRETS_DIR}/release-signing.key" pub_file="${PUB_DIR}/release-signing.pub"
    if [ ! -f "$key_file" ]; then
        log_info "正在本地生成专属 RSA-4096 节点签名私钥..."
        openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:4096 -out "$key_file" >/dev/null 2>&1 || return 1
        chmod 0600 "$key_file" || return 1
    fi
    openssl pkey -in "$key_file" -pubout -out "$node_stage/release-signing.pub" >/dev/null 2>&1 || return 1
    sha256sum "$node_stage/release-signing.pub" | awk '{print $1}' > "$node_stage/release-signing.pub.sha256" || return 1
    local package="$node_stage/package"
    install -d -m 0700 "$package" || return 1
    install -m 0755 "$stage/offline.sh" "$package/offline.sh" || return 1
    install -m 0755 "${DOWNLOAD_DIR}/happyrelay-install.sh" "$package/happyrelay-install.sh" || return 1
    install -m 0644 "$node_stage/release-signing.pub" "$package/release-signing.pub" || return 1
    for narch in amd64 arm64; do
        asset="node_linux_${narch}"
        openssl dgst -sha256 -sign "$key_file" -out "$node_stage/$asset.sig" "$node_stage/$asset" || return 1
        openssl dgst -sha256 -verify "$node_stage/release-signing.pub" -signature "$node_stage/$asset.sig" "$node_stage/$asset" >/dev/null || return 1
        install -m 0755 "$node_stage/$asset" "$package/node" || return 1
        install -m 0644 "$node_stage/$asset.sig" "$package/node.sig" || return 1
        tar -C "$package" -czf "$node_stage/happyrelay-offline-linux-${narch}.tar.gz" offline.sh happyrelay-install.sh release-signing.pub node node.sig || return 1
    done

    # Both architectures are downloaded, verified and signed before any are published.
    install -d -m 0755 "$DOWNLOAD_DIR" || return 1
    install -m 0644 "$node_stage/release-signing.pub" "$pub_file" || return 1
    local file mode
    for file in release-signing.pub release-signing.pub.sha256 node_linux_amd64 node_linux_amd64.sig node_linux_arm64 node_linux_arm64.sig happyrelay-offline-linux-amd64.tar.gz happyrelay-offline-linux-arm64.tar.gz; do
        mode=0644
        case "$file" in node_linux_amd64|node_linux_arm64) mode=0755 ;; esac
        install -m "$mode" "$node_stage/$file" "$DOWNLOAD_DIR/$file.new" || return 1
        mv -f "$DOWNLOAD_DIR/$file.new" "$DOWNLOAD_DIR/$file" || return 1
    done
    log_ok "GitHub Release ${VERSION} 双架构节点程序已下载、校验并签名。"
    log_info "主控节点分发目录: ${DOWNLOAD_DIR}（节点机器从主控 /download 下载）"
}

main() {
    echo -e "${CYAN}================================================${NC}"
    echo -e "${CYAN}     happyrelay Master 一键安装 / 升级脚本      ${NC}"
    echo -e "${CYAN}================================================${NC}"

    ensure_deps
    local arch is_upgrade=0
    arch=$(detect_arch)

    # Only current-layout SQLite configuration is eligible for an upgrade.
    if [ -f "${CONFIG_DIR}/config.yml" ]; then
        validate_sqlite_config
        is_upgrade=1
        log_info "检测到已安装的 happyrelay 实例，将执行安全原地升级（保留数据库、配置与节点签名私钥）。"
    elif [ -f "${APP_DIR}/data/data.db" ]; then
        log_error "已有主控数据库但缺少 ${CONFIG_DIR}/config.yml，请先恢复配置后再升级。"
        exit 1
    fi

    # Interactive prompts only on fresh install when running in a TTY
    if [ "$is_upgrade" = "0" ] && [ "$NON_INTERACTIVE" = "0" ] && [ -c /dev/tty ] && [ -t 1 ]; then
        if [ -z "$PORT" ]; then
            read -r -p "1) 主控监听端口 [默认 18888]: " input_port < /dev/tty || true
            PORT="${input_port:-18888}"
        fi
        if [ -z "$TLS_MODE" ]; then
            echo ""
            echo "2) 请选择主控 HTTPS / 证书模式:"
            echo "   1. 绑定域名（Caddy 自动申请与续签 Let's Encrypt 证书，推荐）"
            echo "   2. 公网 IP / 内网 IP 启用 HTTPS（支持 Let's Encrypt 正式 IP 证书或带 IP SAN 自签证书）"
            echo "   3. 仅 HTTP 监听（已有 Nginx/Cloudflare/1Panel 前置反代，或纯内网测试）"
            read -r -p "   请输入选项 [1-3, 默认 1]: " tls_choice < /dev/tty || true
            case "${tls_choice:-1}" in
                1)
                    read -r -p "   请输入已解析到本机的域名（如 panel.example.com，留空将切到选项 2）: " input_domain < /dev/tty || true
                    if [ -n "${input_domain:-}" ]; then
                        DOMAIN="$input_domain"
                        TLS_MODE="domain"
                    else
                        tls_choice="2"
                    fi
                    ;;
            esac
            if [ "${tls_choice:-1}" = "2" ] && [ -z "$TLS_MODE" ]; then
                local detected_ip
                detected_ip=$(detect_public_ip)
                echo "   请选择 IP 证书方式:"
                echo "     a. 自动申请 Let's Encrypt 正式公网 IP 证书（浏览器/节点原生零警告信任，需 80 端口公网可达，每 12h 自动巡检续签）"
                echo "     b. 生成带 IP SAN 的自签证书（无需 80 端口，适合内网或受限网络，安装后提供节点一键信任命令）"
                read -r -p "   请输入 [a/b, 默认 a]: " ip_sub < /dev/tty || true
                read -r -p "   请输入主控 IP [默认 ${detected_ip}]: " input_ip < /dev/tty || true
                TLS_IP="${input_ip:-$detected_ip}"
                if [ "${ip_sub:-a}" = "b" ] || [ "${ip_sub:-a}" = "B" ]; then
                    TLS_MODE="self-signed"
                else
                    TLS_MODE="ip-acme"
                fi
            elif [ "${tls_choice:-1}" = "3" ] && [ -z "$TLS_MODE" ]; then
                TLS_MODE="http"
            fi
        fi
        if [ -z "$ADMIN_PASS" ]; then
            read -r -p "3) 管理员初始密码（留空则自动生成 18 位强随机密码）: " input_pass < /dev/tty || true
            ADMIN_PASS="${input_pass:-}"
        fi
    fi

    if [ -z "$TLS_MODE" ]; then
        if [ -n "$DOMAIN" ]; then
            TLS_MODE="domain"
        else
            TLS_MODE="http"
        fi
    fi
    case "$TLS_MODE" in
        domain|ip-acme|self-signed|http) ;;
        *) log_error "无效的 --tls-mode: ${TLS_MODE}（仅支持 domain | ip-acme | self-signed | http）"; exit 1 ;;
    esac

    PORT="${PORT:-18888}"
    if [[ ! "$PORT" =~ ^[0-9]+$ ]] || [ "$PORT" -lt 1 ] || [ "$PORT" -gt 65535 ]; then
        log_error "端口号无效: ${PORT}"
        exit 1
    fi

    local tarball_path
    install -d -m 0755 "$ROOT_DIR"
    WORK_DIR=$(mktemp -d "${ROOT_DIR}/.master-install.XXXXXXXX")
    trap 'rm -rf "${WORK_DIR:-}"' EXIT

    if [ -n "$LOCAL_TARBALL" ]; then
        if [ ! -f "$LOCAL_TARBALL" ]; then
            log_error "找不到本地压缩包: ${LOCAL_TARBALL}"
            exit 1
        fi
        tarball_path="$LOCAL_TARBALL"
        log_info "使用本地发布包: ${tarball_path}"
    else
        if [ -z "$REPO" ]; then
            log_error "发布仓库未配置，请使用 HAPPYRELAY_REPO 指定仓库，或通过 --tarball 安装本地发布包。"
            exit 1
        fi
        VERSION=$(resolve_latest_version)
        local asset="happyrelay-linux-${arch}.tar.gz"
        local base_dl="https://github.com/${REPO}/releases/download/${VERSION}"
        tarball_path="${WORK_DIR}/${asset}"
        log_info "正在下载 happyrelay ${VERSION} (${asset})..."
        curl -fL --progress-bar --retry 3 "$(proxy_url "${base_dl}/${asset}")" -o "$tarball_path"
        curl -fsSL --retry 3 "$(proxy_url "${base_dl}/SHA256SUMS.txt")" -o "${WORK_DIR}/SHA256SUMS.txt"
        log_info "正在校验 SHA-256 完整性..."
        local expected actual
        expected=$(awk -v f="$asset" '$2 == f || $2 == ("*" f) {print $1; exit}' "${WORK_DIR}/SHA256SUMS.txt")
        actual=$(sha256sum "$tarball_path" | awk '{print $1}')
        if [ -z "$expected" ] || [ "$expected" != "$actual" ]; then
            log_error "SHA-256 校验失败! 期望=${expected:-missing} 实际=${actual}"
            exit 1
        fi
        log_ok "SHA-256 校验通过 (${actual:0:16}...)"
    fi

    local stage="${WORK_DIR}/extract"
    mkdir -p "$stage"
    tar -xzf "$tarball_path" -C "$stage"

    validate_release_payload "$stage" "$arch"
    select_release_version "$stage"

    if [ "$is_upgrade" = "1" ]; then
        backup_db
    fi

    install -d -m 0755 "$APP_DIR" "$BIN_DIR" "$CONFIG_DIR" "$SERVICE_DIR" "${APP_DIR}/logs" "${APP_DIR}/data" "${APP_DIR}/public" "${DOWNLOAD_DIR}" "$PUB_DIR"
    install -d -m 0700 "$SECRETS_DIR"

    # 1. Atomically install master binary & version marker
    install -m 0755 "${stage}/master" "${BIN_DIR}/master.new"
    mv -f "${BIN_DIR}/master.new" "${BIN_DIR}/master"
    if [ -f "${stage}/maintenance" ]; then install -m 0755 "${stage}/maintenance" "${BIN_DIR}/maintenance"; fi
    if [ -f "${stage}/VERSION" ]; then
        install -m 0644 "${stage}/VERSION" "${APP_DIR}/VERSION"
    elif [ -n "$VERSION" ]; then
        printf '%s\n' "$VERSION" > "${APP_DIR}/VERSION"
    fi

    # 2. Sync public assets, console, docs, and download scripts
    for f in favicon.ico index.html terminal.html tz.html tz2.html; do
        if [ -f "${stage}/public/${f}" ]; then
            install -m 0644 "${stage}/public/${f}" "${APP_DIR}/public/${f}"
        fi
    done
    for dir in assets console docs; do
        if [ -d "${stage}/public/${dir}" ]; then
            rm -rf "${APP_DIR}/public/${dir}.new" "${APP_DIR}/public/${dir}.old"
            cp -a "${stage}/public/${dir}" "${APP_DIR}/public/${dir}.new"
            if [ -d "${APP_DIR}/public/${dir}" ]; then
                mv "${APP_DIR}/public/${dir}" "${APP_DIR}/public/${dir}.old"
            fi
            mv "${APP_DIR}/public/${dir}.new" "${APP_DIR}/public/${dir}"
            rm -rf "${APP_DIR}/public/${dir}.old"
        fi
    done
    for f in happyrelay-install.sh happyrelay_config.json happyrelay_update.json; do
        install -m 0644 "${stage}/public/download/${f}" "${DOWNLOAD_DIR}/${f}"
    done
    chmod 0755 "${DOWNLOAD_DIR}/happyrelay-install.sh"

    # 3. Store the CLI with the Master; the system PATH entry is only a link
    local cli_source="${stage}/happyrelay.sh"
    if [ -f "$cli_source" ]; then
        install -m 0755 "$cli_source" "${BIN_DIR}/happyrelay"
        ln -sfn "${BIN_DIR}/happyrelay" /usr/local/bin/happyrelay
    fi
    if [ -f "${stage}/cert.sh" ]; then
        install -m 0755 "${stage}/cert.sh" "${BIN_DIR}/cert.sh"
    fi

    # 4. Fresh install config & DB initialization (preserve existing config/DB on upgrade)
    local generated_pass=0
    if [ "$is_upgrade" = "0" ]; then
        local listen_host="0.0.0.0"
        if [ -n "$DOMAIN" ]; then
            listen_host="127.0.0.1"
        fi
        cat << EOF > "${CONFIG_DIR}/config.yml"
database-path: "sqlite3://${APP_DIR}/data/data.db"
listen: "${listen_host}:${PORT}"
listen-network: "tcp"
html-path: "${APP_DIR}/public"
debug: false
default-rate-limit: 120
user-rate-limit: 60
allow-origins: ""
trusted-proxies:
  - "127.0.0.1"
tls-cert: ""
tls-key: ""
EOF
        chmod 0600 "${CONFIG_DIR}/config.yml"

        if [ -z "$ADMIN_PASS" ]; then
            ADMIN_PASS=$(openssl rand -base64 24 | tr -dc 'A-Za-z0-9' | head -c 18)
            generated_pass=1
        fi
        admin_name=${ADMIN_USER//\\/\\\\}
        admin_name=${admin_name//\"/\\\"}
        admin_password=${ADMIN_PASS//\\/\\\\}
        admin_password=${admin_password//\"/\\\"}
        printf 'ADMIN="%s"\nADMIN_PASS="%s"\n' "$admin_name" "$admin_password" > "${CONFIG_DIR}/admin.env"
        chmod 0600 "${CONFIG_DIR}/admin.env"
        MIGRATE=1 ADMIN="$ADMIN_USER" ADMIN_PASS="$ADMIN_PASS" "${BIN_DIR}/master" -config "${CONFIG_DIR}/config.yml"
        chmod 0600 "${APP_DIR}/data/data.db"
    fi

    # 5. Write / update systemd unit and restart service
    cat << EOF > "${SERVICE_DIR}/${SERVICE_NAME}.service"
[Unit]
Description=happyrelay Master Panel
After=network.target
StartLimitIntervalSec=0

[Service]
Type=simple
WorkingDirectory=${APP_DIR}
EnvironmentFile=-${CONFIG_DIR}/admin.env
LimitNOFILE=1048576
ExecStart=${BIN_DIR}/master -config ${CONFIG_DIR}/config.yml
Restart=always
RestartSec=5
StandardOutput=append:${APP_DIR}/logs/master.log
StandardError=append:${APP_DIR}/logs/master.log

[Install]
WantedBy=multi-user.target
EOF

    ln -sfn "${SERVICE_DIR}/${SERVICE_NAME}.service" "/etc/systemd/system/${SERVICE_NAME}.service"
    systemctl daemon-reload
    systemctl reset-failed "$SERVICE_NAME" 2>/dev/null || true
    systemctl enable "$SERVICE_NAME" >/dev/null 2>&1
    systemctl restart "$SERVICE_NAME"

    local effective_tls="$TLS_MODE"
    if [ "$is_upgrade" = "0" ] && [ -x "${BIN_DIR}/cert.sh" ]; then
        case "$TLS_MODE" in
            domain)
                "${BIN_DIR}/cert.sh" domain "$DOMAIN" "$PORT"
                ;;
            ip-acme)
                if ! "${BIN_DIR}/cert.sh" ip-acme "${TLS_IP:-$(detect_public_ip)}" "$PORT"; then
                    log_warn "公网 IP 正式证书申请失败，自动降级为带 IP SAN 的自签 HTTPS 证书以保证加密通信可用..."
                    "${BIN_DIR}/cert.sh" self-signed "${TLS_IP:-$(detect_public_ip)}" "$PORT"
                    effective_tls="self-signed"
                fi
                ;;
            self-signed)
                "${BIN_DIR}/cert.sh" self-signed "${TLS_IP:-$(detect_public_ip)}" "$PORT"
                ;;
            http)
                ;;
        esac
    fi

    if [ -x "${APP_DIR}/tools/acme/acme.sh" ] && [ -x "${BIN_DIR}/cert.sh" ]; then "${BIN_DIR}/cert.sh" schedule; fi

    # 6. Verify service startup & health
    local active_port="$PORT"
    if [ -f "${CONFIG_DIR}/config.yml" ]; then
        local cfg_listen
        cfg_listen=$(awk -F'"' '/^listen:/ {print $2; exit}' "${CONFIG_DIR}/config.yml")
        if [ -n "$cfg_listen" ]; then
            active_port="${cfg_listen##*:}"
        fi
    fi

    local ok=0
    local proto="http"
    if [ -f "${CONFIG_DIR}/config.yml" ] && grep -Eq '^tls-cert:[[:space:]]*"[^"]+' "${CONFIG_DIR}/config.yml"; then
        proto="https"
    fi
    for _ in $(seq 1 20); do
        if systemctl is-active --quiet "$SERVICE_NAME" && curl -kfsS --max-time 2 "${proto}://127.0.0.1:${active_port}/api/v1/system/info" >/dev/null 2>&1; then
            ok=1
            break
        fi
        sleep 0.5
    done
    if [ "$ok" != "1" ]; then
        log_error "服务启动异常，最近日志如下："
        tail -n 25 "${APP_DIR}/logs/master.log" || true
        exit 1
    fi

    # Download Node binaries from the matching Release after Master startup.
    if ! sync_node_downloads "$stage"; then
        log_error "主控已启动，但节点分发文件准备失败。请检查上述错误并重新执行安装脚本。"
        exit 1
    fi

    local installed_ver
    installed_ver=$(tr -d ' \r\n' < "${APP_DIR}/VERSION" 2>/dev/null || echo "${VERSION:-local}")

    echo ""
    echo -e "${GREEN}============================================================${NC}"
    if [ "$is_upgrade" = "1" ]; then
        echo -e "${GREEN}  happyrelay 主控已平滑升级完成！ (${installed_ver})${NC}"
        echo -e "  已有数据库、配置与节点签名私钥均已完整保留。"
    else
        local access_url show_ip
        show_ip="${TLS_IP:-$(detect_public_ip)}"
        case "$effective_tls" in
            domain)
                access_url="https://${DOMAIN}/console/"
                ;;
            ip-acme|self-signed)
                access_url="https://${show_ip}:${active_port}/console/"
                ;;
            *)
                access_url="http://${show_ip}:${active_port}/console/"
                ;;
        esac
        echo -e "${GREEN}  happyrelay 主控安装成功！ (${installed_ver})${NC}"
        echo -e "  控制台地址  : ${CYAN}${access_url}${NC}"
        echo -e "  在线手册    : ${CYAN}${access_url%/console/}/docs/${NC}"
        echo -e "  HTTPS 模式  : ${effective_tls}"
        echo -e "  管理员账号  : ${YELLOW}${ADMIN_USER}${NC}"
        echo -e "  管理员密码  : ${YELLOW}${ADMIN_PASS}${NC}$([ "$generated_pass" = "1" ] && echo " (自动生成，请妥善保存)")"
        if [ "$effective_tls" = "http" ]; then
            echo -e "  ${YELLOW}提示: 当前为纯 HTTP，接入节点若未前置 HTTPS 反代需加 --trust-private-network；随时可运行 happyrelay cert 启用 HTTPS。${NC}"
        elif [ "$effective_tls" = "self-signed" ]; then
            echo -e "  ${YELLOW}提示: 自签根证书位于 ${APP_DIR}/certs/master-ca.crt，节点安装请附带 --ca-cert /opt/happyrelay/node/certs/master-ca.crt。${NC}"
        fi
    fi
    echo -e "  节点签名公钥: ${PUB_DIR}/release-signing.pub"
    echo -e "  证书管理命令: ${CYAN}happyrelay cert${NC}（切换域名/IP证书/自签/续签/查看到期时间）"
    echo -e "  快捷管理菜单: 输入 ${CYAN}happyrelay${NC} 即可管理启停、日志、改密、备份与升级"
    echo -e "${GREEN}============================================================${NC}"
}

main "$@"
