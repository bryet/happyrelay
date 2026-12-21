const shellArg = (value: string) => "'" + value.replaceAll("'", "'\"'\"'") + "'"

function validateMaster(master: URL): void {
  if (!['https:', 'http:'].includes(master.protocol) || master.username || master.password ||
      master.pathname !== '/' || master.search || master.hash) {
    throw new Error('主控地址必须是 HTTP 或 HTTPS 服务器地址')
  }
}

function bootstrap(master: URL) {
  validateMaster(master)
  return {
    url: master.origin,
    installer: new URL('/download/happyrelay-install.sh', master).href,
  }
}

export function nodeInstallCommand(master: URL, args: string): string {
  const target = bootstrap(master)
  return `bash <(curl -fsSL ${shellArg(target.installer)}) ${args} -u ${shellArg(target.url)}`
}

export function nodeOfflineInstallCommand(
  master: URL,
  token: string,
  outbound: boolean,
  allowTargets: string,
  trustPrivateNetwork: boolean,
  packagePath: string,
): string {
  const target = bootstrap(master)
  const path = packagePath.trim()
  if (!path.startsWith('/') || /[\r\n\0]/.test(path)) {
    throw new Error('节点压缩包路径必须是有效的绝对路径')
  }
  if (!/^[a-zA-Z0-9_][a-zA-Z0-9_-]*$/.test(token)) {
    throw new Error('节点令牌格式无效')
  }
  if (allowTargets && !/^[0-9a-fA-F.:/@,]+$/.test(allowTargets)) {
    throw new Error('目标白名单格式无效')
  }
  const script = [
    'set -euo pipefail',
    `archive=${shellArg(path)}`,
    'test -r "$archive" || { printf "节点压缩包不可读: %s\\n" "$archive" >&2; exit 1; }',
    'stage=$(mktemp -d)',
    'trap \'rm -rf -- "$stage"\' EXIT',
    'tar -xzf "$archive" -C "$stage" happyrelay/node',
    'package="$stage/happyrelay/node"',
    'test -x "$package/bin/node" || { printf "%s\\n" "压缩包缺少节点程序" >&2; exit 1; }',
    'test -x "$package/start-node.sh" || { printf "%s\\n" "压缩包缺少节点启动脚本" >&2; exit 1; }',
    'test -f "$package/happyrelay-node.service" || { printf "%s\\n" "压缩包缺少节点服务文件" >&2; exit 1; }',
    'app=/opt/happyrelay/node',
    'systemctl stop happyrelay-node.service >/dev/null 2>&1 || true',
    'install -d -m 0755 "$app/bin" "$app/config" "$app/data/state" "$app/logs" "$app/systemd"',
    'install -m 0755 "$package/bin/node" "$app/bin/node"',
    'install -m 0755 "$package/start-node.sh" "$app/start-node.sh"',
    'install -m 0644 "$package/happyrelay-node.service" "$app/happyrelay-node.service"',
    'install -m 0644 "$package/happyrelay-node.service" "$app/systemd/happyrelay-node.service"',
    `printf 'NODE_TOKEN="%s"\\nMASTER_URL="%s"\\nNODE_OUTBOUND="%s"\\nHAPPYRELAY_STATE_DIR="%s"\\nHAPPYRELAY_WS_PORT="28888"\\nHAPPYRELAY_TUNNEL_TYPE="quic"\\nHAPPYRELAY_TRUST_PRIVATE_NETWORK="%s"\\nHAPPYRELAY_ALLOW_TARGETS="%s"\\nHAPPYRELAY_REMOTE_UPDATE="1"\\nHAPPYRELAY_REMOTE_TERMINAL="0"\\n' ${shellArg(token)} ${shellArg(target.url)} ${outbound ? "'1'" : "'0'"} "$app/data/state" ${trustPrivateNetwork ? "'1'" : "'0'"} ${shellArg(allowTargets)} > "$app/config/node.env"`,
    'chmod 0600 "$app/config/node.env"',
    'install -m 0644 "$app/happyrelay-node.service" /etc/systemd/system/happyrelay-node.service',
    'systemctl daemon-reload',
    'systemctl enable --now happyrelay-node.service',
    `printf 'happyrelay 节点离线安装完成，正在连接主控 %s\\n' ${shellArg(target.url)}`,
  ].join('\n')
  return `sudo bash -c ${shellArg(script)}`
}
