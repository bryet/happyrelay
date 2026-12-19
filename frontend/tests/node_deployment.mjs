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
const script = new URL('/download/happyrelay-install.sh', master)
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
url='' output='' ca='' insecure=0
printf '%s\\n' "$*" >> "$CURL_CALLS"
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o) output="$2"; shift 2 ;;
    --cacert) ca="$2"; shift 2 ;;
    --insecure) insecure=1; shift ;;
    https://*) url="$1"; shift ;;
    *) shift ;;
  esac
done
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
  const command = nodeInstallCommand(script, args, master, fingerprint)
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

  const publicTLS = nodeInstallCommand(script, args, master)
  assert.ok(!publicTLS.includes('--insecure'))
  assert.ok(!publicTLS.includes('--ca-cert'))
  assert.ok(publicTLS.includes("--proto '=https'"))
  const httpMaster = new URL('http://master.example.test:18888')
  const http = nodeInstallCommand(new URL('/download/happyrelay-install.sh', httpMaster), args, httpMaster)
  assert.ok(http.includes("--proto '=http'"))
  assert.ok(!http.includes('--insecure'))
  const overseas = nodeInstallCommand(new URL('https://downloads.example.test/install.sh'), args, master, fingerprint)
  assert.equal(overseas.match(/--cacert/g), null, 'a public external script uses system roots')
  assert.ok(overseas.includes('--ca-cert'))
  assert.throws(() => nodeInstallCommand(script, args, master, 'bad-fingerprint'), /指纹无效/)
  assert.throws(() => nodeInstallCommand(script, args, httpMaster, fingerprint), /指纹无效/)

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
  console.log('Node CA bootstrap: browser fingerprint, online/offline and CLI commands, tamper rejection, TLS/HTTP and cleanup passed. No live installation performed.')
} finally {
  fs.rmSync(root, { recursive: true, force: true })
}
