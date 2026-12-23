export const nodeTypes = [
  { value: 'DeviceGroupType_Inbound', label: '隧道入口' },
  { value: 'DeviceGroupType_OutboundBySite', label: '隧道出口' },
] as const

export const managedNodeTypes = nodeTypes

export const isManagedNode = (value: unknown) => managedNodeTypes.some(type => type.value === nodeType(value))

export function nodeType(value: unknown): string {
  switch (value) {
    case 'in': case 'inbound': case 'inbound_by_site': case 'DeviceGroupType_Inbound':
      return 'DeviceGroupType_Inbound'
    case 'out': case 'outbound': case 'outbound_by_site': case 'DeviceGroupType_OutboundBySite':
      return 'DeviceGroupType_OutboundBySite'
    default:
      return ''
  }
}

export const nodeTypeLabel = (value: unknown) => nodeTypes.find(type => type.value === nodeType(value))?.label || '不支持的节点类型'
