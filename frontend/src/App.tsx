import { useCallback, useEffect, useRef, useState, type FormEvent, type KeyboardEvent, type ReactNode } from 'react'
import { ArrowRight, ArrowUpRight, BookOpen, ChevronDown, DatabaseBackup, Eye, EyeOff, LogOut, Menu, Radio, Settings, UserRound, Waypoints } from 'lucide-react'
import { account, authenticate, errorText, logout, rememberPassword, SessionExpired, TOTPRequiredError, type Account } from './api'
import { LocaleButton, LocaleProvider, useI18n } from './i18n'
import { pageFor, userRoutes } from './routes'
import { ThemeButton, useSiteBackground, useSiteStyle, type UiStyle } from './theme'
import { CopyText, jsonObject, useResource, type Row } from './PageParts'
import { Dialog } from './RuleEditor'
import type { ProfileChange } from './UserPages'

const sessionKey = 'happyrelay.console.session'
type LoginMessage = string | ProfileChange

function storedSession() {
  return localStorage.getItem(sessionKey) ?? ''
}

function Brand() {
  return <span className="brand"><span className="brand-mark"><Waypoints size={22} /></span>happyrelay</span>
}

function HeaderMenu({ id, label, path, disabled, iconOnly, button, children }: {
  id: string; label: string; path: string; disabled: boolean; iconOnly?: boolean; button: ReactNode; children: ReactNode
}) {
  const { t } = useI18n()
  const [open, setOpen] = useState(false)
  const container = useRef<HTMLDivElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const menu = useRef<HTMLDivElement>(null)

  useEffect(() => { setOpen(false) }, [path])

  useEffect(() => {
    if (!open) return
    menu.current?.querySelector<HTMLElement>('[role="menuitem"]')?.focus()
    const closeOutside = (event: Event) => {
      if (event.target instanceof Node && !container.current?.contains(event.target)) setOpen(false)
    }
    const escape = (event: globalThis.KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault()
        setOpen(false)
        trigger.current?.focus()
      }
    }
    document.addEventListener('pointerdown', closeOutside)
    document.addEventListener('focusin', closeOutside)
    document.addEventListener('keydown', escape)
    return () => {
      document.removeEventListener('pointerdown', closeOutside)
      document.removeEventListener('focusin', closeOutside)
      document.removeEventListener('keydown', escape)
    }
  }, [open])

  function moveFocus(event: KeyboardEvent<HTMLDivElement>) {
    if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return
    const items = Array.from(menu.current?.querySelectorAll<HTMLElement>('[role="menuitem"]:not(:disabled)') ?? [])
    if (!items.length) return
    event.preventDefault()
    const index = items.indexOf(document.activeElement as HTMLElement)
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? items.length - 1
      : (index + (event.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length
    items[next].focus()
  }

  return <div className="account-menu" ref={container}>
    <button className={iconOnly ? 'icon-button' : 'account account-trigger'} type="button" ref={trigger} disabled={disabled}
      aria-label={t(label)} data-tooltip={iconOnly && !open ? t(label) : undefined} aria-haspopup="menu" aria-expanded={open} aria-controls={id}
      onClick={() => setOpen(value => !value)} onKeyDown={event => {
        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') { event.preventDefault(); setOpen(true) }
      }}>
      {button}
    </button>
    {open && <div className="account-dropdown" id={id} role="menu" aria-label={t(label)}
      ref={menu} onKeyDown={moveFocus} onClick={() => { setOpen(false); trigger.current?.focus() }}>
      {children}
    </div>}
  </div>
}

function Login({ message, onLogin, siteStyle }: {
  message: LoginMessage; onLogin: (token: string) => void; siteStyle: UiStyle
}) {
  const { t } = useI18n()
  const [visible, setVisible] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const [needsTOTP, setNeedsTOTP] = useState(false)
  const notice = error || message

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')
    const form = new FormData(event.currentTarget)
    const username = String(form.get('username') ?? '').trim()
    const password = String(form.get('password') ?? '')
    const totpCode = String(form.get('totp_code') ?? '').trim()
    setPending(true)
    try {
      const token = await authenticate(username, password, totpCode)
      rememberPassword(username, password)
      setVisible(false)
      setNeedsTOTP(false)
      onLogin(token)
    } catch (error) {
      if (error instanceof TOTPRequiredError) {
        setNeedsTOTP(true)
      }
      setError(errorText(error))
    } finally {
      setPending(false)
    }
  }

  return (
    <div className="login-page">
      <header className="login-top"><Brand /><div className="session-actions"><LocaleButton /><ThemeButton siteStyle={siteStyle} /></div></header>
      <main className="login-main">
        <section className="login-illustration">
          <div className="illustration-copy">
            <div className="illustration-mark"><Waypoints size={30} strokeWidth={1.7} /></div>
            <h1>{t('转发控制台')}</h1>
            <p>{t('管理跨节点的 TCP 与 UDP 转发。')}</p>
          </div>
          <div className="diagram" aria-hidden="true">
            <div className="diagram-track" />
            <div className="diagram-track diagram-track-alt" />
            <div className="diagram-node diagram-node-start"><Radio size={23} /></div>
            <div className="diagram-node diagram-node-mid"><Waypoints size={30} /></div>
            <div className="diagram-node diagram-node-end"><ArrowRight size={23} /></div>
            <div className="diagram-node diagram-node-alt"><ArrowUpRight size={21} /></div>
          </div>
        </section>
        <section className="login-panel" aria-label={t('登录控制台')}>
          <div className="login-card">
            <h2 id="login-title">{t('登录控制台')}</h2>
            <p className="muted login-description">{t('使用现有 happyrelay 账号登录。')}</p>
            <form className="login-form" method="post" action="#/" autoComplete="on" onSubmit={submit}>
              {typeof notice === 'object'
                ? <p className="notice positive" role="status">{t(notice.message)}</p>
                : notice && <p className="notice" role="alert">{notice}</p>}
              <label className="field">{t('用户名')}
                <input name="username" type="text" autoComplete="username" required maxLength={255} placeholder={t('输入用户名')} />
              </label>
              <label className="field">{t('密码')}
                <span className="password-field">
                  <input name="password" type={visible ? 'text' : 'password'} autoComplete="current-password" required maxLength={1024} placeholder={t('输入密码')} />
                  <button type="button" className="icon-button" aria-label={visible ? '隐藏密码' : '显示密码'} data-tooltip={visible ? '隐藏密码' : '显示密码'} onClick={() => setVisible(!visible)}>
                    {visible ? <EyeOff size={18} /> : <Eye size={18} />}
                  </button>
                </span>
              </label>
              {needsTOTP && <label className="field">{t('两步验证码 / 恢复码')}
                <input name="totp_code" type="text" autoComplete="one-time-code" required maxLength={16} placeholder={t('输入 6 位动态码或恢复码')} autoFocus />
              </label>}
              <button className="button primary login-submit" disabled={pending} type="submit">
                {pending ? t('登录中…') : t('登录')}<ArrowRight size={17} />
              </button>
            </form>
          </div>
        </section>
      </main>
    </div>
  )
}

function AppShell() {
  const { locale, t } = useI18n()
  const [token, setToken] = useState(storedSession)
  const [user, setUser] = useState<Account | null>(null)
  const [message, setMessage] = useState<LoginMessage>('')
  const [accountError, setAccountError] = useState('')
  const [accountRetry, setAccountRetry] = useState(0)
  const [leaving, setLeaving] = useState(false)
  const [logoutError, setLogoutError] = useState('')
  const readPath = () => {
    const hash = location.hash.slice(1)
    try { return hash.startsWith('/') ? decodeURI(hash).split('?')[0] : '/' }
    catch { return '/' }
  }
  const [path, setPath] = useState(readPath)
  const [menuOpen, setMenuOpen] = useState(false)

  useEffect(() => {
    const follow = () => { setPath(readPath()); setMenuOpen(false); window.scrollTo(0, 0) }
    window.addEventListener('hashchange', follow)
    return () => window.removeEventListener('hashchange', follow)
  }, [])

  const switchSession = useCallback((next: string, message: LoginMessage = '') => {
    setToken(next)
    setUser(null)
    setAccountError('')
    setLogoutError('')
    setMessage(message)
  }, [])

  const clearSession = useCallback((message: LoginMessage = '') => {
    // 保留其他标签页的新会话。旧令牌已被其他标签页清除时，仍要展示本次生成的密码。
    const saved = storedSession()
    if (saved !== token && (saved || typeof message === 'string' || !message.generatedPassword)) return
    localStorage.removeItem(sessionKey)
    switchSession('', message)
  }, [token, switchSession])

  useEffect(() => {
    const sync = (event: StorageEvent) => {
      if (event.storageArea !== localStorage || (event.key !== sessionKey && event.key !== null)) return
      const next = storedSession()
      if (next !== token) switchSession(next)
    }
    window.addEventListener('storage', sync)
    return () => window.removeEventListener('storage', sync)
  }, [token, switchSession])

  const site = useResource<string>('/guest/kv/site_info', { token: '', onExpired: clearSession })
  let siteInfo: Row = {}
  try { siteInfo = jsonObject(site.data) } catch { /* Invalid site policy leaves optional features disabled. */ }
  const siteStyle = useSiteStyle(siteInfo)
  const background = useSiteBackground(siteInfo)

  useEffect(() => {
    if (!token) return
    const request = new AbortController()
    setAccountError('')
    account(token, request.signal).then(account => {
      if (!request.signal.aborted) setUser(account)
    }).catch(error => {
      if (request.signal.aborted) return
      if (error instanceof SessionExpired) clearSession(error.message)
      else setAccountError(errorText(error))
    })
    return () => request.abort()
  }, [token, clearSession, accountRetry])

  function beginSession(newToken: string) {
    localStorage.setItem(sessionKey, newToken)
    switchSession(newToken)
    if (!location.hash || location.hash === '#/login') {
      window.location.hash = '/'
    }
  }

  async function signOut() {
    setLeaving(true)
    setLogoutError('')
    try {
      await logout(token)
      clearSession()
    } catch (error) {
      if (error instanceof SessionExpired) clearSession()
      else setLogoutError(errorText(error))
    } finally {
      setLeaving(false)
    }
  }

  if (!token) {
    const change = typeof message === 'object' ? message : null
    const dismissPassword = () => { if (change) setMessage({ message: change.message }) }
    return <>
      <Login message={message} onLogin={beginSession} siteStyle={siteStyle} />
      {change?.generatedPassword && <Dialog title="保存新密码" busy={false} onClose={dismissPassword}>
        <div className="dialog-body">
          <p>新密码仅显示一次，请先保存，再用它重新登录。</p>
          <CopyText label="新密码" value={change.generatedPassword} />
        </div>
        <footer className="dialog-footer">
          <button type="button" className="button primary" onClick={dismissPassword}>已保存，去登录</button>
        </footer>
      </Dialog>}
    </>
  }
  if (!user) {
    return (
      <div className="session-page">
        <Brand />
        {accountError ? (
          <>
            <p className="notice" role="alert">{accountError}</p>
            <div className="button-row">
              <button className="button primary" onClick={() => setAccountRetry(value => value + 1)}>{t('重试')}</button>
              <button className="button" onClick={signOut} disabled={leaving}>{t('退出登录')}</button>
            </div>
            {logoutError && <p className="notice" role="alert">{logoutError}</p>}
          </>
        ) : <p role="status">{t('正在加载账号…')}</p>}
      </div>
    )
  }

  const context = { token, onExpired: clearSession, refreshSiteInfo: site.refresh }
  const currentPath = path === '/login' ? '/' : path
  const page = pageFor(currentPath, context, user, clearSession)
  const nav = (routes: typeof userRoutes) => routes.map(({ route, label, Icon }) => {
    const selected = currentPath === route || route !== '/' && currentPath.startsWith(route + '/')
    return <a className={`nav-item ${selected ? 'selected' : ''}`} href={`#${route}`} key={route} aria-current={selected ? 'page' : undefined}>
      <Icon size={17} />{t(label)}
    </a>
  })
  return (
    <div className={background.enabled ? 'workspace site-background' : 'workspace'} style={background.style}>
      <aside className="side multi-side">
        <div className="side-top"><a href="#/" aria-label="happyrelay 概览"><Brand /></a>
          <button className="icon-button mobile-menu" type="button" aria-label={t('打开导航')} aria-expanded={menuOpen} aria-controls="console-nav"
            onClick={() => setMenuOpen(!menuOpen)}><Menu size={21} /></button></div>
        <nav aria-label={t('控制台')} id="console-nav" className={menuOpen ? 'open' : ''}>
          <div className="nav-section">
            {nav(userRoutes)}
            <a className="nav-item" href={locale === 'en-US' ? '/docs/en/' : '/docs/'} target="_blank" rel="noopener noreferrer"><BookOpen size={17} />{t('使用手册')}</a>
          </div>
        </nav>
      </aside>
      <div className="workspace-main">
        <header className="workspace-top">
          <div className="breadcrumb"><span>{t('控制台')}</span><span aria-hidden="true">/</span><strong>{t(page.label)}</strong></div>
          <div className="session-actions">
            <LocaleButton />
            <ThemeButton siteStyle={siteStyle} />
            {background.control}
            <span className="top-divider" aria-hidden="true" />
            <HeaderMenu id="settings-actions" label="设置" path={currentPath} disabled={leaving} iconOnly button={<Settings size={19} />}>
              <a className="account-menu-item" href="#/backup" role="menuitem" aria-current={currentPath === '/backup' ? 'page' : undefined}>
                <DatabaseBackup size={17} />{t('备份恢复')}
              </a>
            </HeaderMenu>
            <HeaderMenu id="account-actions" label="账户菜单" path={currentPath} disabled={leaving} button={<>
              <span className="avatar" aria-hidden="true">{Array.from(user.username)[0]?.toUpperCase()}</span>
              <span className="account-details" data-no-i18n="true"><strong>{user.username}</strong></span>
              <ChevronDown size={15} aria-hidden="true" />
            </>}>
              <a className="account-menu-item" href="#/userinfo" role="menuitem" aria-current={currentPath === '/userinfo' ? 'page' : undefined}>
                <UserRound size={17} />{t('个人资料')}
              </a>
              <button className="account-menu-item" type="button" role="menuitem" disabled={leaving} onClick={signOut}>
                <LogOut size={17} />{t('退出登录')}
              </button>
            </HeaderMenu>
          </div>
        </header>
        <main className="workspace-content">
          {logoutError && <p className="notice" role="alert">{logoutError}</p>}
          <div className="page-body" key={currentPath}>{page.content}</div>
        </main>
      </div>
    </div>
  )
}

export function App() {
  return <LocaleProvider><AppShell /></LocaleProvider>
}
