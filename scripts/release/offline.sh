#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
[[ -r "$DIR/hyperrelay-install.sh" ]] || {
    printf '%s\n' '离线包缺少统一安装脚本，请重新下载当前版本的离线包。' >&2
    exit 1
}
exec bash "$DIR/hyperrelay-install.sh" --offline-directory "$DIR" "$@"
