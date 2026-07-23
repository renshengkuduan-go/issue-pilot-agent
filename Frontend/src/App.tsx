import { FormEvent, useCallback, useEffect, useMemo, useState } from 'react'
import {
  AlertCircle, Bot, Check, CheckCircle2, ChevronRight, Circle, Clock3,
  ExternalLink, FileSearch, GitBranch, Link, LoaderCircle, Menu, PanelLeftClose,
  Plus, RefreshCw, Send, Server, ShieldCheck, Sparkles, X,
} from 'lucide-react'
import { api } from './api'
import type { Task, TaskReference, TaskStatus } from './types'

const HISTORY_KEY = 'issue-pilot.tasks'
const activeStatuses: TaskStatus[] = ['PENDING', 'CLASSIFYING', 'ANALYZING', 'PUBLISHING']
const statusCopy: Record<TaskStatus, string> = {
  PENDING: '等待处理', CLASSIFYING: '正在分类', ANALYZING: '正在分析',
  WAITING_APPROVAL: '等待审核', PUBLISHING: '正在发布', COMPLETED: '已完成', FAILED: '处理失败',
}

function loadHistory(): TaskReference[] {
  try { return JSON.parse(localStorage.getItem(HISTORY_KEY) || '[]') }
  catch { return [] }
}

function formatTime(value: string) {
  return new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }).format(new Date(value))
}

function StatusBadge({ status }: { status: TaskStatus }) {
  const working = activeStatuses.includes(status)
  return <span className={`status-badge status-${status.toLowerCase()}`}>
    {working ? <LoaderCircle size={13} className="spin" /> : status === 'FAILED' ? <AlertCircle size={13} /> : <Circle size={10} fill="currentColor" />}
    {statusCopy[status]}
  </span>
}

function Sidebar({ history, selectedId, open, onClose, onNew, onSelect }: {
  history: TaskReference[]; selectedId: string | null; open: boolean
  onClose: () => void; onNew: () => void; onSelect: (id: string) => void
}) {
  return <>
    {open && <button className="backdrop" aria-label="关闭侧栏" onClick={onClose} />}
    <aside className={`sidebar ${open ? 'sidebar-open' : ''}`}>
      <div className="brand"><span className="brand-mark"><Bot size={19} /></span><span>Issue Pilot</span>
        <button className="icon-button sidebar-close" aria-label="关闭侧栏" title="关闭侧栏" onClick={onClose}><PanelLeftClose size={18} /></button>
      </div>
      <button className="new-task-button" onClick={onNew}><Plus size={17} />新建分析</button>
      <div className="sidebar-label">最近任务</div>
      <nav className="history-list" aria-label="最近任务">
        {history.length === 0 && <div className="history-empty">暂无任务</div>}
        {history.map(item => <button key={item.id} className={`history-item ${selectedId === item.id ? 'active' : ''}`} onClick={() => onSelect(item.id)}>
          <span className="history-title">{item.title}</span>
          <span className="history-time">{formatTime(item.createdAt)}</span>
          <ChevronRight size={15} className="history-arrow" />
        </button>)}
      </nav>
      <div className="sidebar-footer"><span className="connection-dot" />Agent workspace</div>
    </aside>
  </>
}

function CreateTask({ onCreated }: { onCreated: (task: Task) => void }) {
  const [mode, setMode] = useState<'github' | 'manual'>('github')
  const [issueUrl, setIssueUrl] = useState('')
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [githubConfigured, setGitHubConfigured] = useState<boolean | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    api.githubStatus().then(result => setGitHubConfigured(result.configured)).catch(() => setGitHubConfigured(false))
  }, [])

  const validGitHubUrl = /^https:\/\/github\.com\/[^/]+\/[^/]+\/issues\/\d+\/?$/.test(issueUrl.trim())

  async function submit(event: FormEvent) {
    event.preventDefault()
    if (submitting || (mode === 'github' ? !validGitHubUrl : !title.trim())) return
    setSubmitting(true); setError('')
    try {
      const created = mode === 'github'
        ? await api.importGitHubIssue(issueUrl.trim())
        : await api.createTask(title.trim(), body.trim())
      onCreated(created)
    }
    catch (err) { setError(err instanceof Error ? err.message : '创建任务失败') }
    finally { setSubmitting(false) }
  }

  return <main className="main-content create-view">
    <div className="page-heading"><div><div className="eyebrow"><Sparkles size={14} />AI ISSUE ANALYSIS</div><h1>导入并分析 Issue</h1></div></div>
    <form className={`issue-editor ${mode === 'github' ? 'github-editor' : ''}`} onSubmit={submit}>
      <div className="mode-toolbar" role="group" aria-label="任务来源">
        <button type="button" className={mode === 'github' ? 'active' : ''} onClick={() => { setMode('github'); setError('') }}><GitBranch size={16} />GitHub Issue</button>
        <button type="button" className={mode === 'manual' ? 'active' : ''} onClick={() => { setMode('manual'); setError('') }}><FileSearch size={16} />手动输入</button>
      </div>
      {mode === 'github' ? <>
        <div className="github-source">
          <div className="github-status-row">
            <span className={`integration-state ${githubConfigured === true ? 'ready' : githubConfigured === false ? 'missing' : ''}`}>
              <span />{githubConfigured === null ? '正在检查 GitHub' : githubConfigured ? 'GitHub 已连接' : 'GitHub 未配置'}
            </span>
          </div>
          <label htmlFor="github-issue-url">GitHub Issue URL</label>
          <div className="url-input"><Link size={19} /><input id="github-issue-url" value={issueUrl} onChange={e => setIssueUrl(e.target.value)} placeholder="https://github.com/owner/repository/issues/123" autoFocus /></div>
          {issueUrl && !validGitHubUrl && <span className="field-hint invalid">请输入完整的 GitHub Issue 地址</span>}
          {!issueUrl && <span className="field-hint">系统会读取标题和描述，分析结果经你批准后回写为 Issue 评论。</span>}
        </div>
        {githubConfigured === false && <div className="configuration-banner"><AlertCircle size={18} /><div><strong>需要配置 GitHub Token</strong><span>在 Backend/.env 中设置 GITHUB_TOKEN，然后重启 API 和 Worker。</span></div></div>}
        <div className="github-workflow" aria-label="GitHub 处理流程">
          <span><strong>1</strong>读取 Issue</span><ChevronRight size={15} /><span><strong>2</strong>Agent 分析</span><ChevronRight size={15} /><span><strong>3</strong>人工审批</span><ChevronRight size={15} /><span><strong>4</strong>回写评论</span>
        </div>
      </> : <>
        <div className="field"><label htmlFor="issue-title">Issue 标题</label><input id="issue-title" value={title} onChange={e => setTitle(e.target.value)} maxLength={500} placeholder="例如：登录接口偶发返回 500" autoFocus /></div>
        <div className="field body-field"><label htmlFor="issue-body">问题描述</label><textarea id="issue-body" value={body} onChange={e => setBody(e.target.value)} placeholder="粘贴复现步骤、错误日志和相关上下文" /></div>
      </>}
      {error && <div className="error-banner"><AlertCircle size={17} />{error}</div>}
      <div className="editor-footer"><span>{mode === 'github' ? '只会在批准后发布评论' : `${body.length.toLocaleString()} 字符`}</span><button className="primary-button" disabled={(mode === 'github' ? !validGitHubUrl || githubConfigured !== true : !title.trim()) || submitting} type="submit">
        {submitting ? <LoaderCircle size={17} className="spin" /> : mode === 'github' ? <GitBranch size={17} /> : <Send size={17} />}{submitting ? '正在导入' : mode === 'github' ? '导入并分析' : '开始分析'}
      </button></div>
    </form>
  </main>
}

function Progress({ status }: { status: TaskStatus }) {
  const steps = [
    { key: 'CLASSIFYING', label: '问题分类', icon: FileSearch },
    { key: 'ANALYZING', label: '深度分析', icon: Sparkles },
    { key: 'WAITING_APPROVAL', label: '人工审核', icon: ShieldCheck },
    { key: 'COMPLETED', label: '完成发布', icon: Check },
  ]
  const rank: Record<TaskStatus, number> = { PENDING: 0, CLASSIFYING: 0, ANALYZING: 1, WAITING_APPROVAL: 2, PUBLISHING: 3, COMPLETED: 4, FAILED: -1 }
  return <div className="progress-strip">
    {steps.map((step, index) => { const Icon = step.icon; const complete = rank[status] > index; const current = rank[status] === index
      return <div className={`progress-step ${complete ? 'complete' : ''} ${current ? 'current' : ''}`} key={step.key}>
        <span className="step-icon">{complete ? <Check size={15} /> : current && activeStatuses.includes(status) ? <LoaderCircle size={15} className="spin" /> : <Icon size={15} />}</span>
        <span>{step.label}</span>{index < steps.length - 1 && <span className="step-line" />}
      </div> })}
  </div>
}

function TaskDetail({ task, loading, error, onRefresh, onApprove }: {
  task: Task | null; loading: boolean; error: string; onRefresh: () => void; onApprove: () => Promise<void>
}) {
  const [approving, setApproving] = useState(false)
  async function approve() { setApproving(true); try { await onApprove() } finally { setApproving(false) } }
  if (!task && loading) return <main className="main-content centered"><LoaderCircle size={28} className="spin" /><span>正在加载任务</span></main>
  if (!task) return <main className="main-content centered"><AlertCircle size={30} /><h2>无法加载任务</h2><p>{error}</p><button className="secondary-button" onClick={onRefresh}><RefreshCw size={16} />重新加载</button></main>

  return <main className="main-content task-view">
    <div className="page-heading task-heading"><div><div className="task-meta"><StatusBadge status={task.status} /><span>#{task.id.slice(0, 8)}</span><span>{formatTime(task.created_at)}</span></div><h1>{task.issue_title}</h1></div>
      <button className="icon-button" onClick={onRefresh} title="刷新任务" aria-label="刷新任务"><RefreshCw size={18} className={loading ? 'spin' : ''} /></button>
    </div>
    <Progress status={task.status} />
    {error && <div className="error-banner"><AlertCircle size={17} />{error}</div>}
    {task.status === 'FAILED' && <div className="failure-panel"><AlertCircle size={20} /><div><strong>Agent 处理失败</strong><p>{task.error_message || '请检查 Worker 和模型服务日志。'}</p></div></div>}
    <div className="detail-grid">
      <section className="result-pane">
        <div className="section-title"><Bot size={18} /><h2>Agent 分析</h2></div>
        {task.analysis ? <div className="analysis-text">{task.analysis}</div> : <div className="analysis-pending"><LoaderCircle size={22} className="spin" /><span>{statusCopy[task.status]}</span></div>}
      </section>
      <aside className="context-pane">
        {task.source_url && <section className="source-section"><div className="section-title"><GitBranch size={17} /><h2>GitHub 来源</h2></div>
          <a className="source-link" href={task.source_url} target="_blank" rel="noreferrer"><span>{task.repo_owner}/{task.repo_name}#{task.issue_number}</span><ExternalLink size={14} /></a>
          {task.published_comment_url
            ? <a className="published-link" href={task.published_comment_url} target="_blank" rel="noreferrer"><CheckCircle2 size={14} />查看已发布评论<ExternalLink size={13} /></a>
            : <p className="source-note">审批完成后，分析结果会以评论发布到这个 Issue。</p>}
        </section>}
        <section><div className="section-title"><FileSearch size={17} /><h2>分类结果</h2></div>
          <dl className="metadata"><div><dt>类别</dt><dd>{task.category || '待生成'}</dd></div><div><dt>优先级</dt><dd className={`priority priority-${task.priority}`}>{task.priority || '待生成'}</dd></div><div><dt>版本</dt><dd>v{task.version}</dd></div></dl>
        </section>
        <section><div className="section-title"><Clock3 size={17} /><h2>原始描述</h2></div><p className="issue-body">{task.issue_body || '未提供描述'}</p></section>
      </aside>
    </div>
    {task.status === 'WAITING_APPROVAL' && <div className="approval-bar"><div><ShieldCheck size={20} /><span><strong>分析已就绪</strong><small>{task.source_url ? '批准后将回写 GitHub Issue 评论' : '审核结果后完成任务'}</small></span></div><button className="primary-button" onClick={approve} disabled={approving}>{approving ? <LoaderCircle size={17} className="spin" /> : <CheckCircle2 size={17} />}{approving ? '正在批准' : task.source_url ? '批准并回写评论' : '批准并完成'}</button></div>}
  </main>
}

export default function App() {
  const [history, setHistory] = useState<TaskReference[]>(loadHistory)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [task, setTask] = useState<Task | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [online, setOnline] = useState<boolean | null>(null)
  const creating = selectedId === null

  const fetchTask = useCallback(async (quiet = false) => {
    if (!selectedId) return
    if (!quiet) setLoading(true); setError('')
    try { setTask(await api.getTask(selectedId)); setOnline(true) }
    catch (err) { setError(err instanceof Error ? err.message : '加载失败'); setOnline(false) }
    finally { setLoading(false) }
  }, [selectedId])

  useEffect(() => { if (selectedId) void fetchTask(); else setTask(null) }, [selectedId, fetchTask])
  useEffect(() => {
    if (!selectedId || !task || !activeStatuses.includes(task.status)) return
    const timer = window.setInterval(() => void fetchTask(true), 1800)
    return () => window.clearInterval(timer)
  }, [selectedId, task?.status, fetchTask])
  useEffect(() => { api.health().then(() => setOnline(true)).catch(() => setOnline(false)) }, [])

  const headerStatus = useMemo(() => online === null ? '正在连接' : online ? '服务正常' : '服务离线', [online])
  function select(id: string) { setSelectedId(id); setSidebarOpen(false) }
  function created(createdTask: Task) {
    const next = [{ id: createdTask.id, title: createdTask.issue_title, createdAt: createdTask.created_at }, ...history.filter(item => item.id !== createdTask.id)].slice(0, 20)
    setHistory(next); localStorage.setItem(HISTORY_KEY, JSON.stringify(next)); setTask(createdTask); setSelectedId(createdTask.id)
  }
  async function approve() { if (!selectedId) return; setTask(await api.approveTask(selectedId)); setError('') }

  return <div className="app-shell">
    <Sidebar history={history} selectedId={selectedId} open={sidebarOpen} onClose={() => setSidebarOpen(false)} onNew={() => { setSelectedId(null); setSidebarOpen(false) }} onSelect={select} />
    <div className="workspace">
      <header className="topbar"><button className="icon-button menu-button" aria-label="打开侧栏" title="打开侧栏" onClick={() => setSidebarOpen(true)}><Menu size={19} /></button><span className="mobile-brand"><Bot size={18} />Issue Pilot</span><div className={`service-status ${online === false ? 'offline' : ''}`}><Server size={14} />{headerStatus}</div></header>
      {creating ? <CreateTask onCreated={created} /> : <TaskDetail task={task} loading={loading} error={error} onRefresh={() => void fetchTask()} onApprove={approve} />}
    </div>
  </div>
}
