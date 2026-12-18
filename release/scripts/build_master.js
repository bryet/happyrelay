const { execFileSync } = require('child_process');
const path = require('path');
const fs = require('fs');
const rootDir = path.resolve(__dirname, '..', '..');
const outDir = path.join(rootDir, 'release', 'bin');
fs.mkdirSync(outDir, { recursive: true });
for (const arch of ['amd64', 'arm64']) {
  console.log('[Build] Compiling master_linux_' + arch + '...');
  execFileSync('go', ['build', '-trimpath', '-ldflags', '-s -w', '-o', path.join(outDir, 'master_linux_' + arch), './cmd/master'], {
    cwd: rootDir, env: { ...process.env, CGO_ENABLED: '0', GOOS: 'linux', GOARCH: arch }, stdio: 'inherit',
  });
}
console.log('[Build] Compiling master.exe (windows/amd64)...');
execFileSync('go', ['build', '-trimpath', '-ldflags', '-s -w', '-o', path.join(outDir, 'master.exe'), './cmd/master'], {
  cwd: rootDir, env: { ...process.env, CGO_ENABLED: '0', GOOS: 'windows', GOARCH: 'amd64' }, stdio: 'inherit',
});
console.log('[Success] Master binaries compiled into release/bin/');
