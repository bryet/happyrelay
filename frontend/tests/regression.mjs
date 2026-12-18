// Run against an isolated Master; public registration must be enabled in its deployment fixture.
import assert from 'node:assert/strict'
import fs from 'node:fs'
import {randomBytes} from 'node:crypto'
import puppeteer from 'puppeteer-core'
const base = process.env.CONSOLE_TEST_BASE
assert.equal(new URL(base).hostname,'127.0.0.1','Use an isolated loopback Master')
const username = process.env.CONSOLE_TEST_ADMIN || 'console-admin'
const password = process.env.CONSOLE_TEST_PASSWORD
assert.ok(password)
const scope = JSON.parse(fs.readFileSync(new URL('../../docs/noncommercial-scope.json',import.meta.url)))
async function api(path,method='GET',body,token) {
 const response=await fetch(base+'/api/v1'+path,{method,headers:{'Content-Type':'application/json',...(token?{Token:token}:{})},body:body?JSON.stringify(body):undefined})
 return {status:response.status,...await response.json()}
}
const admin=await api('/auth/login','POST',{username,password});assert.equal(admin.code,0)
const name='nc-'+randomBytes(6).toString('hex')
const ordinary=await api('/auth/register','POST',{username:name,password:randomBytes(12).toString('hex')});assert.equal(ordinary.code,0,'Enable basic registration in the isolated fixture')
for(const token of ['',ordinary.data,admin.data]) for(const p of scope.retired_api_prefixes) {
 const result=await api(p+'/retired','POST',{},token);assert.equal(result.status,410,p)
}
const browser=await puppeteer.launch({executablePath:process.env.CONSOLE_TEST_CHROMIUM||'/usr/bin/chromium',headless:true,args:['--no-sandbox','--disable-dev-shm-usage']})
try {
 for(const token of [admin.data,ordinary.data]) for(const width of [1440,390]) for(const locale of ['zh-CN','en-US']) {
  const page=await browser.newPage();await page.setViewport({width,height:960})
  await page.goto(base+'/console/');await page.evaluate((t,l)=>{sessionStorage.setItem('happyrelay.console.session',t);localStorage.setItem('happyrelay.console.locale',l)},token,locale);await page.reload()
  await page.waitForSelector('.workspace')
  const nav=await page.$$eval('.nav-item',items=>items.map(i=>i.getAttribute('href')))
  for(const route of scope.retired_routes) assert.ok(!nav.includes('#'+route),route)
  for(const route of scope.retired_routes) {
   await page.goto(base+'/console/#'+route)
   await page.waitForFunction(()=>document.querySelector('.page-body')?.textContent?.match(/页面不存在|访问受限|Page Not Found|Access Restricted/))
  }
  for(const route of scope.primary_routes.filter(r=>token===admin.data||!r.startsWith('/admin/'))) {
   await page.goto(base+'/console/#'+route);await page.waitForSelector('.page-body h1')
   assert.ok(!/套餐|余额|返佣|充值|续费/.test(await page.$eval('.page-body',el=>el.textContent)))
  }
  await page.close()
 }
 console.log('Six primary pages and retirement checks passed for admin/user and desktop/mobile.')
} finally {await browser.close();await api('/auth/logout','POST',{},ordinary.data);await api('/auth/logout','POST',{},admin.data)}
