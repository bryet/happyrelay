#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
CONFIG_FILE="$ROOT_DIR/config/node.env"

if [[ ! -r "$CONFIG_FILE" ]]; then
    printf '节点配置文件不存在或不可读: %s\n' "$CONFIG_FILE" >&2
    exit 1
fi

# The node configuration is maintained by the local administrator.
set -a
# shellcheck disable=SC1090
source "$CONFIG_FILE"
set +a

: "${NODE_TOKEN:?请在 config/node.env 中填写 NODE_TOKEN}"
: "${MASTER_URL:?请在 config/node.env 中填写 MASTER_URL}"

ARGS=(-t "$NODE_TOKEN" -u "$MASTER_URL" -state-dir "${HAPPYRELAY_STATE_DIR:-$ROOT_DIR/data/state}")
if [[ "${NODE_OUTBOUND:-0}" == 1 ]]; then
    [[ -z "${HAPPYRELAY_PUBLIC_ADDR:-}" ]] || ARGS+=(--public-addr "$HAPPYRELAY_PUBLIC_ADDR")
    ARGS+=(-o -ws-port "${HAPPYRELAY_WS_PORT:-28888}" -tunnel-type "${HAPPYRELAY_TUNNEL_TYPE:-quic}")
fi
if [[ "${HAPPYRELAY_TRUST_PRIVATE_NETWORK:-0}" == 1 ]]; then
    ARGS+=(-trust-private-network)
fi
if [[ -n "${HAPPYRELAY_ALLOW_TARGETS:-}" ]]; then
    ARGS+=(--allow-targets "$HAPPYRELAY_ALLOW_TARGETS")
fi

exec "$ROOT_DIR/bin/node" "${ARGS[@]}" "$@"
