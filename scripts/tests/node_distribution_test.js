const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { stageNodeBinaries } = require('../deploy_master_live.js');

const root = fs.mkdtempSync(path.join(os.tmpdir(), 'happyrelay-node-distribution-'));
const elf = machine => {
  const bytes = Buffer.alloc(64);
  Buffer.from('7f454c460201', 'hex').copy(bytes);
  bytes.writeUInt16LE(machine, 18);
  return bytes;
};

try {
  const binaries = path.join(root, 'bin');
  fs.mkdirSync(binaries);
  const amd64 = elf(62);
  const arm64 = elf(183);
  fs.writeFileSync(path.join(binaries, 'node_linux_amd64'), amd64);
  fs.writeFileSync(path.join(binaries, 'node_linux_arm64'), arm64);
  const publicDir = path.join(root, 'public');
  const hashes = stageNodeBinaries(publicDir, binaries);
  for (const [arch, content] of [['amd64', amd64], ['arm64', arm64]]) {
    assert.deepEqual(fs.readFileSync(path.join(publicDir, 'download', 'node_linux_' + arch)), content);
    assert.equal(hashes[arch], crypto.createHash('sha256').update(content).digest('hex'));
  }
  fs.rmSync(path.join(binaries, 'node_linux_arm64'));
  const missing = path.join(root, 'missing-public');
  assert.throws(() => stageNodeBinaries(missing, binaries), /arm64 Node binary/);
  assert.equal(fs.existsSync(missing), false);
  fs.writeFileSync(path.join(binaries, 'node_linux_arm64'), amd64);
  const wrong = path.join(root, 'wrong-public');
  assert.throws(() => stageNodeBinaries(wrong, binaries), /architecture mismatch: arm64/);
  assert.equal(fs.existsSync(wrong), false);
  console.log('Node distribution: both architectures staged; missing/wrong binaries rejected before publication.');
} finally {
  fs.rmSync(root, { recursive: true, force: true });
}
