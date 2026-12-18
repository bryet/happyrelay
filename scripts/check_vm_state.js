const { execRemote } = require('./remote.js');

async function main() {
  const r = await execRemote(`
    systemctl is-active happyrelay-master.service
    journalctl -u happyrelay-master.service -n 100 --no-pager
  `);
  console.log(r.stdout);
  console.log(r.stderr);
}

main().catch(console.error);
