import { useEffect, useRef, useState } from 'react'
import { Button, ColorPicker, Dropdown, Input, Tabs, Tag, Tooltip } from 'antd'
import { CopyOutlined, DownOutlined } from '@ant-design/icons'
import { useTranslation } from 'react-i18next'
import { api, useApi } from '../api'
import type { HubHost, Job, Me } from '../types'
import { AskField, askLabel } from '../components/AskField'
import { Banner, Card, CodeEditor, ErrorNote, Loading, Modal, formatDateTime } from '../components/ui'
import { DataTable } from '../components/DataTable'
import { EditTextModal } from '../components/EditTextModal'
import { confirmAction } from '../components/confirm'
import { JobLogModal } from './Jobs'
import ScriptScheme from '../components/ScriptScheme'
import { AIScriptMenu } from '../components/AIScriptMenu'
import { TextVersions } from '../components/TextVersions'
import { HelpButton, SiteHelpTab, TitleHelp } from '../components/Docs'
import { msg, tx, type Msg } from '../msg'
import { autoScriptName } from '../scriptName'
import { takePendingScript } from '../scriptDraft'

/**
 * Сценарии хаба: короткий построчный язык, которым описывают, что
 * развернуть на хостах. Хранятся и версионируются как профили; «Проверить»
 * разбирает текст и сверяет имена, «Выполнить» запускает заданием хаба.
 */

export interface ScriptRow {
  id: number
  name: string
  origin?: string
  color?: string
  content?: string
  note?: string
  author?: string
  created_at: string
  updated_at: string
}

export interface ScriptStep {
  line: number
  kind: string
  host?: string
  hosts?: string[]
  name?: string
  action?: string
  args?: Record<string, string>
  list?: string[]
  block?: string
  targets?: string[]
  text: string
}

/** Что сценарий спросит перед запуском: пароль хоста, параметр,
 * переменная или токен git — по ключу вида «host:web1». Вид поля задаёт
 * сценарий: secret — поле пароля, host — автоподстановка хостов, ничего
 * из двух — обычное поле. */
export interface ScriptAsk {
  key: string
  prompt: string
  secret: boolean
  host?: boolean
}

export interface CheckResult {
  steps: ScriptStep[]
  issues: { line: number; error: string }[]
  /** Не мешают сохранить и выполнить: как сделать лучше (стек конвейера —
   * его выкладкой). */
  warnings?: { line: number; error: string }[]
  asks: ScriptAsk[]
  hosts: string[]
  groups: string[]
}

interface HelpCommand {
  kind: string
  syntax: string
  summary: string
  args: { name: string; required: boolean; desc: string }[]
  example: string
  block?: boolean
  on_host?: boolean
}

interface HelpExample {
  title: string
  summary: string
  content: string
}

interface HelpData {
  commands: HelpCommand[]
  intro: string
  rules: string[]
  examples: HelpExample[]
}

/** Выполнение появляется следующей фазой; до неё кнопка скрыта. */
const RUN_ENABLED = true

const SCRIPT_COLORS = ['#4f86c6', '#5aa66f', '#c9a227', '#d0743c', '#b95c8a', '#7c6bc4', '#3fa5a5', '#8a8a8a']

const TEMPLATE_BODY = `
group web-farm

host web1 192.0.2.10 user root password ask group web-farm
install web1
wait web1 online 5m

on web1 packages install nginx htop
on web1 firewall allow 443/tcp
on web1 docker install
on web1 docker stack /srv/app/docker-compose.yml up
services:
  web:
    image: nginx:alpine
    ports:
      - "8080:80"
end
`

// Заголовок примера — на языке интерфейса, тело сценария одно.
const template = (comment: string) => `# ${comment}${TEMPLATE_BODY}`

export default function Scripts({ me }: { me: Me }) {
  const { t } = useTranslation()
  const canEdit = me.is_admin && me.allow_mutations
  const list = useApi<{ scripts: ScriptRow[] }>('/hub/scripts', 60_000)
  const [selected, setSelected] = useState<number | null>(null)
  const [name, setName] = useState('')
  const [draft, setDraft] = useState('')
  const [note, setNote] = useState('')
  const [color, setColor] = useState('')
  // «ai» — черновик из ответа модели (ассистент, разбор находки).
  const [origin, setOrigin] = useState('')
  const [tab, setTab] = useState<'text' | 'scheme' | 'help'>('text')
  const [busy, setBusy] = useState<string | null>(null)
  const [notice, setNotice] = useState<{ kind: 'info' | 'error'; text: Msg } | null>(null)
  const [check, setCheck] = useState<CheckResult | null>(null)
  const [showVersions, setShowVersions] = useState(false)
  const [openJob, setOpenJob] = useState<Job | null>(null)
  const [askModal, setAskModal] = useState<{ result: CheckResult; dryRun: boolean } | null>(null)
  const [genSecrets, setGenSecrets] = useState<{ name: string; value: string }[] | null>(null)
  const importRef = useRef<HTMLInputElement | null>(null)

  const current = useApi<ScriptRow>(selected ? `/hub/scripts/${selected}` : null)
  useEffect(() => {
    if (current.data) {
      setName(current.data.name)
      setDraft(current.data.content ?? '')
      setColor(current.data.color ?? '')
      setNote('')
      setCheck(null)
    }
  }, [current.data])

  const scripts = list.data?.scripts ?? []

  function startNew() {
    setSelected(null)
    setOrigin('')
    setName('')
    setDraft(template(t('scripts.templateComment')))
    setNote('')
    setCheck(null)
    setColor(SCRIPT_COLORS.find((c) => !scripts.some((s) => s.color === c)) ?? SCRIPT_COLORS[0])
    setTab('text')
    setEditing(true)
  }

  const [editing, setEditing] = useState(false)
  // Текст из «Открыть как сценарий» (ответ модели) — новым сценарием.
  useEffect(() => {
    const pending = takePendingScript()
    const text = pending?.content
    if (!text || !canEdit) return
    const from = pending.origin
    startNew()
    setDraft(text)
    // Имя — само, латиницей; заметка — откуда сценарий; проверка — сразу.
    setOrigin('ai')
    setName(autoScriptName(from.kind, text, new Set(scripts.map((s) => s.name))))
    const label = (from.label ?? '').replace(/\s+/g, ' ').slice(0, 200)
    setNote(from.kind === 'finding' ? t('scripts.noteFromFinding', { label }) : t('scripts.noteFromAssistant', { label }))
    void runCheck(text)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  // Готовые сценарии — и прямо в окне редактора («Готовые сценарии ▾»):
  // вкладка «Справка» страницы под окном не видна.
  const helpData = useApi<HelpData>('/hub/scripts/help')
  async function pickExample(i: number) {
    const ex = helpData.data?.examples[i]
    if (!ex) return
    const pristine = draft.trim() === '' || draft === template(t('scripts.templateComment')) || (selected !== null && draft === (current.data?.content ?? ''))
    if (!pristine && !(await confirmAction(t('scripts.help.confirmInsert'), { okText: t('scripts.help.insert'), danger: false }))) return
    setDraft(ex.content)
    setCheck(null)
  }
  // Сохранённые наборы формы «Новый кластер»: хаб генерирует из набора
  // текст сценария (одна команда k8s create + блок values Cilium), он
  // вставляется в редактор — дальше проверка, сохранение, запуск как
  // обычно. Связь разовая: правка набора сохранённый сценарий не меняет.
  const presets = useApi<{ presets: { id: number; name: string }[] }>('/hub/cluster-presets', 60_000)
  async function pickPreset(id: number) {
    const pristine = draft.trim() === '' || draft === template(t('scripts.templateComment')) || (selected !== null && draft === (current.data?.content ?? ''))
    if (!pristine && !(await confirmAction(t('scripts.help.confirmInsert'), { okText: t('scripts.help.insert'), danger: false }))) return
    try {
      const res = await api<{ name: string; content: string }>(`/hub/cluster-presets/${id}/script`)
      setDraft(res.content)
      setCheck(null)
      if (!name.trim()) setName(`k8s-${res.name}`)
    } catch (err) {
      setNotice({ kind: 'error', text: err instanceof Error ? err.message : String(err) })
    }
  }

  async function save(): Promise<number | null> {
    setBusy('save')
    setNotice(null)
    try {
      let id = selected
      if (id) {
        await api(`/hub/scripts/${id}`, { method: 'PUT', body: { name, content: draft, note, color } })
      } else {
        const res = await api<{ id: number }>('/hub/scripts', { method: 'POST', body: { name, content: draft, note, color, origin } })
        id = res.id
        setSelected(id)
      }
      await list.reload()
      await current.reload()
      setNotice({ kind: 'info', text: tx('scripts.saved') })
      return id
    } catch (err) {
      setNotice({ kind: 'error', text: err instanceof Error ? err.message : String(err) })
      return null
    } finally {
      setBusy(null)
    }
  }

  async function runCheck(text: string = draft): Promise<CheckResult | null> {
    setBusy('check')
    setNotice(null)
    try {
      const res = await api<CheckResult>('/hub/scripts/check', { method: 'POST', body: { content: text } })
      setCheck(res)
      return res
    } catch (err) {
      setNotice({ kind: 'error', text: err instanceof Error ? err.message : String(err) })
      return null
    } finally {
      setBusy(null)
    }
  }

  // Запуск: сохранить (выполняется сохранённое, а не черновик), проверить,
  // спросить пароли для «password ask» и отдать заданию.
  async function run(dryRun = false) {
    const id = await save()
    if (!id) return
    const res = await runCheck()
    if (!res || res.issues.length > 0) return
    setAskModal({ result: res, dryRun })
  }

  async function startRun(values: Record<string, string>, dryRun: boolean) {
    if (!selected) return
    setAskModal(null)
    setBusy(dryRun ? 'dry' : 'run')
    try {
      const res = await api<{ job_id: number; generated?: { name: string; value: string }[] }>(`/hub/scripts/${selected}/run`, { method: 'POST', body: { values, dry_run: dryRun } })
      // Раздел работает в области localhost (см. App.tsx): задания хаба — по
      // обычному пути, без своей приставки.
      const job = await api<Job>(`/jobs/${res.job_id}`)
      setOpenJob(job)
      // Hub-created secrets are revealed once, above the job log.
      if (res.generated?.length) setGenSecrets(res.generated)
    } catch (err) {
      setNotice({ kind: 'error', text: err instanceof Error ? err.message : String(err) })
    } finally {
      setBusy(null)
    }
  }

  function importFile(file: File) {
    void file.text().then((text) => {
      setDraft(text)
      if (!name) setName(file.name.replace(/\.(nkt|txt)$/i, ''))
      setCheck(null)
      setTab('text')
    })
  }

  const trimmedName = name.trim()

  return (
    <>
      <div className="page-head spread">
        <h1>
          {t('scripts.title')}
          <TitleHelp>{t('scripts.hint')}</TitleHelp>
        </h1>
        {canEdit && <Button onClick={startNew}>{t('scripts.newScript')}</Button>}
      </div>

      <ErrorNote error={list.error} />
      <Banner kind="warn">{t('scripts.safetyNote')}</Banner>
      {notice && (
        <Banner kind={notice.kind} onClose={() => setNotice(null)}>
          {msg(notice.text)}
        </Banner>
      )}

      <div className="grid grid-2" style={{ gridTemplateColumns: 'minmax(220px, 1fr) minmax(0, 3fr)', alignItems: 'start' }}>
        <Card title={t('scripts.listTitle')} subtitle={t('scripts.listSubtitle', { count: scripts.length })}>
          {list.loading && !list.data ? (
            <Loading what={t('scripts.title')} />
          ) : scripts.length === 0 ? (
            <p className="small muted">{t('scripts.empty')}</p>
          ) : (
            <div className="col" style={{ gap: '0.2rem' }}>
              {scripts.map((s) => (
                <Button
                  key={s.id}
                  type={s.id === selected ? 'default' : 'text'}
                  style={{ textAlign: 'left', height: 'auto', padding: '0.35rem 0.5rem' }}
                  onClick={() => setSelected(s.id)}
                >
                  <span className="row" style={{ gap: '0.5rem', alignItems: 'center' }}>
                    <span className="profile-swatch" style={{ background: s.color || 'transparent' }} />
                    <span>
                      <strong>{s.name}</strong>
                      {s.origin === 'ai' && (
                        <Tag color="purple" style={{ marginLeft: 6 }}>
                          {t('scripts.fromAI')}
                        </Tag>
                      )}
                      <div className="small muted">{t('scripts.updated', { when: formatDateTime(s.updated_at) })}</div>
                    </span>
                  </span>
                </Button>
              ))}
            </div>
          )}
        </Card>

        <div className="col">
          <Card
            title={
              <span>
                {current.data?.name ?? (selected ? '…' : t('scripts.newScript'))} <CommandsHelp me={me} />
              </span>
            }
            actions={
              <div className="row" style={{ gap: '0.3rem', flexWrap: 'wrap' }}>
                {selected && (
                  <Button size="small" onClick={() => setShowVersions(true)}>
                    {t('scripts.history')}
                  </Button>
                )}
                {selected && (
                  <Button size="small" href={`/api/hub/scripts/${selected}/export`} target="_blank">
                    {t('scripts.export')}
                  </Button>
                )}
                {canEdit && (
                  <>
                    <Button size="small" onClick={() => importRef.current?.click()}>
                      {t('scripts.import')}
                    </Button>
                    <input
                      ref={importRef}
                      type="file"
                      accept=".nkt,.txt,text/plain"
                      hidden
                      onChange={(e) => {
                        const f = e.target.files?.[0]
                        e.target.value = ''
                        if (f) importFile(f)
                      }}
                    />
                    <Button size="small" type="primary" disabled={busy !== null} onClick={() => setEditing(true)}>
                      {t('configs.edit')}
                    </Button>
                    <Button size="small" loading={busy === 'check'} disabled={busy !== null} onClick={() => void runCheck()}>
                      {t('scripts.check')}
                    </Button>
                    {RUN_ENABLED && (
                      <>
                        <Tooltip title={!trimmedName ? t('scripts.needName') : t('scripts.dryRunHint')}>
                          <Button size="small" loading={busy === 'dry'} disabled={!trimmedName || busy !== null} onClick={() => void run(true)}>
                            {t('scripts.dryRun')}
                          </Button>
                        </Tooltip>
                        <Tooltip title={!trimmedName ? t('scripts.needName') : t('scripts.runHint')}>
                          <Button size="small" type="primary" loading={busy === 'run'} disabled={!trimmedName || busy !== null} onClick={() => void run()}>
                            {t('scripts.run')}
                          </Button>
                        </Tooltip>
                      </>
                    )}
                  </>
                )}
                {selected && canEdit && (
                  <Button
                    size="small"
                    danger
                    onClick={async () => {
                      if (!(await confirmAction(t('scripts.confirmDelete', { name: current.data?.name })))) return
                      await api(`/hub/scripts/${selected}`, { method: 'DELETE' })
                      setSelected(null)
                      setDraft('')
                      setName('')
                      await list.reload()
                    }}
                  >
                    {t('common.delete')}
                  </Button>
                )}
              </div>
            }
          >
            <Tabs
              activeKey={tab}
              onChange={(k) => setTab(k as typeof tab)}
              items={[
                {
                  key: 'text',
                  label: t('scripts.tabText'),
                  children: <CodeEditor value={draft} onChange={() => undefined} rows={22} readOnly />,
                },
                { key: 'scheme', label: t('scripts.tabScheme'), children: <ScriptScheme content={draft} /> },
                {
                  key: 'help',
                  label: t('scripts.tabHelp'),
                  children: (
                    <ScriptHelpTab
                      canInsert={canEdit}
                      onInsert={(text) => {
                        setDraft(text)
                        setCheck(null)
                        setTab('text')
                        setEditing(true)
                      }}
                    />
                  ),
                },
              ]}
            />
          </Card>

          {/* Результат проверки относится к тексту — под справкой и схемой
              ему не место. */}
          {check && tab === 'text' && (
            <Card title={checkTitle(t, check)}>
              <CheckView check={check} />
            </Card>
          )}
        </div>
      </div>

      {showVersions && selected && (
        <Modal title={t('scripts.history')} onClose={() => setShowVersions(false)} width={960} sizeKey="versions">
          <TextVersions
            listPath={`/hub/scripts/${selected}/versions`}
            itemPath={(id) => `/hub/scripts/versions/${id}`}
            canRestore={canEdit}
            onRestore={(content) => {
              setDraft(content)
              setShowVersions(false)
            }}
          />
        </Modal>
      )}

      {askModal && <AskValuesModal result={askModal.result} dryRun={askModal.dryRun} onClose={() => setAskModal(null)} onStart={startRun} />}

      {openJob && <JobLogModal job={openJob} onClose={() => setOpenJob(null)} />}
      {genSecrets && <GenSecretsModal items={genSecrets} onClose={() => setGenSecrets(null)} />}
      {editing && (
        <EditTextModal
          title={
            <span>
              {current.data?.name ?? t('scripts.newScript')} <CommandsHelp me={me} />
            </span>
          }
          saved={selected ? current.data?.content ?? '' : ''}
          draft={draft}
          onDraft={(v) => {
            setDraft(v)
            setCheck(null)
          }}
          busy={busy === 'save'}
          saveBlocked={!trimmedName ? t('scripts.needName') : !check ? t('scripts.needCheck') : check.issues.length > 0 ? t('scripts.needFix') : undefined}
          below={
            check && (
              <div style={{ marginTop: '0.5rem' }}>
                <Banner kind={check.issues.length > 0 ? 'error' : 'success'}>{checkTitle(t, check)}</Banner>
                <div style={{ maxHeight: '30vh', overflow: 'auto' }}>
                  <CheckView check={check} />
                </div>
              </div>
            )
          }
          fields={(<div className="filters" style={{ marginBottom: '0.5rem', alignItems: 'flex-end' }}>
                <Button loading={busy === 'check'} onClick={() => void runCheck()}>
                  {t('scripts.check')}
                </Button>
                <label style={{ minWidth: '12rem' }}>
                  {t('scripts.name')}
                  <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="web-farm" />
                </label>
                <label style={{ flex: 1, minWidth: '14rem' }}>
                  {t('scripts.note')}
                  <Input value={note} onChange={(e) => setNote(e.target.value)} placeholder={t('scripts.notePlaceholder')} />
                </label>
                <AIScriptMenu
                  label={t('scripts.ai.label')}
                  draft={draft}
                  onApply={(text) => {
                    setDraft(text)
                    setCheck(null)
                  }}
                />
                <label>
                  {t('scripts.examplesLabel')}
                  <Dropdown
                    trigger={['click']}
                    menu={{
                      // Список примеров и наборов длиннее окна: своя
                      // высота с прокруткой, иначе хвост уходит за экран.
                      style: { maxHeight: 'min(60vh, 34rem)', overflowY: 'auto' },
                      items: [
                        ...(helpData.data?.examples ?? []).map((e, i) => ({
                          key: `ex${i}`,
                          label: (
                            <div style={{ maxWidth: 460, whiteSpace: 'normal' }}>
                              <strong>{e.title}</strong>
                              <div className="small muted">{e.summary}</div>
                            </div>
                          ),
                        })),
                        ...((presets.data?.presets ?? []).length > 0
                          ? [{
                              type: 'group' as const,
                              label: t('scripts.presetsGroup'),
                              children: (presets.data?.presets ?? []).map((p) => ({
                                key: `preset${p.id}`,
                                label: (
                                  <div style={{ maxWidth: 460, whiteSpace: 'normal' }}>
                                    <strong>{p.name}</strong>
                                    <div className="small muted">{t('scripts.presetHint')}</div>
                                  </div>
                                ),
                              })),
                            }]
                          : []),
                      ],
                      onClick: ({ key }) => {
                        if (key.startsWith('preset')) void pickPreset(Number(key.slice('preset'.length)))
                        else void pickExample(Number(key.slice('ex'.length)))
                      },
                    }}
                  >
                    <Button loading={helpData.loading && !helpData.data}>
                      {t('scripts.examplesBtn')} <DownOutlined />
                    </Button>
                  </Dropdown>
                </label>
                <label>
                  {t('profiles.color')}
                  <span className="row" style={{ gap: '0.3rem', alignItems: 'center' }}>
                    <ColorPicker
                      size="small"
                      value={color || null}
                      allowClear
                      presets={[{ label: t('profiles.colorPresets'), colors: SCRIPT_COLORS }]}
                      onChange={(c) => setColor(c ? c.toHexString().slice(0, 7) : '')}
                      onClear={() => setColor('')}
                    />
                    <span className="small muted mono">{color || t('profiles.colorNone')}</span>
                  </span>
                </label>
              </div>)}
          onSave={async () => (trimmedName ? (await save()) !== null : false)}
          onHistory={selected ? () => setShowVersions(true) : undefined}
          onClose={() => {
            setEditing(false)
            if (selected && current.data) {
              setDraft(current.data.content ?? '')
              setName(current.data.name)
            }
          }}
        />
      )}
    </>
  )
}


/** Значения, которые сценарий просит перед запуском: пароли хостов,
 * параметры, «set … ask», токены git. Секреты — скрытым полем; всё
 * уходит только в задание, в тексте сценария их нет. */
function AskValuesModal({
  result,
  dryRun,
  onClose,
  onStart,
}: {
  result: CheckResult
  dryRun: boolean
  onClose: () => void
  onStart: (values: Record<string, string>, dryRun: boolean) => void
}) {
  const { t } = useTranslation()
  const [values, setValues] = useState<Record<string, string>>({})
  // Имена и адреса хостов — только для полей «param … host»: сценарий либо
  // ссылается на хост, который на хабе уже есть, либо заводит новый. Если
  // такого вопроса нет, список в окне не за чем и не спрашивается.
  const hostList = result.asks.some((a) => a.host)
  const hosts = useApi<HubHost[]>(hostList ? '/hub/hosts' : null, 120_000)
  const ready = result.asks.every((a) => (values[a.key] ?? '') !== '')
  return (
    <Modal title={t(dryRun ? 'scripts.dryRunTitle' : 'scripts.runTitle')} onClose={onClose} closeLabel={t('common.cancel')}>
      <div className="col" style={{ gap: '0.6rem' }}>
        <p className="small muted" style={{ margin: 0 }}>
          {t(dryRun ? 'scripts.dryRunBody' : 'scripts.runBody', { steps: result.steps.length })}
        </p>
        {result.asks.map((a) => (
          <label key={a.key} className="col" style={{ gap: '0.2rem' }}>
            {/* Подпись поля — ровно то, что написал автор: пустая подсказка
                («param ИМЯ "" …») оставляет поле без подписи. Именем
                параметра называются там, где без имени фраза повисает:
                список «что будет спрошено» и отказ хаба. */}
            {a.prompt}
            <AskField
              prompt={a.prompt}
              secret={a.secret}
              host={a.host}
              value={values[a.key] ?? ''}
              hosts={hosts.data ?? []}
              onChange={(v) => setValues({ ...values, [a.key]: v })}
            />
          </label>
        ))}
        <div className="row" style={{ justifyContent: 'flex-end' }}>
          <Button type="primary" disabled={!ready} onClick={() => onStart(values, dryRun)}>
            {t(dryRun ? 'scripts.dryRunStart' : 'scripts.runStart')}
          </Button>
        </div>
      </div>
    </Modal>
  )
}

/** One-time reveal of hub-created secrets ("set NAME generate:KIND"):
 * the values live only in this window and in the job ticket — never in
 * the script text or the journal. Closing the window loses them. */
function GenSecretsModal({ items, onClose }: { items: { name: string; value: string }[]; onClose: () => void }) {
  const { t } = useTranslation()
  return (
    <Modal title={t('scripts.genTitle')} onClose={onClose} width={640}>
      <div className="col small" style={{ gap: '0.5rem' }}>
        <Banner kind="warn">{t('scripts.genHint')}</Banner>
        {items.map((g) => (
          <div key={g.name} className="row" style={{ gap: '0.5rem', alignItems: 'center', flexWrap: 'wrap' }}>
            <strong>{g.name}</strong>
            <code style={{ wordBreak: 'break-all' }}>{g.value}</code>
            <CopyButton text={g.value} />
          </div>
        ))}
        <div className="row" style={{ justifyContent: 'flex-end' }}>
          <Button type="primary" onClick={onClose}>{t('common.close')}</Button>
        </div>
      </div>
    </Modal>
  )
}

/** Кнопка «копировать» для текста справки: пример или синтаксис. */
function CopyButton({ text }: { text: string }) {
  const { t } = useTranslation()
  const [done, setDone] = useState(false)
  return (
    <Button
      size="small"
      type="text"
      icon={<CopyOutlined />}
      aria-label={t('common.copy')}
      onClick={() => {
        void navigator.clipboard?.writeText(text)
        setDone(true)
        setTimeout(() => setDone(false), 1500)
      }}
    >
      {done ? t('common.copied') : t('common.copy')}
    </Button>
  )
}

/**
 * Справка: правила языка, каждая команда с аргументами и примером,
 * готовые сценарии целиком. Всё — с сервера, из той же таблицы, что и
 * разбор, поэтому справка и парсер не расходятся. Примеры копируются в
 * буфер, готовые сценарии — ещё и вставляются в редактор.
 */
/** «?» — страница «Команды сценариев» на сайте справки. */
function CommandsHelp({ me }: { me: Me }) {
  return <HelpButton docKey="hub:script-commands" isHub admin={me.is_admin} version={me.hub_version} compact />
}

/**
 * Вкладка «Справка»: по умолчанию — страница «Команды сценариев» с сайта
 * справки (её собирают из того же описания команд, что и разбор); без
 * доступа к сайту — справка из nkt, она же умеет вставлять готовые
 * сценарии в редактор.
 */
function ScriptHelpTab({ canInsert, onInsert }: { canInsert: boolean; onInsert: (text: string) => void }) {
  const { t } = useTranslation()
  return (
    <SiteHelpTab
      docKey="hub:script-commands"
      isHub
      storageKey="nkt-script-help-source"
      siteHint={t('scripts.help.siteHint')}
      nktHint={t('scripts.help.nktHint')}
      fallback={<ScriptHelp canInsert={canInsert} onInsert={onInsert} />}
    />
  )
}

function ScriptHelp({ canInsert, onInsert }: { canInsert: boolean; onInsert: (text: string) => void }) {
  const { t } = useTranslation()
  const help = useApi<HelpData>('/hub/scripts/help')
  if (help.loading && !help.data) return <Loading what={t('scripts.tabHelp')} />
  if (help.error) return <Banner kind="error">{help.error}</Banner>
  const d = help.data
  if (!d) return null
  const insert = (text: string) => {
    void (async () => {
      if (!canInsert) return
      if (await confirmAction(t('scripts.help.confirmInsert'), { okText: t('scripts.help.insert'), danger: false })) onInsert(text)
    })()
  }
  return (
    <div className="col" style={{ gap: '1rem' }}>
      <section className="col" style={{ gap: '0.4rem' }}>
        <h3 className="script-help-h">{t('scripts.help.rules')}</h3>
        <p className="small" style={{ margin: 0 }}>{d.intro}</p>
        <ul className="small" style={{ margin: 0, paddingLeft: '1.2rem' }}>
          {d.rules.map((r, i) => (
            <li key={i}>{r}</li>
          ))}
        </ul>
      </section>

      <section className="col" style={{ gap: '0.6rem' }}>
        <h3 className="script-help-h">{t('scripts.help.commands')}</h3>
        <div className="small muted">
          {d.commands.map((c) => (
            <a key={c.kind} href={`#cmd-${c.kind}`} className="script-help-link" onClick={(e) => { e.preventDefault(); document.getElementById(`cmd-${c.kind}`)?.scrollIntoView({ block: 'start' }) }}>
              <code className="mono">{c.syntax.split(/\s/)[0] === 'on' ? c.syntax.split(/\s/)[2] : c.syntax.split(/\s/)[0]}</code>
            </a>
          ))}
        </div>
        {d.commands.map((c) => (
          <div key={c.kind} id={`cmd-${c.kind}`} className="script-help-cmd">
            <div className="row spread" style={{ alignItems: 'flex-start', gap: '0.5rem' }}>
              <pre className="mono script-help-syntax">{c.syntax}</pre>
              <CopyButton text={c.syntax} />
            </div>
            <div className="small">{c.summary}</div>
            {c.args.length > 0 && (
              <ul className="small" style={{ margin: '0.3rem 0 0', paddingLeft: '1.2rem' }}>
                {c.args.map((a) => (
                  <li key={a.name}>
                    <code className="mono">{a.name}</code>
                    {a.required && <span className="muted"> *</span>} — {a.desc}
                  </li>
                ))}
              </ul>
            )}
            <div className="row spread" style={{ alignItems: 'flex-start', gap: '0.5rem', marginTop: '0.4rem' }}>
              <pre className="mono small script-help-example">{c.example}</pre>
              <CopyButton text={c.example} />
            </div>
          </div>
        ))}
      </section>

      <section className="col" style={{ gap: '0.6rem' }}>
        <h3 className="script-help-h">{t('scripts.help.examples')}</h3>
        <p className="small muted" style={{ margin: 0 }}>{t('scripts.help.examplesHint')}</p>
        {d.examples.map((e) => (
          <div key={e.title} className="script-help-cmd">
            <div className="row spread" style={{ alignItems: 'center', gap: '0.5rem', flexWrap: 'wrap' }}>
              <div>
                <strong>{e.title}</strong>
                <div className="small muted">{e.summary}</div>
              </div>
              <span className="row" style={{ gap: '0.25rem' }}>
                <CopyButton text={e.content} />
                {canInsert && (
                  <Button size="small" onClick={() => insert(e.content)}>
                    {t('scripts.help.insert')}
                  </Button>
                )}
              </span>
            </div>
            <pre className="mono small script-help-example">{e.content}</pre>
          </div>
        ))}
      </section>
    </div>
  )
}

function checkTitle(t: (k: string, o?: Record<string, unknown>) => string, check: CheckResult) {
  return check.issues.length > 0 ? t('scripts.checkIssues', { count: check.issues.length }) : t('scripts.checkOk', { count: check.steps.length })
}

/** Итог «Проверить»: ошибки по строкам или шаги и что спросит запуск —
 * на странице и в окне редактора. */
function CheckView({ check }: { check: CheckResult }) {
  const { t } = useTranslation()
  return (
    <>
              {check.issues.length > 0 ? (
                <ul className="col" style={{ gap: '0.2rem', margin: 0, paddingLeft: '1.2rem' }}>
                  {check.issues.map((i, n) => (
                    <li key={n}>
                      <span className="mono muted">{t('scripts.line', { line: i.line })}</span> {i.error}
                    </li>
                  ))}
                </ul>
              ) : (
                <>
                  {(check.warnings ?? []).length > 0 && (
                    <Banner kind="warn">
                      <ul className="col" style={{ gap: '0.2rem', margin: 0, paddingLeft: '1.2rem' }}>
                        {check.warnings!.map((i, n) => (
                          <li key={n}>
                            <span className="mono muted">{t('scripts.line', { line: i.line })}</span> {i.error}
                          </li>
                        ))}
                      </ul>
                    </Banner>
                  )}
                  {check.asks.length > 0 && (
                    <p className="small muted" style={{ marginTop: 0 }}>
                      {t('scripts.willAsk', { items: check.asks.map((a) => askLabel(a)).join(', ') })}
                    </p>
                  )}
                  <div className="table-wrap">
                    <DataTable<ScriptStep>
                      dataSource={check.steps}
                      rowKey="line"
                      columns={[
                        { title: '#', key: 'line', width: 60, render: (_, s) => <span className="mono muted">{s.line}</span> },
                        { title: t('scripts.colHost'), key: 'host', width: 140, render: (_, s) => {
                            const hs = s.hosts && s.hosts.length > 0 ? s.hosts : s.host ? [s.host] : []
                            return hs.length > 0 ? hs.map((h) => <Tag key={h}>{h}</Tag>) : <span className="muted">—</span>
                          },
                        },
                        { title: t('scripts.colStep'), key: 'text', render: (_, s) => <code className="mono">{s.text}</code> },
                      ]}
                    />
                  </div>
                </>
              )}
    </>
  )
}
