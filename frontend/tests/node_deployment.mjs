import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

const repo = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..')
const source = fs.readFileSync(path.join(repo, 'frontend/src/NodeDeployment.ts'), 'utf8')
const compiled = ts.transpileModule(source, { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext } }).outputText
const { loadMasterCA, nodeInstallCommand, nodeOfflineCommand } = await import('data:text/javascript;base64,' + Buffer.from(compiled).toString('base64'))
const master = new URL('https://master.example.test:18888')
const args = "-o -t 'fixture-token' -u 'https://master.example.test:18888'"
const root = fs.mkdtempSync(path.join(os.tmpdir(), 'happyrelay-ca-bootstrap-'))
const certificate = path.join(root, 'master-ca.crt')
const runtime = path.join(root, 'runtime')
const mockBin = path.join(root, 'bin')
fs.mkdirSync(mockBin)

function checked(command, options = {}) {
  const result = spawnSync(command[0], command.slice(1), { encoding: 'utf8', ...options })
  assert.equal(result.status, 0, result.stderr || result.error?.message)
  return result
}

try {
  checked(['openssl', 'req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '1', '-subj', '/CN=Master fixture',
    '-addext', 'subjectAltName=DNS:master.example.test', '-keyout', path.join(root, 'key'), '-out', certificate])
  const fingerprint = createHash('sha256').update(fs.readFileSync(certificate)).digest('hex')
  const fetchOriginal = globalThis.fetch
  try {
    let requested
    globalThis.fetch = async (url, options) => {
      requested = { url, options }
      return new Response(fs.readFileSync(certificate))
    }
    assert.equal(await loadMasterCA(master.origin), fingerprint)
    assert.equal(requested.url.href, new URL('/download/master-ca.crt', master).href)
    assert.equal(requested.options.mode, 'same-origin')
    assert.equal(requested.options.redirect, 'error')
    globalThis.fetch = async () => new Response(null, { status: 404 })
    assert.equal(await loadMasterCA(master.origin), null)
    globalThis.fetch = async () => new Response('<html>console</html>')
    await assert.rejects(loadMasterCA(master.origin), /主控证书文件无效/)
    globalThis.fetch = async () => new Response(null, { status: 500 })
    await assert.rejects(loadMasterCA(master.origin), /HTTP 500/)
    globalThis.fetch = async () => { throw new Error('network unavailable') }
    await assert.rejects(loadMasterCA(master.origin), /network unavailable/)
    assert.equal(await loadMasterCA('http://master.example.test'), null)
  } finally {
    globalThis.fetch = fetchOriginal
  }

  const installer = path.join(root, 'installer.sh')
  fs.writeFileSync(installer, `#!/bin/bash
set -euo pipefail
printf '%s\\n' "$@" > "$INSTALL_MARKER"
while [ "$#" -gt 0 ]; do
  if [ "$1" = --ca-cert ]; then cp "$2" "$SAVED_CA"; break; fi
  shift
done
`)
  const curl = path.join(mockBin, 'curl')
  fs.writeFileSync(curl, `#!/bin/bash
set -euo pipefail
[[ "\${1:-}" == --disable ]] || exit 54
url='' output='' ca='' insecure=0 redirects='' location=0
printf '%s\\n' "$*" >> "$CURL_CALLS"
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o) output="$2"; shift 2 ;;
    --cacert) ca="$2"; shift 2 ;;
    --insecure) insecure=1; shift ;;
    --max-redirs) redirects="$2"; shift 2 ;;
    --location) location=1; shift ;;
    https://*) url="$1"; shift ;;
    *) shift ;;
  esac
done
[[ "$redirects" == 0 && "$location" == 1 ]] || exit 55
case "$url" in
  https://master.example.test:18888/download/master-ca.crt)
    [[ "$insecure" == 1 ]] || exit 50
    cp "$DOWNLOAD_CA" "$output"
    ;;
  https://master.example.test:18888/download/happyrelay-install.sh)
    [[ "$insecure" == 0 && -n "$ca" ]] || exit 51
    cmp "$ca" "$TRUSTED_CA" || exit 52
    cp "$INSTALL_FIXTURE" "$output"
    ;;
  https://master.example.test:18888/download/release-signing.pub)
    [[ "$insecure" == 0 ]] || exit 56
    cp "$NODE_PUBLIC_KEY" "$output"
    ;;
  https://master.example.test:18888/download/node_linux_amd64|https://master.example.test:18888/download/node_linux_arm64)
    [[ "$insecure" == 0 ]] || exit 56
    cp "$NODE_BINARY" "$output"
    ;;
  https://master.example.test:18888/download/node_linux_amd64.sig|https://master.example.test:18888/download/node_linux_arm64.sig)
    [[ "$insecure" == 0 ]] || exit 56
    cp "$NODE_SIGNATURE" "$output"
    ;;
  *) exit 53 ;;
esac
`)
  fs.chmodSync(curl, 0o755)
  const marker = path.join(root, 'installed')
  const saved = path.join(root, 'saved-ca')
  const calls = path.join(root, 'curl-calls')
  const env = { ...process.env, PATH: mockBin + path.delimiter + process.env.PATH,
    DOWNLOAD_CA: certificate, TRUSTED_CA: certificate, INSTALL_FIXTURE: installer,
    INSTALL_MARKER: marker, SAVED_CA: saved, CURL_CALLS: calls }
  const runCommand = (command, extraEnv = {}) => spawnSync('bash', ['-c', command.replaceAll('/opt/happyrelay', runtime)], {
    cwd: root, env: { ...env, ...extraEnv }, encoding: 'utf8',
  })
  const command = nodeInstallCommand(master, args, fingerprint)
  checked(['bash', '-n', '-c', command])
  const success = runCommand(command)
  assert.equal(success.status, 0, success.stderr)
  assert.deepEqual(fs.readFileSync(saved), fs.readFileSync(certificate))
  assert.ok(fs.readFileSync(marker, 'utf8').includes('--ca-cert\n'))
  assert.equal(fs.readFileSync(calls, 'utf8').trim().split('\n').length, 2)
  assert.equal(fs.readdirSync(runtime).length, 0, 'temporary certificate and script must be cleaned up')

  fs.rmSync(marker)
  fs.rmSync(calls)
  const changed = path.join(root, 'changed-ca.crt')
  fs.writeFileSync(changed, fs.readFileSync(certificate) + '\n')
  const rejected = runCommand(command, { DOWNLOAD_CA: changed })
  assert.notEqual(rejected.status, 0)
  assert.match(rejected.stderr, /主控证书指纹不匹配/)
  assert.equal(fs.existsSync(marker), false, 'a mismatching certificate must never execute the installer')
  assert.equal(fs.readFileSync(calls, 'utf8').trim().split('\n').length, 1, 'no executable download after certificate mismatch')
  assert.equal(fs.readdirSync(runtime).length, 0)

  fs.rmSync(calls)
  const packageDir = path.join(root, 'package')
  fs.mkdirSync(packageDir)
  fs.copyFileSync(installer, path.join(packageDir, 'offline.sh'))
  checked(['tar', '-C', packageDir, '-czf', path.join(root, 'offline.tar.gz'), 'offline.sh'])
  const offline = runCommand(nodeOfflineCommand(args, master, fingerprint))
  assert.equal(offline.status, 0, offline.stderr)
  assert.deepEqual(fs.readFileSync(saved), fs.readFileSync(certificate))
  assert.equal(fs.readFileSync(calls, 'utf8').trim().split('\n').length, 1)
  assert.equal(fs.readdirSync(runtime).length, 0)

  const publicTLS = nodeInstallCommand(master, args)
  assert.ok(!publicTLS.includes('--insecure'))
  assert.ok(!publicTLS.includes('--ca-cert'))
  assert.ok(publicTLS.includes("--proto '=https'"))
  const httpMaster = new URL('http://master.example.test:18888')
  const http = nodeInstallCommand(httpMaster, args)
  assert.ok(http.includes("--proto '=http'"))
  assert.ok(!http.includes('--insecure'))
  assert.throws(() => nodeInstallCommand(master, args, 'bad-fingerprint'), /指纹无效/)
  assert.throws(() => nodeInstallCommand(httpMaster, args, fingerprint), /指纹无效/)
  for (const invalid of ['https://user:password@master.example.test', 'https://master.example.test/proxy',
    'https://master.example.test?download=https://outside.example.test', 'https://master.example.test/#fragment', 'file:///tmp/master']) {
    assert.throws(() => nodeInstallCommand(new URL(invalid), args), /主控地址/)
  }
  const pages = fs.readFileSync(path.join(repo, 'frontend/src/NodePages.tsx'), 'utf8')
  assert.ok(!pages.includes('dist.clientScript'), 'online script URL cannot be overridden by distribution metadata')
  assert.ok(!pages.includes('海外线路安装命令'))

  // Execute the command actually printed by the Master certificate tool too.
  const certSource = fs.readFileSync(path.join(repo, 'scripts/release/cert.sh'), 'utf8')
  const printFunction = 'print_self_signed_node_command() {' + certSource.split('print_self_signed_node_command() {')[1].split('\ncmd_self_signed() {')[0]
  const quoted = value => "'" + value.replaceAll("'", "'\"'\"'") + "'"
  const printed = checked(['bash', '-c', `set -euo pipefail\nMASTER_CA=${quoted(certificate)}\nROOT_DIR=/opt/happyrelay\n${printFunction}\nprint_self_signed_node_command master.example.test 18888`]).stdout
  const printedCommand = printed.split('\n').find(line => line.trim().startsWith('(mkdir'))?.trim()
  assert.ok(printedCommand)
  const cliResult = runCommand(printedCommand)
  assert.equal(cliResult.status, 0, cliResult.stderr)
  assert.deepEqual(fs.readFileSync(saved), fs.readFileSync(certificate))

  // Run the actual Node installer's download, signature and ELF checks without
  // its deployment/systemd section. Every requested resource must come from Master.
  const nodeSource = fs.readFileSync(path.join(repo, 'public/download/happyrelay-install.sh'), 'utf8')
  const downloadFunction = 'download() {' + nodeSource.split('download() {')[1].split('\n\nif [[ -r "$PUBLIC_KEY" ]]')[0]
  const nodeChecks = 'if [[ -r "$PUBLIC_KEY" ]]' + nodeSource.split('if [[ -r "$PUBLIC_KEY" ]]')[1].split('\n# Carry forward unrelated environment')[0]
  const nodeKey = path.join(root, 'node-signing.pub')
  const nodeBinary = path.join(root, 'node-binary')
  const nodeSignature = path.join(root, 'node.sig')
  checked(['openssl', 'pkey', '-in', path.join(root, 'key'), '-pubout', '-out', nodeKey])
  const runNodeChecks = (arch, machine, command = nodeChecks) => {
    const stage = path.join(root, 'node-stage-' + arch)
    fs.mkdirSync(stage, { recursive: true })
    return runCommand(`set -euo pipefail
fail() { printf '%s\\n' "$*" >&2; exit 1; }
${downloadFunction}
URL=${quoted(master.origin)}
DOWNLOAD_URL=${quoted(master.origin + '/download')}
STAGE=${quoted(stage)}
PUBLIC_KEY=${quoted(path.join(root, 'not-installed-key'))}
KEY_EXPLICIT=0
OFFLINE_DIR=''
KEY_SHA256=''
ARCH=${arch}
ELF_MACHINE=${machine}
CURL_CA_ARGS=(--cacert ${quoted(certificate)})
${command}`, { NODE_PUBLIC_KEY: nodeKey, NODE_BINARY: nodeBinary, NODE_SIGNATURE: nodeSignature })
  }
  for (const [arch, machine] of [['amd64', 62], ['arm64', 183]]) {
    const binary = Buffer.alloc(64)
    Buffer.from('7f454c460201', 'hex').copy(binary)
    binary.writeUInt16LE(machine, 18)
    fs.writeFileSync(nodeBinary, binary)
    checked(['openssl', 'dgst', '-sha256', '-sign', path.join(root, 'key'), '-out', nodeSignature, nodeBinary])
    fs.rmSync(calls)
    const result = runNodeChecks(arch, machine)
    assert.equal(result.status, 0, result.stderr)
    const urls = fs.readFileSync(calls, 'utf8').trim().split('\n').map(line => line.match(/https:\/\/\S+/)?.[0])
    assert.deepEqual(urls, ['release-signing.pub', 'node_linux_' + arch, 'node_linux_' + arch + '.sig']
      .map(asset => master.origin + '/download/' + asset))
    assert.deepEqual(fs.readFileSync(path.join(root, 'node-stage-' + arch, 'node')), binary)
  }
  fs.rmSync(calls)
  const foreign = runNodeChecks('amd64', 62, `download 'https://outside.example.test/node' ${quoted(path.join(root, 'foreign'))}`)
  assert.notEqual(foreign.status, 0)
  assert.match(foreign.stderr, /仅允许从指定主控下载/)
  assert.equal(fs.existsSync(calls), false, 'foreign resources must be rejected before curl runs')
  console.log('Node CA bootstrap: browser fingerprint, online/offline and CLI commands, tamper rejection, TLS/HTTP, Master-only resources and cleanup passed. No live installation performed.')
} finally {
  fs.rmSync(root, { recursive: true, force: true })
}
