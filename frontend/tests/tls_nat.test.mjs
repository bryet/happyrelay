import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createServer } from 'vite'

const vite = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  server: { middlewareMode: true, watch: null, hmr: false },
  optimizeDeps: { noDiscovery: true },
})
after(() => vite.close())
const { RuleEditor } = await vite.ssrLoadModule('/src/RuleEditor.tsx')
const { DeviceRouteFields, readDeviceRoute } = await vite.ssrLoadModule('/src/DeviceRouteFields.tsx')
const { ruleConfig, entryEndpoint } = await vite.ssrLoadModule('/src/ruleConfig.ts')
const group = { id: 3, name: 'Ingress', type: 'DeviceGroupType_Inbound', port_range: '10443,12000-12999',
  config: JSON.stringify({ direct_policy: 1, tls_inbound_policy: 1 }) }
const rule = { id: 1, name: 'A', listen_port: 10443,
  device_group_in: group.id, device_group_out: 0,
  config: JSON.stringify({ dest: ['localhost:9000'], tls: [{ sni: 'a.test', alpn: ['h2'] }, {}] }) }

test('TLS policy and direct routing are saved together', () => {
  const html = renderToStaticMarkup(createElement(DeviceRouteFields, { current: group, protocols: [] }))
  assert.match(html, /name="tls_inbound_policy"/)
  const form = new FormData()
  form.set('type', group.type)
  form.set('tls_inbound_policy', '2')
  const result = readDeviceRoute(form, { config: group.config }, group)
  assert.deepEqual(result.config, { direct_policy: 1, tls_inbound_policy: 2 })
})

test('new ingress node defaults to allowing direct forwarding while edits preserve saved policy', () => {
  const newNodeHtml = renderToStaticMarkup(createElement(DeviceRouteFields, { initialType: group.type, protocols: [] }))
  assert.match(newNodeHtml, /<option value="1" selected="">允许直出<\/option>/)
  const existingNodeHtml = renderToStaticMarkup(createElement(DeviceRouteFields, {
    current: { ...group, config: '{"direct_policy":0}' }, protocols: [],
  }))
  assert.match(existingNodeHtml, /<option value="0" selected="">禁止直出<\/option>/)
})

test('edit form shows local port, ALPN, fallback and TCP-only TLS', () => {
  const html = renderToStaticMarkup(createElement(RuleEditor, { rule, groups: [group] }))
  assert.match(html, /value="10443"/)
  assert.match(html, /允许范围 10443,12000-12999/)
  assert.match(html, /value="a\.test, \*"/)
  assert.match(html, /value="h2"/)
  assert.match(html, /<option[^>]*disabled[^>]*>UDP<\/option>/)
  assert.equal(entryEndpoint('edge.test', rule.listen_port), 'edge.test:10443')
  assert.equal(entryEndpoint('edge.test:28888', rule.listen_port, 30443), 'edge.test:30443')
  assert.equal(entryEndpoint('edge.test', rule.listen_port, 0), 'edge.test:10443')
  assert.match(html, /name="connect_port"[^>]*placeholder="选填"/)
  assert.equal(ruleConfig({ ...rule, config: '{"tls":true}' }).tls.length, 1)
  assert.equal(ruleConfig({ ...rule, config: '{"tls":false}' }).tls.length, 0)
})

test('rule form keeps mapped connection port separate from local listener port', () => {
  const mappedRule = { ...rule, connect_port: 30443 }
  const html = renderToStaticMarkup(createElement(RuleEditor, { rule: mappedRule, groups: [group] }))
  assert.match(html, /class="dialog rule-editor-dialog"/)
  assert.match(html, /name="port"[^>]*value="10443"/)
  assert.match(html, /name="connect_port"[^>]*placeholder="选填"[^>]*value="30443"/)
  assert.ok(html.indexOf('隧道入口') < html.indexOf('连接端口'))
  assert.ok(html.indexOf('连接端口') < html.indexOf('监听端口'))
})

test('required TLS locks the switch and suppresses UDP for an existing plain rule', () => {
  const required = { ...group, config: '{"direct_policy":1,"tls_inbound_policy":2}' }
  const plain = { ...rule, config: '{"protocol":"udp","dest":["localhost:9000"]}' }
  const html = renderToStaticMarkup(createElement(RuleEditor, { rule: plain, groups: [required] }))
  assert.match(html, /<input[^>]*type="checkbox"[^>]*disabled[^>]*checked/)
  assert.match(html, /<option[^>]*selected[^>]*>TCP<\/option>/)
})
