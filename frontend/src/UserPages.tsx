import { ArrowUpRight } from 'lucide-react'
import { bytes, jsonObject, LoadState, Metrics, numeric, PageTitle, string, useOperations, useResource, type Context, type Row } from './PageParts'
import { request } from './api'

import { Announcement } from './Announcement'

export function Dashboard({ context, user }: { context: Context; user: Row }) {
  const site = useResource<string>('/guest/kv/site_info', { ...context, token: '' })
  const system = useResource<Row>('/system/info', { ...context, token: '' })
  const announcement = useResource<string>('/user/kv/site_notice', context)
  const stats = useResource<Row>('/user/statistic', context)
  const data = stats.data
  let siteInfo: Row = {}
  try { siteInfo = jsonObject(site.data) } catch { /* Leave unavailable metadata blank. */ }
  const title = string(siteInfo.title) || 'happyrelay'
  return <>
    <PageTitle title="概览" description={`${title} · 欢迎，${string(user.username)}`}>
      <a className="button primary" href="#/forward_rules">管理转发规则<ArrowUpRight size={16} /></a>
    </PageTitle>
    {data && <Metrics items={[
      ['转发规则', `${numeric(data.rule_count)} / ${numeric(data.max_rules) || '不限'}`],
      ['今日转发量', data.traffic_today == null ? '—' : bytes(data.traffic_today)],
      ['昨日转发量', data.traffic_yesterday == null ? '—' : bytes(data.traffic_yesterday)],
      ['累计转发量', bytes(data.forwarded_bytes)],
    ]} />}
    <LoadState {...stats} />
    <div className="content-grid">
      <section className="panel-block section-stack"><h2>站点公告</h2>
        <LoadState {...announcement} />
        {announcement.data ? <Announcement text={announcement.data} /> : !announcement.loading && !announcement.error && <p className="muted">暂无公告</p>}
      </section>
      <details className="panel-block site-details"><summary>站点信息</summary>
        <LoadState {...site} />
        {site.data && <dl className="details"><dt>站点名称</dt><dd>{title}</dd>
          </dl>}
      </details>
      <details className="panel-block site-details"><summary>后端信息</summary>
        <LoadState {...system} />
        {system.data && <dl className="details"><dt>服务</dt><dd>{string(system.data.name, 'happyrelay')}</dd>
          <dt>Master 版本</dt><dd>{string(system.data.version, '—')}</dd>
          <dt>文档</dt><dd><a className="text-link" href="https://happyrelay.pages.dev" target="_blank" rel="noopener noreferrer">happyrelay 文档</a></dd>
        </dl>}
      </details>
    </div>
  </>
}

export type ProfileChange = { message: string; generatedPassword?: string }

export function Profile({ context, username, onCredentialsChanged }: {
  context: Context; username: string; onCredentialsChanged: (change: ProfileChange) => void
}) {
  const operations = useOperations(context)
  const description = '保存成功后，所有设备都需要重新登录。'
  async function updateCredentials(path: string, body: Row) {
    const reply = await request<{ password?: string }>(path, { method: 'POST', token: context.token, body })
    onCredentialsChanged({ message: reply.msg || '请重新登录。', generatedPassword: reply.data?.password })
  }
  function changeUsername() {
    operations.open({
      title: '修改用户名',
      description,
      initial: { new_username: username },
      fields: [
        { key: 'new_username', label: '新用户名', autoComplete: 'username', required: true },
        { key: 'current_password', label: '当前密码', type: 'secret', showSecret: true, autoComplete: 'current-password', required: true },
      ],
      run: fields => updateCredentials('/user/change_username', fields),
    })
  }
  function changePassword() {
    operations.open({ title: '修改密码', description, fields: [
      { key: 'old_password', label: '当前密码', type: 'secret', showSecret: true, autoComplete: 'current-password', required: true },
      { key: 'new_password', label: '新密码（两项留空则自动生成）', type: 'secret', showSecret: true, autoComplete: 'new-password' },
      { key: 'confirmation', label: '确认新密码', type: 'secret', showSecret: true, autoComplete: 'new-password' },
    ], run: async ({ confirmation, ...fields }) => {
      if (fields.new_password !== confirmation) throw new Error('两次输入的密码不同')
      await updateCredentials('/user/reset_password', fields)
    } })
  }
  return <>
    <PageTitle title="个人资料" description="修改登录用户名和密码。" />
    {operations.components}
    <section className="panel-block section-stack">
      <dl className="details"><dt>当前用户名</dt><dd data-no-i18n="true">{username}</dd></dl>
      <div className="page-actions">
        <button className="button primary" onClick={changeUsername}>修改用户名</button>
        <button className="button" onClick={changePassword}>修改密码</button>
      </div>
    </section>
  </>
}
