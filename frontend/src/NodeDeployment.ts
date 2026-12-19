const shellArg = (value: string) => "'" + value.replaceAll("'", "'\"'\"'") + "'"
const caFile = '"$work_dir/master-ca.crt"'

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

function bootstrap(master: URL, caFingerprint?: string | null): string[] {
  validateMaster(master)
  const commands = [
    'mkdir -p /opt/happyrelay',
    'work_dir=$(mktemp -d /opt/happyrelay/.node-bootstrap.XXXXXXXX)',
    'trap \'rm -rf "$work_dir"\' EXIT',
  ]
  if (caFingerprint) {
    if (master.protocol !== 'https:' || !/^[0-9a-f]{64}$/.test(caFingerprint)) {
      throw new Error('主控证书指纹无效')
    }
    const url = new URL('/download/master-ca.crt', master)
    // The browser supplies the trusted fingerprint. Only this certificate fetch
    // skips TLS verification; every executable download uses the verified CA.
    commands.push(
      `curl --disable --insecure --proto '=https' --proto-redir '=https' --tlsv1.2 --fail --location --max-redirs 0 --silent --show-error --connect-timeout 10 --max-time 120 ${shellArg(url.href)} -o ${caFile}`,
      `{ printf '%s  %s\\n' ${shellArg(caFingerprint)} ${caFile} | sha256sum --check --status || { printf '%s\\n' '主控证书指纹不匹配，安装已停止' >&2; exit 1; }; }`,
      `openssl x509 -in ${caFile} -noout >/dev/null`,
    )
  }
  return commands
}

export function nodeInstallCommand(master: URL, args: string, caFingerprint?: string | null): string {
  const commands = bootstrap(master, caFingerprint)
  const url = new URL('/download/happyrelay-install.sh', master)
  const protocol = url.protocol === 'https:' ? '=https' : '=http'
  const tls = url.protocol === 'https:' ? ' --tlsv1.2' : ''
  const ca = caFingerprint ? ` --cacert ${caFile}` : ''
  const installerCA = caFingerprint ? ` --ca-cert ${caFile}` : ''
  commands.push(
    `curl --disable --proto ${shellArg(protocol)} --proto-redir ${shellArg(protocol)}${tls}${ca} --fail --location --max-redirs 0 --silent --show-error --connect-timeout 10 --max-time 120 ${shellArg(url.href)} -o "$work_dir/installer.sh"`,
    `bash "$work_dir/installer.sh" ${args}${installerCA}`,
  )
  return '(' + commands.join(' && ') + ')'
}

export function nodeOfflineCommand(args: string, master: URL, caFingerprint?: string | null): string {
  const commands = bootstrap(master, caFingerprint)
  const ca = caFingerprint ? ` --ca-cert ${caFile}` : ''
  commands.push(
    'mkdir "$work_dir/package"',
    'tar --no-same-owner --no-same-permissions -xzf offline.tar.gz -C "$work_dir/package"',
    `bash "$work_dir/package/offline.sh" ${args}${ca}`,
  )
  return '(' + commands.join(' && ') + ')'
}
