const shellArg = (value: string) => "'" + value.replaceAll("'", "'\"'\"'") + "'"

function validateMaster(master: URL): void {
  if (!['https:', 'http:'].includes(master.protocol) || master.username || master.password ||
      master.pathname !== '/' || master.search || master.hash) {
    throw new Error('主控地址必须是 HTTP 或 HTTPS 服务器地址')
  }
}

export async function loadMasterCA(origin: string, signal?: AbortSignal): Promise<string | null> {
  const master = new URL(origin)
  validateMaster(master)
  if (master.protocol !== 'https:') return null
  const response = await fetch(new URL('/download/master-ca.crt', master), {
    signal, cache: 'no-store', mode: 'same-origin', redirect: 'error',
  })
  if (response.status === 404) return null
  if (!response.ok) throw new Error(`获取主控证书失败（HTTP ${response.status}）`)
  const certificate = await response.arrayBuffer()
  if (certificate.byteLength > 65536 || !new TextDecoder().decode(certificate).includes('-----BEGIN CERTIFICATE-----')) {
    throw new Error('主控证书文件无效')
  }
  const digest = await crypto.subtle.digest('SHA-256', certificate)
  return Array.from(new Uint8Array(digest), value => value.toString(16).padStart(2, '0')).join('')
}

function bootstrap(master: URL, caFingerprint?: string | null, offline = false) {
  validateMaster(master)
  const commands = [`u=${shellArg(master.origin)}`]
  // -q ignores curlrc. The URL has a fixed origin and redirects are forbidden.
  const curl = 'curl -qgfsSLm120 --max-redirs 0'
  if (offline || caFingerprint) {
    commands.push(
      'd=$(mktemp -d)',
      'c="$d/c"',
      'trap \'rm -rf "$d"\' EXIT',
    )
  }
  if (caFingerprint) {
    if (master.protocol !== 'https:' || !/^[0-9a-f]{64}$/.test(caFingerprint)) {
      throw new Error('主控证书指纹无效')
    }
    // Only the public certificate is fetched before checking the browser's pin.
    commands.push(
      `curl -qgksfLm120 --max-redirs 0 "$u/download/master-ca.crt" -o "$c"`,
      `echo "${caFingerprint}  $c" | sha256sum -c -`,
    )
  }
  return {
    commands,
    download: caFingerprint ? `${curl} --cacert "$c"` : curl,
    options: caFingerprint ? `-u "$u" --ca-cert "$c"` : '-u "$u"',
  }
}

export function nodeInstallCommand(master: URL, args: string, caFingerprint?: string | null): string {
  const { commands, download, options } = bootstrap(master, caFingerprint)
  // Buffer the whole script first so an interrupted transfer cannot run a partial install.
  commands.push(
    `s=$(${download} "$u/download/happyrelay-install.sh")`,
    '[ -n "$s" ]',
    `printf '%s\\n' "$s" | bash -s -- ${options} ${args}`,
  )
  return '(' + commands.join(' && ') + ')'
}

export function nodeOfflineCommand(args: string, master: URL, caFingerprint?: string | null): string {
  const { commands, options } = bootstrap(master, caFingerprint, true)
  commands.push(
    'mkdir "$d/package"',
    'tar --no-same-owner --no-same-permissions -xzf offline.tar.gz -C "$d/package"',
    `bash "$d/package/offline.sh" ${options} ${args}`,
  )
  return '(' + commands.join(' && ') + ')'
}
