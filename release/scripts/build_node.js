const { execFileSync } = require('child_process');
const path = require('path');
const fs = require('fs');

const rootDir = path.resolve(__dirname, '..', '..');
const outDir = path.join(rootDir, 'release', 'bin');
fs.mkdirSync(outDir, { recursive: true });

for (const arch of ['amd64', 'arm64']) {
  console.log('[Build] Compiling node_linux_' + arch + '...');
  execFileSync('go', ['build', '-trimpath', '-ldflags', '-s -w', '-o', path.join(outDir, 'node_linux_' + arch), './cmd/node'], {
    cwd: rootDir, env: { ...process.env, CGO_ENABLED: '0', GOOS: 'linux', GOARCH: arch }, stdio: 'inherit',
  });
}
// Retain the legacy amd64 filename for existing packaging/deployment callers.
fs.copyFileSync(path.join(outDir, 'node_linux_amd64'), path.join(outDir, 'node_linux'));

console.log('[Build] Compiling node.exe (windows/amd64)...');
execFileSync('go', ['build', '-trimpath', '-ldflags', '-s -w', '-o', path.join(outDir, 'node.exe'), './cmd/node'], {
  cwd: rootDir, env: { ...process.env, CGO_ENABLED: '0', GOOS: 'windows', GOARCH: 'amd64' }, stdio: 'inherit',
});
console.log('[Success] Node binaries compiled into release/bin/');
