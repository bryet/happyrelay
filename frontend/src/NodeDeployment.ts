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

export function nodeOfflineCommand(args: string, master: URL): string {
  const target = bootstrap(master)
  return `d=$(mktemp -d) && trap 'rm -rf "$d"' EXIT && mkdir "$d/package" && tar --no-same-owner --no-same-permissions -xzf offline.tar.gz -C "$d/package" && bash "$d/package/offline.sh" ${args} -u ${shellArg(target.url)}`
}
