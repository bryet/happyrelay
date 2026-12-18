const fs = require('fs');
const { execFileSync } = require('child_process');
const path = require('path');
const { createHash } = require('crypto');

const rootDir = path.resolve(__dirname, '..', '..');
const binDir = path.join(rootDir, 'release', 'bin');
const distDir = path.join(rootDir, 'release', 'dist');
const downloadDir = path.join(rootDir, 'public', 'download');
const signingKey = process.env.HYPERRELAY_RELEASE_SIGNING_KEY;
const web = process.argv.includes('--web');
const binaries = new Map();

if (!signingKey || !fs.existsSync(signingKey)) {
  console.error('[Error] Set HYPERRELAY_RELEASE_SIGNING_KEY to the private signing key file.');
  process.exit(1);
}
for (const arch of ['amd64', 'arm64']) {
  const preferred = path.join(binDir, 'node_linux_' + arch);
  const legacy = path.join(binDir, 'node_linux');
  if (fs.existsSync(preferred)) binaries.set(arch, preferred);
  else if (arch === 'amd64' && fs.existsSync(legacy)) binaries.set(arch, legacy);
}
if (!binaries.has('amd64') || (web && !binaries.has('arm64'))) {
  console.error('[Error] Build the Linux node binaries with build_node.js before packaging.');
  process.exit(1);
}

fs.mkdirSync(distDir, { recursive: true });
if (web) fs.mkdirSync(downloadDir, { recursive: true });
const tmpDir = fs.mkdtempSync(path.join(distDir, 'offline-'));
const members = ['offline.sh', 'hyperrelay-install.sh', 'release-signing.pub', 'rel_nodeclient', 'rel_nodeclient.sig'];

function publish(source, destination) {
  const temporary = destination + '.new';
  fs.copyFileSync(source, temporary);
  fs.renameSync(temporary, destination);
}
function archive(destination) {
  execFileSync('tar', ['-czf', destination + '.new', '-C', tmpDir, ...members]);
  fs.renameSync(destination + '.new', destination);
  console.log('[Success] ' + path.relative(rootDir, destination));
}

try {
  // Online and offline deployment share the exact same installer implementation.
  fs.copyFileSync(path.join(rootDir, 'scripts', 'release', 'offline.sh'), path.join(tmpDir, 'offline.sh'));
  fs.copyFileSync(path.join(downloadDir, 'hyperrelay-install.sh'), path.join(tmpDir, 'hyperrelay-install.sh'));
  fs.chmodSync(path.join(tmpDir, 'offline.sh'), 0o755);
  fs.chmodSync(path.join(tmpDir, 'hyperrelay-install.sh'), 0o755);
  const publicKey = path.join(tmpDir, 'release-signing.pub');
  execFileSync('openssl', ['pkey', '-in', signingKey, '-pubout', '-out', publicKey]);
  const keyDigest = createHash('sha256').update(fs.readFileSync(publicKey)).digest('hex');

  for (const [arch, binary] of binaries) {
    const stagedNode = path.join(tmpDir, 'rel_nodeclient');
    const signature = stagedNode + '.sig';
    fs.copyFileSync(binary, stagedNode);
    execFileSync('openssl', ['dgst', '-sha256', '-sign', signingKey, '-out', signature, stagedNode]);
    execFileSync('openssl', ['dgst', '-sha256', '-verify', publicKey, '-signature', signature, stagedNode]);
    archive(path.join(distDir, 'hyperrelay-offline-linux-' + arch + '.tar.gz'));
    if (arch === 'amd64') archive(path.join(distDir, 'deploy_pkg.tar.gz'));
    if (web) {
      publish(stagedNode, path.join(downloadDir, 'node_linux_' + arch));
      publish(signature, path.join(downloadDir, 'node_linux_' + arch + '.sig'));
      archive(path.join(downloadDir, 'hyperrelay-offline-linux-' + arch + '.tar.gz'));
    }
  }
  if (web) {
    publish(publicKey, path.join(downloadDir, 'release-signing.pub'));
    const digestFile = path.join(tmpDir, 'release-signing.pub.sha256');
    fs.writeFileSync(digestFile, keyDigest + '\n');
    publish(digestFile, path.join(downloadDir, 'release-signing.pub.sha256'));
  }
} finally {
  if (path.dirname(path.resolve(tmpDir)) === distDir) fs.rmSync(tmpDir, { recursive: true, force: true });
}
