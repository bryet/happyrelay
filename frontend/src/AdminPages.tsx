import { useState, type FormEvent } from 'react'
import { DataTable, date, LoadState, numeric, PageTitle, string, useResource, type Context, type Row } from './PageParts'

export function AuditLogs({ context }: { context: Context }) {
  const [page, setPage] = useState(1)
  const [admin, setAdmin] = useState('')
  const [keyword, setKeyword] = useState('')
  const [applied, setApplied] = useState({ admin: '', keyword: '' })
  const qs = new URLSearchParams({ page: String(page), size: '20' })
  if (applied.admin) qs.set('admin', applied.admin)
  if (applied.keyword) qs.set('keyword', applied.keyword)
  const logs = useResource<{ list?: Row[]; total?: number }>(`/admin/audit_logs?${qs.toString()}`, context)
  const rows = logs.data?.list ?? []
  const total = numeric(logs.data?.total)
  const totalPages = Math.max(1, Math.ceil(total / 20))

  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setPage(1)
    setApplied({ admin: admin.trim(), keyword: keyword.trim() })
  }

  return <>
    <PageTitle title="审计日志" description="记录管理员的设备配置与节点维护操作。">
      <button type="button" className="button" onClick={logs.refresh}>刷新数据</button>
    </PageTitle>
    <section className="panel-block section-stack">
      <form className="page-actions" onSubmit={search}>
        <label className="field">管理员<input value={admin} onChange={e => setAdmin(e.target.value)} placeholder="按管理员用户名筛选" /></label>
        <label className="field">关键词<input value={keyword} onChange={e => setKeyword(e.target.value)} placeholder="动作 / 目标 / IP / 摘要" /></label>
        <div><button className="button primary">查询</button></div>
      </form>
      <LoadState {...logs} />
      {logs.data && <>
        <DataTable rows={rows} columns={[
          { key: 'created_at', label: '时间', render: row => date(row.created_at) },
          { key: 'admin_username', label: '管理员', render: row => `${string(row.admin_username)} (#${string(row.admin_id)})` },
          { key: 'action', label: '操作动作' },
          { key: 'target', label: '对象', render: row => row.target_id ? `${string(row.target_type)} #${string(row.target_id)}` : string(row.target_type, '—') },
          { key: 'ip', label: '来源 IP', render: row => string(row.ip, '—') },
          { key: 'detail', label: '摘要（已脱敏）', render: row => <code style={{ wordBreak: 'break-all' }}>{string(row.detail, '—')}</code> },
        ]} />
        <div className="page-actions">
          <span className="muted">{`共 ${total} 条 · 第 ${page} / ${totalPages} 页`}</span>
          <button type="button" className="button compact" disabled={page <= 1} onClick={() => setPage(p => Math.max(1, p - 1))}>上一页</button>
          <button type="button" className="button compact" disabled={page >= totalPages} onClick={() => setPage(p => Math.min(totalPages, p + 1))}>下一页</button>
        </div>
      </>}
    </section>
  </>
}
