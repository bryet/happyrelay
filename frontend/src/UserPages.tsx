import { useState, type FormEvent, type MouseEvent } from 'react'
import { ArrowUpRight, Eye, EyeOff } from 'lucide-react'
import { errorText, rememberPassword, request } from './api'
import { bytes, CopyText, jsonObject, LoadState, Metrics, numeric, object, PageTitle, string, useOperations, useResource, type Context, type Row } from './PageParts'

import { Announcement } from './Announcement'

type Captcha = { captcha_key: string; image_base64: string; thumb_base64: string }
export function Register({ onLogin, site }: {
  onLogin: (token: string) => void; site: ReturnType<typeof useResource<string>>
}) {
  let policy: Row = {}
  let policyError = false
  try { policy = jsonObject(site.data) } catch { policyError = true }
  const [captcha, setCaptcha] = useState<Captcha | null>(null)
  const [points, setPoints] = useState<{ x: number; y: number; left: number; top: number }[]>([])
  const [error, setError] = useState('')
  const [working, setWorking] = useState(false)
  const [showPassword, setShowPassword] = useState(false)
  const [showConfirmation, setShowConfirmation] = useState(false)
  const needsCaptcha = policy.register_captcha_policy === 1
  const image = (value: string) => value.startsWith('data:image/') ? value : `data:image/png;base64,${value}`

  async function loadCaptcha() {
    setWorking(true)
    setError('')
    setPoints([])
    try { setCaptcha(await request<never, Captcha>('/auth/captcha/get')) }
    catch (error) { setError(errorText(error)) }
    finally { setWorking(false) }
  }

  function selectPoint(event: MouseEvent<HTMLImageElement>) {
    const image = event.currentTarget
    const rect = image.getBoundingClientRect()
    const left = (event.clientX - rect.left) / rect.width
    const top = (event.clientY - rect.top) / rect.height
    setPoints(previous => [...previous, { x: Math.round(left * image.naturalWidth), y: Math.round(top * image.naturalHeight), left, top }])
  }

  async function register(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const password = string(fields.get('password'))
    setError('')
    if (password !== fields.get('confirmation')) { setError('两次输入的密码不同'); return }
    if (needsCaptcha && (!captcha || !points.length)) { setError('请先完成点选验证'); return }
    setWorking(true)
    try {
      if (needsCaptcha && captcha) {
        await request('/auth/captcha/check', {
          method: 'POST', body: { key: captcha.captcha_key, dots: points.flatMap(point => [point.x, point.y]).join(',') },
        })
      }
      const username = string(fields.get('username')).trim()
      const reply = await request<string>('/auth/register', { method: 'POST', body: {
        username, password,
        captcha_key: captcha?.captcha_key ?? '',
      } })
      if (!reply.data) throw new Error('注册完成，请返回登录')
      rememberPassword(username, password)
      setShowPassword(false)
      setShowConfirmation(false)
      onLogin(reply.data)
      window.location.hash = '/'
    } catch (error) {
      setError(errorText(error))
      setCaptcha(null)
      setPoints([])
    } finally { setWorking(false) }
  }

  return <div className="login-card register-card">
    <h2>注册账号</h2>
    <LoadState {...site} error={site.error ?? (policyError ? '无法读取注册配置' : undefined)} />
    {!site.loading && !site.error && !policyError && policy.allow_register !== true && <p className="notice">当前站点已关闭注册。</p>}
    {!site.loading && !site.error && !policyError && policy.allow_register === true && <form className="login-form" method="post" action="#/" autoComplete="on" onSubmit={register}>
      {error && <p className="notice" role="alert">{error}</p>}
      <label className="field">用户名<input name="username" type="text" autoComplete="username" maxLength={255} required /></label>
      <label className="field">密码<span className="password-field">
        <input name="password" type={showPassword ? 'text' : 'password'} autoComplete="new-password" maxLength={72} required />
        <button type="button" className="icon-button" aria-label={showPassword ? '隐藏密码' : '显示密码'} data-tooltip={showPassword ? '隐藏密码' : '显示密码'} onClick={() => setShowPassword(!showPassword)}>
          {showPassword ? <EyeOff size={18} /> : <Eye size={18} />}
        </button>
      </span></label>
      <label className="field">确认密码<span className="password-field">
        <input name="confirmation" type={showConfirmation ? 'text' : 'password'} autoComplete="new-password" maxLength={72} required />
        <button type="button" className="icon-button" aria-label={showConfirmation ? '隐藏确认密码' : '显示确认密码'} data-tooltip={showConfirmation ? '隐藏确认密码' : '显示确认密码'} onClick={() => setShowConfirmation(!showConfirmation)}>
          {showConfirmation ? <EyeOff size={18} /> : <Eye size={18} />}
        </button>
      </span></label>
      {needsCaptcha && <div className="captcha-field">
        <div className="page-actions"><button className="button" type="button" disabled={working} onClick={loadCaptcha}>{captcha ? '换一张图' : '获取验证码'}</button>
          {captcha && <button className="button" type="button" onClick={() => setPoints([])}>重新点选</button>}</div>
        {captcha && <><p>请按提示顺序点选</p><img className="captcha-prompt" src={image(captcha.thumb_base64)} alt="点选顺序" />
          <div className="captcha-image"><img src={image(captcha.image_base64)} alt="点选验证码" onClick={selectPoint} />
            {points.map((point, index) => <span key={index} style={{ left: `${point.left * 100}%`, top: `${point.top * 100}%` }}>{index + 1}</span>)}
          </div></>}
      </div>}
      <button className="button primary" disabled={working}>{working ? '处理中…' : '注册'}</button>
    </form>}
    <a className="text-link legacy-login" href="#/login">返回登录</a>
  </div>
}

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
          <dt>注册</dt><dd>{siteInfo.allow_register ? '已开放' : '已关闭'}</dd>
          <dt>开放单端隧道</dt><dd>{siteInfo.allow_single_tunnel ? '是' : '否'}</dd>
          </dl>}
      </details>
      <details className="panel-block site-details"><summary>后端信息</summary>
        <LoadState {...system} />
        {system.data && <dl className="details"><dt>服务</dt><dd>{string(system.data.name, 'happyrelay')}</dd>
          <dt>Master 版本</dt><dd>{string(system.data.version, '—')}</dd>
          {user.admin === true && <>
            <dt>文档</dt><dd><a className="text-link" href="https://happyrelay.pages.dev" target="_blank" rel="noopener noreferrer">happyrelay 文档</a></dd></>}
        </dl>}
      </details>
    </div>
  </>
}

export function Profile({ context }: { context: Context }) {
  const operations = useOperations(context)
  return <>
    <PageTitle title="个人资料" description="修改账户密码。" />
    {operations.components}
    <section className="panel-block section-stack">
      <button className="button primary" onClick={() => operations.open({ title: '修改密码', fields: [
        { key: 'old_password', label: '当前密码', type: 'secret', showSecret: true, autoComplete: 'current-password', required: true },
        { key: 'new_password', label: '新密码（两项留空则自动生成）', type: 'secret', showSecret: true, autoComplete: 'new-password' },
        { key: 'confirmation', label: '确认新密码', type: 'secret', showSecret: true, autoComplete: 'new-password' },
      ], run: async ({ confirmation, ...fields }) => {
        if (fields.new_password !== confirmation) throw new Error('两次输入的密码不同')
        const result = object(await operations.mutate('/user/reset_password', 'POST', fields))
        operations.setResult(result.password ? <CopyText label="新密码" value={string(result.password)} /> : null)
      } })}>修改密码</button>
    </section>
  </>
}
