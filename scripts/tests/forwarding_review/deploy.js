const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { root, hosts, exec, upload, save } = require('./infra');

async function checked(host, command, input) {
  const result = await exec(host, command, input);
  if (result.code !== 0) throw new Error(host + ': ' + result.stderr + result.stdout);
  return result;
}
async function master(task) {
  if (!/^[A-Z][0-9]{2}$/.test(task)) throw new Error('Invalid task ID');
  const backup = '/opt/happyrelay/review-backups/' + task;
  const binary = path.join(root, 'release/bin/master_linux_amd64');
  const sha256 = crypto.createHash('sha256').update(fs.readFileSync(binary)).digest('hex');
  await checked(hosts.master, `mkdir -p ${backup} && if [ ! -f ${backup}/master ]; then cp -a /opt/happyrelay/master/bin/master ${backup}/master; fi`);
  // SQLite's backup API captures a coherent snapshot of the existing lab DB.
  await checked(hosts.master, 'python3 -', `import sqlite3, os\np='${backup}/data.db'\nif not os.path.exists(p):\n s=sqlite3.connect('/opt/happyrelay/master/data/data.db', timeout=10)\n d=sqlite3.connect(p)\n s.backup(d)\n d.close()\n s.close()\n`);
  await upload(hosts.master, binary, '/opt/happyrelay/master/tmp/master_review_next');
  try {
    await checked(hosts.master, 'chmod +x /opt/happyrelay/master/tmp/master_review_next && systemctl stop happyrelay-master.service && install -m 0755 /opt/happyrelay/master/tmp/master_review_next /opt/happyrelay/master/bin/master && systemctl start happyrelay-master.service');
    await checked(hosts.master, 'python3 -', "import urllib.request,time\nfor i in range(30):\n try:\n  r=urllib.request.urlopen('http://127.0.0.1:18888/api/v1/system/info',timeout=2)\n  assert r.status==200\n  break\n except Exception:\n  if i==29: raise\n  time.sleep(.5)\n");
    const actual = await checked(hosts.master, 'p=$(systemctl show happyrelay-master.service -p MainPID --value); sha256sum /proc/$p/exe');
    if (!actual.stdout.startsWith(sha256)) throw new Error('Deployed master hash mismatch');
    const result = { task, component: 'master', host: hosts.master, sha256, backup, deployedAt: new Date().toISOString() };
    save(task + '-deployment', result);
    save(task + '-master-deployment', result);
    console.log(JSON.stringify(result));
    return result;
  } catch (error) {
    await checked(hosts.master, `systemctl stop happyrelay-master.service; install -m 0755 ${backup}/master /opt/happyrelay/master/bin/master && systemctl start happyrelay-master.service`);
    throw error;
  }
}
async function nodes(task, phase = '') {
  if (!/^[A-Z][0-9]{2}$/.test(task)) throw new Error('Invalid task ID');
  if (phase && !/^[a-z0-9]+$/.test(phase)) throw new Error('Invalid deployment phase');
  const label = task + (phase ? '-' + phase : '');
  const binary = path.join(root, 'release/bin/node_linux_amd64');
  const sha256 = crypto.createHash('sha256').update(fs.readFileSync(binary)).digest('hex');
  const installed = [];
  try {
    // Bring the server up before the client prewarms its shared sessions.
    for (const [host, destination] of [[hosts.egress, '/opt/happyrelay/node/bin/node'], [hosts.ingress, '/opt/happyrelay/node/bin/node']]) {
      const backup = '/opt/happyrelay/review-backups/' + label;
      const remote = '/opt/happyrelay/review-tests/' + label;
      const current = await checked(host, 'p=$(systemctl show nyanpass-node -p MainPID --value); readlink /proc/$p/exe');
      if (current.stdout.trim() !== destination) throw new Error('Unexpected service executable on ' + host);
      await checked(host, `mkdir -p ${backup} ${remote} && if [ ! -f ${backup}/node ]; then cp ${destination} ${backup}/node; fi`);
      await upload(host, binary, remote + '/node.next');
      installed.push({ host, destination, backup });
      await checked(host, `systemctl stop nyanpass-node && install -m 755 ${remote}/node.next ${destination} && systemctl start nyanpass-node && systemctl is-active --quiet nyanpass-node`);
      const actual = await checked(host, 'p=$(systemctl show nyanpass-node -p MainPID --value); sha256sum /proc/$p/exe');
      if (!actual.stdout.startsWith(sha256)) throw new Error('Node hash mismatch on ' + host);
    }
    const result = { task, component: 'nodes', sha256, installed, deployedAt: new Date().toISOString() };
    save(label + '-deployment', result);
    save(label + '-nodes-deployment', result);
    console.log(JSON.stringify(result));
    return result;
  } catch (error) {
    for (const { host, destination, backup } of installed) await checked(host, `systemctl stop nyanpass-node && install -m 755 ${backup}/node ${destination} && systemctl start nyanpass-node`);
    throw error;
  }
}
async function backupNode(task, phase = '') {
  if (!/^[A-Z][0-9]{2}$/.test(task)) throw new Error('Invalid task ID');
  if (phase && !/^[a-z0-9]+$/.test(phase)) throw new Error('Invalid deployment phase');
  const label = task + (phase ? '-' + phase : '');
  const host = hosts.target, destination = '/opt/happyrelay/node/bin/node';
  const backup = '/opt/happyrelay/review-backups/' + label;
  const remote = '/opt/happyrelay/review-tests/' + label;
  const binary = path.join(root, 'release/bin/node_linux_amd64');
  const sha256 = crypto.createHash('sha256').update(fs.readFileSync(binary)).digest('hex');
  const current = await checked(host, 'p=$(systemctl show nyanpass-backup -p MainPID --value); readlink /proc/$p/exe');
  if (current.stdout.trim() !== destination) throw new Error('Existing backup service does not match inventory');
  await checked(host, `mkdir -p ${backup} ${remote} && if [ ! -f ${backup}/node ]; then cp ${destination} ${backup}/node; fi`);
  await upload(host, binary, remote + '/backup-node.next');
  try {
    await checked(host, `systemctl stop nyanpass-backup && install -m 755 ${remote}/backup-node.next ${destination} && systemctl start nyanpass-backup`);
    const actual = await checked(host, 'p=$(systemctl show nyanpass-backup -p MainPID --value); sha256sum /proc/$p/exe');
    if (!actual.stdout.startsWith(sha256)) throw new Error('Backup node hash mismatch');
    const result = { task, component: 'existing-backup-node', host, service: 'nyanpass-backup', sha256, backup, deployedAt: new Date().toISOString() };
    save(label + '-backup-node-deployment', result);
    console.log(JSON.stringify(result));
    return result;
  } catch (error) {
    await checked(host, `systemctl stop nyanpass-backup && install -m 755 ${backup}/node ${destination} && systemctl start nyanpass-backup`);
    throw error;
  }
}
module.exports = { checked, master, nodes, backupNode };
if (require.main === module) {
  const deploy = { master, nodes, backupNode }[process.argv[2]];
  if (!deploy) throw new Error('Expected: deploy.js master|nodes TASK');
  deploy(process.argv[3], process.argv[4]).catch(error => { console.error(error.message); process.exitCode = 1; });
}
