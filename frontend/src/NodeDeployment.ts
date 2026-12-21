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
  args: string,
  packagePath: string,
): string {
  const path = packagePath.trim()
  if (!path.startsWith('/') || /[\r\n\0]/.test(path)) {
    throw new Error('节点压缩包路径必须是有效的绝对路径')
  }
  return nodeInstallCommand(master, `${args} --tarball ${shellArg(path)}`)
}
