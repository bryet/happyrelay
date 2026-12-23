import { useRef, useState } from 'react'
import { ArchiveRestore, DatabaseBackup, Download, FileJson, Upload } from 'lucide-react'
import { downloadPanelBackup, errorText, request, SessionExpired } from './api'
import { useI18n } from './i18n'
import { bytes, PageTitle, type Context } from './PageParts'
import { Dialog } from './RuleEditor'

type Preview = { file: File; createdAt: Date; nodes: number; rules: number; folders: number }

async function previewFile(file: File): Promise<Preview> {
  if (file.size > 64 * 1024 * 1024) throw new Error('备份文件不能超过 64 MiB')
  const invalid = new Error('请选择当前版本支持的 happyrelay JSON 备份文件')
  const text = await file.text()
  let data
  try { data = JSON.parse(text) } catch { throw invalid }
  const createdAt = new Date(data?.created_at)
  const lists = ['device_groups', 'forward_rules', 'device_group_folders', 'forward_rule_folders',
    'device_group_folder_rels', 'forward_rule_folder_rels', 'statistics', 'traffic_streams']
  if (data?.format !== 'happyrelay' || data.version !== 1 || typeof data.created_at !== 'string' ||
    !Number.isFinite(createdAt.getTime()) || !lists.every(key => Array.isArray(data[key]))) throw invalid
  return {
    file, createdAt, nodes: data.device_groups.length, rules: data.forward_rules.length,
    folders: data.device_group_folders.length + data.forward_rule_folders.length,
  }
}

export function BackupPage({ context }: { context: Context }) {
  const { t, locale } = useI18n()
  const input = useRef<HTMLInputElement>(null)
  const [pending, setPending] = useState<'download' | 'preview' | 'restore' | null>(null)
  const [preview, setPreview] = useState<Preview | null>(null)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')

  async function run(action: NonNullable<typeof pending>, file?: File) {
    setError('')
    setNotice('')
    setPending(action)
    try {
      if (action === 'download') {
        await downloadPanelBackup(context.token)
        setNotice('已开始下载备份文件。')
      } else if (action === 'preview' && file) {
        setPreview(await previewFile(file))
      } else if (action === 'restore' && preview) {
        // 直接上传原文件，防止 JSON 重新序列化使 64 位流量数据丢失精度。
        await request('/panel/backup/restore', { method: 'POST', token: context.token, body: preview.file })
        setPreview(null)
        setNotice('备份已恢复，节点和转发规则已更新。')
      }
    } catch (err) {
      if (err instanceof SessionExpired) context.onExpired(err.message)
      else setError(errorText(err))
    } finally {
      setPending(null)
    }
  }

  function cancel() {
    setPreview(null)
    setError('')
  }

  return <>
    <PageTitle title="备份恢复" description="备份和恢复节点、转发规则、文件夹及流量统计。" />
    {notice && <p className="notice positive" role="status">{t(notice)}</p>}
    {error && !preview && <p className="notice" role="alert">{t(error)}</p>}
    <div className="backup-grid">
      <section className="panel-block backup-card">
        <h2><DatabaseBackup size={20} />{t('备份数据')}</h2>
        <p>{t('将当前数据下载为带有备份时间的 JSON 文件。')}</p>
        <p className="muted">{t('文件含节点令牌和连接配置，请妥善保管。')}</p>
        <button className="button primary" type="button" disabled={!!pending} onClick={() => run('download')}>
          <Download size={17} />{t(pending === 'download' ? '正在备份…' : '下载备份')}
        </button>
      </section>
      <section className="panel-block backup-card">
        <h2><ArchiveRestore size={20} />{t('恢复数据')}</h2>
        <p>{t('选择已下载的 JSON 备份文件，核对内容后确认恢复。')}</p>
        <p className="muted">{t('保留当前面板账号、登录状态、审计日志和服务器配置。')}</p>
        <input ref={input} type="file" accept=".json,application/json" hidden onChange={event => {
          const file = event.currentTarget.files?.[0]
          event.currentTarget.value = ''
          if (file) void run('preview', file)
        }} />
        <button className="button" type="button" disabled={!!pending} onClick={() => input.current?.click()}>
          <Upload size={17} />{t(pending === 'preview' ? '正在读取…' : '导入备份')}
        </button>
      </section>
    </div>
    {preview && <Dialog title={t('确认恢复备份')} busy={pending === 'restore'} onClose={cancel}>
      <div className="dialog-body">
        <div className="backup-file"><FileJson size={18} /><strong data-no-i18n="true">{preview.file.name}</strong> <span className="muted">{bytes(preview.file.size)}</span></div>
        <dl className="details">
          <dt>{t('备份时间')}</dt><dd>{preview.createdAt.toLocaleString(locale)}</dd>
          <dt>{t('节点')}</dt><dd>{preview.nodes}</dd>
          <dt>{t('转发规则')}</dt><dd>{preview.rules}</dd>
          <dt>{t('文件夹')}</dt><dd>{preview.folders}</dd>
        </dl>
        <p>{t('恢复将覆盖当前节点及令牌、转发规则、文件夹和流量统计。备份后新增的数据会被删除。建议先下载当前备份。')}</p>
        {error && <p role="alert" className="notice">{t(error)}</p>}
      </div>
      <footer className="dialog-footer">
        <button className="button" type="button" onClick={cancel} disabled={!!pending}>{t('取消')}</button>
        <button className="button danger" type="button" onClick={() => run('restore')} disabled={!!pending}>
          {t(pending === 'restore' ? '正在恢复…' : '确认恢复')}
        </button>
      </footer>
    </Dialog>}
  </>
}
