import assert from 'node:assert/strict'
import fs from 'node:fs'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

const source = fs.readFileSync(fileURLToPath(new URL('../src/ruleConfig.ts', import.meta.url)), 'utf8')
const compiled = ts.transpileModule(source, { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext } }).outputText
const { natMappingPort, natMappingPortChange, ruleConfig } = await import('data:text/javascript;base64,' + Buffer.from(compiled).toString('base64'))
assert.equal(natMappingPort(), 0)
assert.equal(natMappingPort({ config: '{"tunnel_public_port":40000}' }), 40000)
assert.deepEqual(ruleConfig({ config: JSON.stringify({ dest: ['localhost:8080', '[::1]:8081'] }) }).targets, ['localhost:8080', '[::1]:8081'])
const form = new FormData()
form.set('tunnel_public_port', '40000')
assert.deepEqual(natMappingPortChange(form, {}, true), { tunnel_public_port: 40000 })
assert.deepEqual(natMappingPortChange(form, { tunnel_public_port: 40000 }, true), {})
assert.deepEqual(natMappingPortChange(form, { tunnel_public_port: 40000 }, false), { tunnel_public_port: 0 })
form.set('tunnel_public_port', '')
assert.deepEqual(natMappingPortChange(form, {}, true), {})
assert.deepEqual(natMappingPortChange(form, { tunnel_public_port: 40000 }, true), { tunnel_public_port: 0 })
for (const value of ['-1', '0', '65536', '1.5', 'bad']) {
  form.set('tunnel_public_port', value)
  assert.throws(() => natMappingPortChange(form, {}, true), /1 至 65535/)
}
const editor = fs.readFileSync(fileURLToPath(new URL('../src/RuleEditor.tsx', import.meta.url)), 'utf8')
assert.ok(editor.includes('连接端口'))
assert.ok(!editor.includes('tunnel_listen_port'))
assert.ok(editor.includes('隧道入口') && editor.includes('隧道出口'))
const typesSource = fs.readFileSync(fileURLToPath(new URL('../src/NodeTypes.ts', import.meta.url)), 'utf8')
const typesJS = ts.transpileModule(typesSource, { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext } }).outputText
const { managedNodeTypes, nodeTypes, isManagedNode } = await import('data:text/javascript;base64,' + Buffer.from(typesJS).toString('base64'))
assert.deepEqual(managedNodeTypes.map(type => type.label), ['隧道入口', '隧道出口'])
assert.equal(isManagedNode('DeviceGroupType_OutboundByUser'), false)
assert.equal(isManagedNode('out'), true)
assert.equal(nodeTypes.find(type => type.value === 'DeviceGroupType_OutboundByUser')?.label, '单端隧道')
console.log('Rule editor: optional NAT-only mapping, empty/reset behavior, validation, loopback and separate single-tunnel management passed.')
