import { Activity, ArrowLeftRight, LayoutDashboard, Network } from 'lucide-react'
import { LoadState, type Context, type Row } from './PageParts'
import { AuditLogs } from './AdminPages'
import { Devices, Nodes, Terminal } from './NodePages'
import { Dashboard, Profile } from './UserPages'
import { Rules } from './Rules'

export const userRoutes = [
  { route: '/', label: '概览', Icon: LayoutDashboard, render: (context: Context, user: Row) => <Dashboard context={context} user={user} /> },
  { route: '/forward_rules', label: '转发规则', Icon: ArrowLeftRight, render: (context: Context) => <Rules {...context} /> },
  { route: '/device_group', label: '单端隧道', Icon: Network, render: (context: Context, user: Row) => <Devices context={context} admin={false} user={user} /> },
  { route: '/nodes', label: '节点探针', Icon: Activity, render: (context: Context, user: Row) => <Nodes context={context} admin={!!user.admin} userId={Number(user.id)} compact={false} /> },
]

export const adminRoutes = [
  { route: '/nodemg', label: '节点管理', Icon: Network, render: (context: Context, user: Row) => <Devices context={context} admin user={user} /> },
]

export function pageFor(path: string, context: Context, user: Row, siteInfo: Row, site: Parameters<typeof LoadState>[0]) {
  const isAdminRoute = adminRoutes.some(route => route.route === path)
  if (!user.admin && (isAdminRoute || path.startsWith('/admin/') || path.startsWith('/terminal/'))) {
    return { label: '访问受限', content: <section className="panel-block section-stack">
      <h1>访问受限</h1><p>此页面需要管理员权限。</p><a className="text-link" href="#/">返回概览</a>
    </section> }
  }
  if (path === '/userinfo') return { label: '个人资料', content: <Profile context={context} /> }
  if (path === '/nodes/compact') return { label: '节点探针', content: <Nodes context={context} admin={!!user.admin} userId={Number(user.id)} compact /> }
  if (path.startsWith('/terminal/')) return { label: '节点终端', content: <Terminal key={path} handle={path.split('/')[2]} context={context} /> }
  if (path === '/admin/audit_logs') return { label: '审计日志', content: <AuditLogs context={context} /> }
  const route = [...userRoutes, ...adminRoutes].find(item => item.route === path)
  if (route) return { label: route.label, content: route.render(context, user) }
  return { label: '页面不存在', content: <section className="panel-block section-stack">
    <h1>页面不存在</h1><a className="text-link" href="#/">返回概览</a>
  </section> }
}
