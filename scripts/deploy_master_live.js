const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { execFileSync } = require('child_process');
const { execRemote, uploadFile } = require('./remote.js');

const root = path.resolve(__dirname, '..');
const app = '/opt/happyrelay/master';
const service = 'happyrelay-master.service';
const q = value => "'" + value.replaceAll("'", "'\"'\"'") + "'";

async function checked(command) {
  const result = await execRemote(command);
  if (result.code !== 0) throw new Error('Native deployment command failed: ' + result.stderr);
  return result;
}

async function deploy() {
  await checked('test -f ' + app + '/config/config.yml && systemctl cat ' + service + ' >/dev/null');
  const platform = (await checked('uname -m')).stdout.trim();
  const arch = { x86_64: 'amd64', aarch64: 'arm64', arm64: 'arm64' }[platform];
  if (!arch) throw new Error('Unsupported Linux architecture: ' + platform);
  const preferred = path.join(root, 'release/bin/master_linux_' + arch);
  const binary = process.env.HAPPYRELAY_MASTER_BINARY || (fs.existsSync(preferred) ? preferred : path.join(root, 'release/bin/master_linux_amd64'));
  if (!fs.existsSync(binary)) throw new Error('Build the native Master binary first.');
  const consoleDir = path.join(root, 'frontend/dist');
  if (!fs.existsSync(path.join(consoleDir, 'index.html'))) throw new Error('Build the console frontend first.');
  const id = Date.now() + '-' + crypto.randomBytes(4).toString('hex');
  const remote = app + '/tmp/deploy-' + id;
  const backup = app + '/backups/deploy-' + id;
  const image = fs.readFileSync(binary);
  if (image.length < 20 || image.subarray(0,4).toString('hex') !== '7f454c46' || image.readUInt16LE(18) !== (arch === 'amd64' ? 62 : 183)) throw new Error('Master binary architecture mismatch.');
  const digest = crypto.createHash('sha256').update(image).digest('hex');
  const temporaryRoot = process.env.HAPPYRELAY_DEPLOY_STAGING || '/opt/happyrelay/master/tmp';
  fs.mkdirSync(temporaryRoot, {recursive:true});
  const local = fs.mkdtempSync(path.join(temporaryRoot, 'deploy-'));
  try {
    const publicDir = path.join(local, 'public');
    fs.cpSync(path.join(root, 'public'), publicDir, {
      recursive: true,
      filter: source => {
        const relative = path.relative(path.join(root, 'public'), source);
        return !/^(console|docs)(\/|$)/.test(relative) &&
          !/^download\/(node_|release-signing\.|.*\.sig$|.*\.tar\.gz$)/.test(relative);
      },
    });
    fs.cpSync(consoleDir, path.join(publicDir, 'console'), { recursive: true });
    fs.cpSync(path.join(root, 'docs/manual/site'), path.join(publicDir, 'docs'), { recursive: true });
    fs.copyFileSync(path.join(root, 'scripts/release/offline.sh'), path.join(local, 'offline.sh'));
    const archive = path.join(local, 'public.tar.gz');
    execFileSync('tar', ['-czf', archive, '-C', local, 'public', 'offline.sh']);
    await checked('mkdir -p ' + q(remote) + ' ' + q(backup) + ' && chmod 700 ' + q(remote) + ' ' + q(backup));
    await uploadFile(binary, remote + '/master.next');
    await uploadFile(archive, remote + '/public.tar.gz');
    await checked([
      'set -euo pipefail',
      'cp -a ' + app + '/bin/master ' + q(backup + '/master'),
      'cp -a ' + app + '/config/config.yml ' + q(backup + '/config.yml'),
      'cp -a ' + app + '/public ' + q(backup + '/public'),
      'rollback() { systemctl stop ' + service + ' || true; install -m 0755 ' + q(backup + '/master') + ' ' + app + '/bin/master; rm -rf ' + app + '/public; cp -a ' + q(backup + '/public') + ' ' + app + '/public; systemctl start ' + service + '; }',
      'trap rollback ERR',
      'systemctl stop ' + service,
      'tar -xzf ' + q(remote + '/public.tar.gz') + ' -C ' + q(remote),
      'install -m 0755 ' + q(remote + '/master.next') + ' ' + app + '/bin/master',
      'for directory in assets console docs; do rm -rf ' + app + '/public/$directory; cp -a ' + remote + '/public/$directory ' + app + '/public/$directory; done',
      'for file in index.html tz.html tz2.html terminal.html favicon.ico; do if [ -f ' + remote + '/public/$file ]; then cp -a ' + remote + '/public/$file ' + app + '/public/$file; fi; done',
      'cp -a ' + remote + '/public/download/. ' + app + '/public/download/',
      'package=$(mktemp -d ' + app + '/.node-package.XXXXXXXX)',
      'cp ' + remote + '/offline.sh "$package/offline.sh"',
      'cp ' + app + '/public/download/happyrelay-install.sh "$package/happyrelay-install.sh"',
      'if [ -f ' + app + '/public/download/release-signing.pub ]; then',
      'cp ' + app + '/public/download/release-signing.pub "$package/release-signing.pub"',
      'for arch in amd64 arm64; do',
      'binary=' + app + '/public/download/node_linux_$arch',
      'if [ -f "$binary" ] && [ -f "$binary.sig" ]; then',
      'openssl dgst -sha256 -verify "$package/release-signing.pub" -signature "$binary.sig" "$binary" >/dev/null',
      'cp "$binary" "$package/rel_nodeclient"; cp "$binary.sig" "$package/rel_nodeclient.sig"',
      'tar -czf ' + app + '/public/download/happyrelay-offline-linux-$arch.tar.gz.new -C "$package" offline.sh happyrelay-install.sh release-signing.pub rel_nodeclient rel_nodeclient.sig',
      'mv ' + app + '/public/download/happyrelay-offline-linux-$arch.tar.gz.new ' + app + '/public/download/happyrelay-offline-linux-$arch.tar.gz',
      'fi; done; fi',
      'rm -rf "$package"',
      'systemctl start ' + service,
      'python3 - <<\'PY\'',
      'import json,pathlib,ssl,time,urllib.request',
      'lines=pathlib.Path("/opt/happyrelay/master/config/config.yml").read_text().splitlines()',
      'settings=dict(line.split(":",1) for line in lines if line.startswith(("listen:","tls-cert:")))',
      'port=settings["listen"].strip().strip("\\\"\\\'").rsplit(":",1)[-1]',
      'scheme="https" if settings.get("tls-cert","").strip().strip("\\\"\\\'") else "http"',
      'for attempt in range(30):',
      ' try:',
      '  with urllib.request.urlopen(scheme+"://127.0.0.1:"+port+"/api/v1/system/info",context=ssl._create_unverified_context(),timeout=3) as response: assert json.load(response)["code"]==0',
      '  break',
      ' except Exception:',
      '  if attempt==29: raise',
      '  time.sleep(1)',
      'PY',
      'pid=$(systemctl show ' + service + ' -p MainPID --value)',
      'test "$(sha256sum /proc/$pid/exe | awk \'{print $1}\')" = ' + q(digest),
      'trap - ERR',
    ].join('\n'));
    console.log(JSON.stringify({ service, architecture: arch, sha256: digest, backup, deployed: true }));
  } finally {
    fs.rmSync(local, { recursive: true, force: true });
  }
}

module.exports = { deploy };
if (require.main === module) deploy().catch(error => { console.error(error.message); process.exitCode = 1; });
