#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
INSTALLER="$DIR/happyrelay-install.sh"
# Master release bundles put the installer and both node archives in public/download.
if [[ ! -r "$INSTALLER" && -r "$DIR/public/download/happyrelay-install.sh" ]]; then
    case "$(uname -m)" in
        x86_64|amd64) arch=amd64 ;;
        aarch64|arm64) arch=arm64 ;;
        *) echo '不支持此系统架构' >&2; exit 1 ;;
    esac
    archive="$DIR/public/download/happyrelay-node-linux-$arch.tar.gz"
    [[ -r "$archive" ]] || { echo '离线包缺少本机架构的节点压缩包。' >&2; exit 1; }
    exec bash "$DIR/public/download/happyrelay-install.sh" --tarball "$archive" "$@"
fi
[[ -r "$INSTALLER" ]] || {
    printf '%s\n' '离线包缺少统一安装脚本，请重新下载当前版本的离线包。' >&2
    exit 1
}
exec bash "$INSTALLER" --offline-directory "$DIR" "$@"
