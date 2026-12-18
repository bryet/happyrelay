import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..')
const scope = JSON.parse(fs.readFileSync(path.join(root,'docs/noncommercial-scope.json')))
const routes = fs.readFileSync(path.join(root,'frontend/src/routes.tsx'),'utf8')
for (const route of scope.retired_routes) assert.ok(!routes.includes(`route: '${route}'`), route)
for (const route of scope.primary_routes) assert.ok(routes.includes(`route: '${route}'`), route)
const retired = /套餐|充值|返佣|邀请返|兑换码|订阅与余额|license_expire|allow_looking_glass|quota_blocked|\/admin\/users\//
for (const folder of ['frontend/dist','docs/manual/site']) {
  const walk = p => fs.readdirSync(p,{withFileTypes:true}).flatMap(e=>e.isDirectory()?walk(path.join(p,e.name)):[path.join(p,e.name)])
  for (const p of walk(path.join(root,folder))) if (/\.(html|js|json)$/.test(p)) assert.ok(!retired.test(fs.readFileSync(p,'utf8')), p)
}
for (const folder of ['public']) {
  const base = path.join(root,folder)
  assert.ok(fs.readFileSync(path.join(base,'index.html'),'utf8').includes('/console/'))
  assert.ok(!fs.readdirSync(path.join(base,'assets')).some(f=>f.startsWith('index-')), folder+' legacy bundle')
}
console.log('Retired routes, current bundle, manuals and root entry checks passed.')
