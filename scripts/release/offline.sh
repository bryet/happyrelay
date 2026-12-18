#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
INSTALLER="$DIR/happyrelay-install.sh"
[[ -r "$INSTALLER" ]] || {
    printf '%s\n' '离线包缺少统一安装脚本，请重新下载当前版本的离线包。' >&2
    exit 1
}
exec bash "$INSTALLER" --offline-directory "$DIR" "$@"
