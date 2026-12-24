#!/usr/bin/env bash
# Stage the real installer under a temporary root with a local service stub.
set -euo pipefail
cd "$(dirname "$0")/../.."
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
mkdir -p "$work/bin" "$work/systemd" "$work/public/download" "$work/pkg/happyrelay/node/bin"
export PATH="$work/bin:$PATH"
export TEST_NODE_ROOT="$work/app"
unset HAPPYRELAY_PUBLIC_ADDR HAPPYRELAY_WS_PORT HAPPYRELAY_REMOTE_UPDATE HAPPYRELAY_REMOTE_TERMINAL
cat > "$work/bin/systemctl" <<'STUB'
#!/usr/bin/env bash
case "$1" in
    is-active|is-enabled) test -e "$TEST_NODE_ROOT/started" ;;
    restart) touch "$TEST_NODE_ROOT/started"; echo '鉴权成功！已接入主控' >> "$TEST_NODE_ROOT/node/logs/node.log" ;;
esac
STUB
printf '#!/bin/sh\necho 0\n' > "$work/bin/id"
chmod +x "$work/bin/systemctl" "$work/bin/id"
installer="$work/public/download/happyrelay-install.sh"
sed -e "s|^ROOT_DIR=/opt/happyrelay$|ROOT_DIR=$work/app|" \
    -e "s|/etc/systemd/system/|$work/systemd/|g" -e "s|/root/happyrelay-node-|$work/happyrelay-node-|g" \
    public/download/happyrelay-install.sh > "$installer"
grep -Fxq "ROOT_DIR=$work/app" "$installer"
grep -Fq "SYSTEM_UNIT_FILE=\"$work/systemd/" "$installer"
cp scripts/release/offline.sh "$work/offline.sh"
printf '#!/bin/sh\nexit 0\n' > "$work/pkg/happyrelay/node/bin/node"
for arch in amd64 arm64; do
    tar -C "$work/pkg" -czf "$work/public/download/happyrelay-node-linux-$arch.tar.gz" happyrelay/node/bin/node
done
args=(-o -t local-test -u http://127.0.0.1:18888 --mode preserve)
run_install() { bash "$work/offline.sh" "${args[@]}" "$@" >/dev/null; }
config="$work/app/node/config/node.env"
unit="$work/systemd/happyrelay-node.service"
run_install --ws-port 28888 --public-addr example.test:41000
grep -Fxq 'HAPPYRELAY_REMOTE_UPDATE="1"' "$config"
grep -Fxq 'HAPPYRELAY_WS_PORT="28888"' "$config"
grep -Fq ' -public-addr ${HAPPYRELAY_PUBLIC_ADDR}' "$unit"
run_install
[[ $(grep -c '^HAPPYRELAY_PUBLIC_ADDR=' "$config") == 1 ]]
grep -Fxq 'HAPPYRELAY_PUBLIC_ADDR="example.test:41000"' "$config"
for bad in :0 :65536 localhost 'bad host:4321'; do
    if run_install --public-addr "$bad" 2>/dev/null; then exit 1; fi
done
run_install --public-addr :42222
grep -Fxq 'HAPPYRELAY_PUBLIC_ADDR=":42222"' "$config"
run_install --public-addr '[2001:db8::1]:443'
grep -Fxq 'HAPPYRELAY_PUBLIC_ADDR="[2001:db8::1]:443"' "$config"
run_install --public-addr ''
grep -Fxq 'HAPPYRELAY_PUBLIC_ADDR=""' "$config"
if grep -q -- '-public-addr' "$unit"; then exit 1; fi
run_install --inbound --public-addr ingress.example:42000
grep -Fxq 'HAPPYRELAY_PUBLIC_ADDR="ingress.example:42000"' "$config"
grep -Fq ' -public-addr ${HAPPYRELAY_PUBLIC_ADDR}' "$unit"
run_install --inbound --public-addr ''
grep -Fxq 'HAPPYRELAY_PUBLIC_ADDR=""' "$config"
if grep -q -- '-public-addr' "$unit"; then exit 1; fi
echo 'PASS: offline package, public address validation for ingress and egress, persistence, clearing, remote update'
