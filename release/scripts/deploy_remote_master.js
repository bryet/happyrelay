const { deploy } = require('../../scripts/deploy_master_live.js');

deploy().catch(error => { console.error(error.message); process.exitCode = 1; });
