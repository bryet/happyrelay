import { Activity, ArrowLeftRight, LayoutDashboard, Network } from 'lucide-react'
import type { Context, Row } from './PageParts'
import type { Account } from './api'
import { AuditLogs } from './AdminPages'
import { BackupPage } from './BackupPage'
import { Devices, Nodes, Terminal } from './NodePages'
import { Dashboard, Profile, type ProfileChange } from './UserPages'
import { Rules } from './Rules'

export const userRoutes = [
  { route: '/', label: '概览', Icon: LayoutDashboard, render: (context: Context, user: Row) => <Dashboard context={context} user={user} /> },
  { route: '/forward_rules', label: '转发规则', Icon: ArrowLeftRight, render: (context: Context) => <Rules {...context} /> },
  { route: '/nodemg', label: '节点管理', Icon: Network, render: (context: Context) => <Devices context={context} /> },
  { route: '/nodes', label: '节点探针', Icon: Activity, render: (context: Context, user: Row) => <Nodes context={context} userId={Number(user.id)} compact={false} /> },
]

export function pageFor(path: string, context: Context, user: Account, onCredentialsChanged: (change: ProfileChange) => void) {
  if (path === '/backup') return { label: '备份恢复', content: <BackupPage context={context} /> }
  if (path === '/userinfo') return { label: '个人资料', content: <Profile context={context} username={user.username} onCredentialsChanged={onCredentialsChanged} /> }
  if (path === '/nodes/compact') return { label: '节点探针', content: <Nodes context={context} userId={Number(user.id)} compact /> }
  if (path.startsWith('/terminal/')) return { label: '节点终端', content: <Terminal key={path} handle={path.split('/')[2]} context={context} /> }
  if (path === '/audit_logs') return { label: '审计日志', content: <AuditLogs context={context} /> }
  const route = userRoutes.find(item => item.route === path)
  if (route) return { label: route.label, content: route.render(context, user) }
  return { label: '页面不存在', content: <section className="panel-block section-stack">
    <h1>页面不存在</h1><a className="text-link" href="#/">返回概览</a>
  </section> }
}
