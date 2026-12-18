const { execHost, uploadFileToHost } = require('./remote.js');
const path = require('path');
const crypto = require('crypto');
const quote = value => "'" + value.replaceAll("'", "'\"'\"'") + "'";
const masterURL = process.env.HAPPYRELAY_MASTER_URL || 'http://192.168.0.194:18888';

async function deployNode(host, token, outbound) {
  if (!token) throw new Error('Node token is required');
  const temporary = '/opt/happyrelay/.node-deploy-' + crypto.randomBytes(6).toString('hex');
  const prepared = await execHost(host, 'mkdir -p ' + quote(temporary) + ' && chmod 700 ' + quote(temporary));
  if (prepared.code !== 0) throw new Error('Cannot prepare native Node staging directory');
  try {
    await uploadFileToHost(host, path.join(__dirname, '../public/download/happyrelay-install.sh'), temporary + '/install.sh');
    const args = [outbound ? '-o' : '--inbound', '-t', quote(token), '-u', quote(masterURL)];
    if (masterURL.startsWith('http://')) args.push('--trust-private-network');
    const result = await execHost(host, 'bash ' + quote(temporary + '/install.sh') + ' ' + args.join(' '));
    if (result.code !== 0) throw new Error('Native Node installation failed: ' + result.stderr);
    const status = await execHost(host, 'systemctl is-active happyrelay-node.service');
    if (status.code !== 0) throw new Error('Node service is not active');
    console.log(host + ': ' + status.stdout.trim());
  } finally {
    await execHost(host, 'rm -rf -- ' + quote(temporary));
  }
}
async function main() {
  await deployNode('192.168.0.235', process.env.HAPPYRELAY_REVIEW_NODE_TOKEN_1 || '', false);
  await deployNode('192.168.0.206', process.env.HAPPYRELAY_REVIEW_NODE_TOKEN_2 || '', true);
}
main().catch(error => { console.error(error.message); process.exitCode = 1; });
