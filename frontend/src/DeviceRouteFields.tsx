import { useState } from 'react'
import { jsonObject, numeric, string, type Row } from './PageParts'
import { managedNodeTypes, nodeType } from './NodeTypes'

type Choice = { label: string; value: string }
const inboundType = 'DeviceGroupType_Inbound'
const isOutbound = (type: string) => type.startsWith('DeviceGroupType_Outbound')

export function DeviceRouteFields({ current, initialType, protocols }: { current?: Row; initialType?: string; protocols: Choice[] }) {
  const [type, setType] = useState(string(current?.type) || initialType || managedNodeTypes[0].value)
  let config: Row = {}
  try { config = jsonObject(current?.config) } catch { /* The JSON field can repair invalid legacy data. */ }
  const savedProtocol = string(config.protocol)

  return <div className="section-stack">
    <label className="field">节点类型<select name="type" value={nodeType(type)} required onChange={event => setType(event.target.value)}>
      {!nodeType(type) && <option value="" disabled>请选择节点类型</option>}
      {managedNodeTypes.map(item => <option value={item.value} key={item.value}>{item.label}</option>)}
    </select></label>
    {type === inboundType && <><label className="field">入口直出策略<select name="direct_policy" defaultValue={current ? numeric(config.direct_policy) : 1}>
      <option value={0}>禁止直出</option><option value={1}>允许直出</option><option value={2}>强制直出</option>
    </select></label>
      <label className="field">TLS 入站策略<select name="tls_inbound_policy" defaultValue={numeric(config.tls_inbound_policy)}>
        <option value={0}>关闭 TLS 入站</option><option value={1}>允许 TLS 入站（支持同端口 SNI 复用）</option><option value={2}>强制仅允许 TLS 入站</option>
      </select></label>
      <label className="probe-checkbox"><span>UDP 源进源出</span><input type="checkbox" name="udp_smart_bind" defaultChecked={config.udp_smart_bind === true} /></label>
      <p className="muted">开启后，已支持此功能的 Linux 入口使用请求抵达的本地地址回复 UDP。</p>
    </>}
    {isOutbound(type) && <>
      <label className="field">出口协议<select name="admin_protocol" defaultValue={savedProtocol}>
        <option value="">默认协议</option>
        {savedProtocol && !protocols.some(item => item.value === savedProtocol) && <option value={savedProtocol}>{savedProtocol}</option>}
        {protocols.map(item => <option value={item.value} key={item.value}>{item.label}</option>)}
      </select></label>
    </>}
  </div>
}

export function readDeviceRoute(form: FormData, values: Row, current?: Row): Row {
  const type = string(form.get('type'))
  const config = jsonObject(values.config)
  let original: Row = {}
  try { original = jsonObject(current?.config) } catch { /* Preserve the replacement JSON below. */ }
  if (form.has('direct_policy') && numeric(form.get('direct_policy')) !== numeric(original.direct_policy)) config.direct_policy = numeric(form.get('direct_policy'))
  if (form.has('tls_inbound_policy') && numeric(form.get('tls_inbound_policy')) !== numeric(original.tls_inbound_policy)) config.tls_inbound_policy = numeric(form.get('tls_inbound_policy'))
  if (type === inboundType && form.has('udp_smart_bind') !== (original.udp_smart_bind === true)) {
    config.udp_smart_bind = form.has('udp_smart_bind')
  }
  if (form.has('admin_protocol') && string(form.get('admin_protocol')) !== string(original.protocol)) {
    const value = string(form.get('admin_protocol'))
    if (value) config.protocol = value
    else delete config.protocol
  }
  const { config: raw, ...fields } = values
  const configChanged = JSON.stringify(config) !== JSON.stringify(original) || (typeof current?.config === 'string' && !!current.config && raw !== undefined && !Object.keys(original).length && current.config.trim() !== '{}')
  return {
    ...fields,
    type,
    ...(configChanged || !current ? { config } : {}),
  }
}
