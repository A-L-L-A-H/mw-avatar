'use client'

import { useState } from 'react'
import { Flag, Plus, Search, Trash2 } from 'lucide-react'
import { AvatarEmptyState, AvatarStatusLabel, type StatusTone } from '@avatar/ui'
import {
  computeProjectProgress,
  filterProjects,
  PRIORITIES,
  PROJECT_DISCIPLINES,
  PROJECT_STATUSES,
  TASK_STATUSES,
  type Priority,
  type Project,
  type ProjectActivity,
  type ProjectCreateInput,
  type ProjectDiscipline,
  type ProjectStatus,
  type ProjectTask,
  type ProjectTaskCreateInput,
  type ProjectTaskUpdateInput,
  type ProjectUpdateInput,
  type TaskKind,
  type TaskStatus,
} from '@avatar/db'

interface ProjectsPanelProps {
  locale: 'en' | 'id'
  projects: Project[]
  selectedId: string | null
  tasks: ProjectTask[]
  activity: ProjectActivity[]
  detailLoading: boolean
  onSelect: (projectId: string) => void
  onCreateProject: (input: ProjectCreateInput) => Promise<void>
  onUpdateProject: (projectId: string, patch: ProjectUpdateInput) => Promise<void>
  onCreateTask: (projectId: string, input: ProjectTaskCreateInput) => Promise<void>
  onUpdateTask: (projectId: string, taskId: string, patch: ProjectTaskUpdateInput) => Promise<void>
  onDeleteTask: (projectId: string, taskId: string) => Promise<void>
  onAddActivity: (projectId: string, message: string) => Promise<void>
}

function projectTone(status: ProjectStatus): StatusTone {
  if (status === 'active') return 'ok'
  if (status === 'planning') return 'accent'
  if (status === 'on_hold') return 'warn'
  return 'neutral'
}

function taskTone(status: TaskStatus): StatusTone {
  if (status === 'done') return 'ok'
  if (status === 'in_progress' || status === 'review') return 'warn'
  if (status === 'blocked') return 'alert'
  return 'neutral'
}

export function ProjectsPanel({
  locale,
  projects,
  selectedId,
  tasks,
  activity,
  detailLoading,
  onSelect,
  onCreateProject,
  onUpdateProject,
  onCreateTask,
  onUpdateTask,
  onDeleteTask,
  onAddActivity,
}: ProjectsPanelProps) {
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState<ProjectStatus | 'all'>('all')
  const [disciplineFilter, setDisciplineFilter] = useState<ProjectDiscipline | 'all'>('all')
  const [showNewForm, setShowNewForm] = useState(false)

  // New project form state
  const [newTitle, setNewTitle] = useState('')
  const [newClient, setNewClient] = useState('')
  const [newDiscipline, setNewDiscipline] = useState<ProjectDiscipline>('build')
  const [newPriority, setNewPriority] = useState<Priority>('medium')
  const [newTargetDate, setNewTargetDate] = useState('')
  const [newSummary, setNewSummary] = useState('')

  // New task form state
  const [taskKind, setTaskKind] = useState<TaskKind>('task')
  const [taskTitle, setTaskTitle] = useState('')
  const [taskAssignee, setTaskAssignee] = useState('')
  const [taskPriority, setTaskPriority] = useState<Priority>('medium')
  const [taskDueDate, setTaskDueDate] = useState('')

  // Activity form state
  const [activityText, setActivityText] = useState('')
  const [busy, setBusy] = useState(false)

  const filtered = filterProjects(projects, {
    search,
    status: statusFilter,
    discipline: disciplineFilter,
  })
  const selected = projects.find((item) => item.id === selectedId) ?? filtered[0] ?? null
  const progress = computeProjectProgress(tasks)

  async function handleCreateProject(e: React.FormEvent) {
    e.preventDefault()
    if (!newTitle.trim() || !newClient.trim()) return
    setBusy(true)
    try {
      await onCreateProject({
        title: newTitle.trim(),
        clientName: newClient.trim(),
        discipline: newDiscipline,
        priority: newPriority,
        targetDate: newTargetDate,
        summary: newSummary.trim(),
      })
      setNewTitle('')
      setNewClient('')
      setNewTargetDate('')
      setNewSummary('')
      setShowNewForm(false)
    } finally {
      setBusy(false)
    }
  }

  async function handleCreateTask(e: React.FormEvent) {
    e.preventDefault()
    if (!selected || !taskTitle.trim()) return
    setBusy(true)
    try {
      await onCreateTask(selected.id, {
        kind: taskKind,
        title: taskTitle.trim(),
        assignee: taskAssignee.trim(),
        priority: taskPriority,
        dueDate: taskDueDate,
      })
      setTaskTitle('')
      setTaskAssignee('')
      setTaskDueDate('')
    } finally {
      setBusy(false)
    }
  }

  async function handleActivitySubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!selected || !activityText.trim()) return
    setBusy(true)
    try {
      await onAddActivity(selected.id, activityText.trim())
      setActivityText('')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="admin-workspace-grid">
      <section className="admin-list-pane" aria-label={locale === 'id' ? 'Daftar proyek' : 'Projects list'}>
        <div className="admin-toolbar">
          <label className="admin-search">
            <Search size={14} aria-hidden="true" />
            <input
              type="search"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={locale === 'id' ? 'Cari kode, judul, klien...' : 'Search code, title, client...'}
              aria-label="Search projects"
            />
          </label>
          <select
            value={disciplineFilter}
            onChange={(e) => setDisciplineFilter(e.target.value as ProjectDiscipline | 'all')}
            aria-label="Filter discipline"
          >
            <option value="all">{locale === 'id' ? 'Semua bidang' : 'All disciplines'}</option>
            {PROJECT_DISCIPLINES.map((d) => (
              <option key={d} value={d}>
                {d.toUpperCase()}
              </option>
            ))}
          </select>
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value as ProjectStatus | 'all')}
            aria-label="Filter project status"
          >
            <option value="all">{locale === 'id' ? 'Semua status' : 'All statuses'}</option>
            {PROJECT_STATUSES.map((st) => (
              <option key={st} value={st}>
                {st.replace('_', ' ').toUpperCase()}
              </option>
            ))}
          </select>
          <button
            type="button"
            className="admin-btn admin-btn-dark"
            onClick={() => setShowNewForm((prev) => !prev)}
          >
            <Plus size={14} />
            {locale === 'id' ? 'Proyek Baru' : 'New Project'}
          </button>
        </div>

        {showNewForm && (
          <form className="admin-create-panel" onSubmit={(e) => void handleCreateProject(e)}>
            <span className="mono-label">{locale === 'id' ? 'BUAT PROYEK BARU' : 'CREATE PROJECT'}</span>
            <div className="admin-form-grid">
              <input
                value={newTitle}
                onChange={(e) => setNewTitle(e.target.value)}
                placeholder={locale === 'id' ? 'Judul proyek (mis. RADAR Office Rollout)' : 'Project title (e.g. RADAR Office Rollout)'}
                required
              />
              <input
                value={newClient}
                onChange={(e) => setNewClient(e.target.value)}
                placeholder={locale === 'id' ? 'Klien / Tim internal' : 'Client / Internal owner'}
                required
              />
              <select
                value={newDiscipline}
                onChange={(e) => setNewDiscipline(e.target.value as ProjectDiscipline)}
              >
                {PROJECT_DISCIPLINES.map((d) => (
                  <option key={d} value={d}>
                    {d.toUpperCase()}
                  </option>
                ))}
              </select>
              <select
                value={newPriority}
                onChange={(e) => setNewPriority(e.target.value as Priority)}
              >
                {PRIORITIES.map((p) => (
                  <option key={p} value={p}>
                    {p.toUpperCase()}
                  </option>
                ))}
              </select>
              <input
                type="date"
                value={newTargetDate}
                onChange={(e) => setNewTargetDate(e.target.value)}
                aria-label="Target delivery date"
              />
            </div>
            <textarea
              rows={2}
              value={newSummary}
              onChange={(e) => setNewSummary(e.target.value)}
              placeholder={locale === 'id' ? 'Ringkasan target & deliverables...' : 'Scope summary and key deliverables...'}
            />
            <div className="admin-form-actions">
              <button type="submit" className="admin-btn admin-btn-accent" disabled={busy}>
                {locale === 'id' ? 'Simpan Proyek' : 'Save Project'}
              </button>
              <button type="button" className="admin-btn" onClick={() => setShowNewForm(false)}>
                {locale === 'id' ? 'Batal' : 'Cancel'}
              </button>
            </div>
          </form>
        )}

        {filtered.length === 0 ? (
          <AvatarEmptyState
            kicker="PROJECT LEDGER / EMPTY"
            title={locale === 'id' ? 'Belum ada proyek tercatat.' : 'No projects tracked yet.'}
            description={
              locale === 'id'
                ? 'Buat proyek baru atau konversi inquiry yang sudah diterima langsung dari tab Inquiries.'
                : 'Create a project directly or convert an accepted inquiry from the Inquiries tab.'
            }
            action={
              <button
                type="button"
                className="admin-btn admin-btn-dark"
                onClick={() => setShowNewForm(true)}
              >
                <Plus size={14} />
                {locale === 'id' ? 'Buat Proyek Pertama' : 'Create First Project'}
              </button>
            }
          />
        ) : (
          <div className="admin-table-wrap">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>Code</th>
                  <th>{locale === 'id' ? 'Proyek' : 'Project'}</th>
                  <th>{locale === 'id' ? 'Bidang' : 'Discipline'}</th>
                  <th>Status</th>
                  <th>{locale === 'id' ? 'Target' : 'Target'}</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map((prj) => (
                  <tr
                    key={prj.id}
                    tabIndex={0}
                    aria-selected={selected?.id === prj.id}
                    className={selected?.id === prj.id ? 'is-selected' : undefined}
                    onClick={() => onSelect(prj.id)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault()
                        onSelect(prj.id)
                      }
                    }}
                  >
                    <td className="admin-mono">{prj.code}</td>
                    <td>
                      <div className="admin-cell-primary">{prj.title}</div>
                      <div className="admin-cell-sub">
                        {prj.clientName}
                        {prj.ownerName ? ` · ${prj.ownerName}` : ''}
                      </div>
                    </td>
                    <td className="admin-mono">{prj.discipline.toUpperCase()}</td>
                    <td>
                      <AvatarStatusLabel
                        label={prj.status.replace('_', ' ').toUpperCase()}
                        tone={projectTone(prj.status)}
                      />
                    </td>
                    <td className="admin-mono">{prj.targetDate || '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <aside className="admin-detail-pane" aria-label={locale === 'id' ? 'Detail proyek' : 'Project detail'}>
        {!selected ? (
          <AvatarEmptyState
            kicker="PROJECT WORKSPACE"
            title={locale === 'id' ? 'Pilih satu proyek.' : 'Select a project.'}
            description={
              locale === 'id'
                ? 'Kelola milestone, tugas, tenggat waktu, dan riwayat aktivitas di panel ini.'
                : 'Manage milestones, tasks, assignees, due dates, progress, and operational activity here.'
            }
          />
        ) : (
          <div className="admin-detail-body">
            <div className="admin-detail-head">
              <div>
                <span className="mono-label">
                  {selected.code} · {selected.discipline.toUpperCase()} · {selected.clientName}
                </span>
                <h2>{selected.title}</h2>
                {selected.summary ? <p className="admin-detail-sub">{selected.summary}</p> : null}
              </div>
              <div className="admin-progress-readout">
                <strong>{progress.percent}%</strong>
                <span>
                  {progress.done}/{progress.total} {locale === 'id' ? 'selesai' : 'done'}
                  {progress.overdue > 0 ? ` · ${progress.overdue} overdue` : ''}
                </span>
              </div>
            </div>

            <div className="admin-progress-bar" aria-label={`Project progress ${progress.percent}%`}>
              <span style={{ width: `${progress.percent}%` }} />
            </div>

            <div className="admin-controls-grid">
              <label>
                <span>Status</span>
                <select
                  value={selected.status}
                  onChange={(e) =>
                    void onUpdateProject(selected.id, { status: e.target.value as ProjectStatus })
                  }
                >
                  {PROJECT_STATUSES.map((st) => (
                    <option key={st} value={st}>
                      {st.replace('_', ' ').toUpperCase()}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                <span>Priority</span>
                <select
                  value={selected.priority}
                  onChange={(e) =>
                    void onUpdateProject(selected.id, { priority: e.target.value as Priority })
                  }
                >
                  {PRIORITIES.map((p) => (
                    <option key={p} value={p}>
                      {p.toUpperCase()}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                <span>{locale === 'id' ? 'Target Tanggal' : 'Target Date'}</span>
                <input
                  type="date"
                  value={selected.targetDate}
                  onChange={(e) =>
                    void onUpdateProject(selected.id, { targetDate: e.target.value })
                  }
                />
              </label>
            </div>

            <div className="admin-notes-section">
              <div className="admin-notes-head">
                <span className="mono-label">
                  {locale === 'id' ? 'MILESTONE & TUGAS' : 'MILESTONES & TASKS'}
                </span>
                <span className="admin-mono">
                  {progress.milestonesDone}/{progress.milestonesTotal} M · {progress.done}/{progress.total} T
                </span>
              </div>

              <form className="admin-note-form" onSubmit={(e) => void handleCreateTask(e)}>
                <div className="admin-note-form-row">
                  <select
                    value={taskKind}
                    onChange={(e) => setTaskKind(e.target.value as TaskKind)}
                    aria-label="Item kind"
                  >
                    <option value="task">Task</option>
                    <option value="milestone">Milestone</option>
                  </select>
                  <select
                    value={taskPriority}
                    onChange={(e) => setTaskPriority(e.target.value as Priority)}
                    aria-label="Task priority"
                  >
                    {PRIORITIES.map((p) => (
                      <option key={p} value={p}>
                        {p.toUpperCase()}
                      </option>
                    ))}
                  </select>
                  <input
                    type="date"
                    value={taskDueDate}
                    onChange={(e) => setTaskDueDate(e.target.value)}
                    aria-label="Task due date"
                  />
                </div>
                <div className="admin-note-form-row">
                  <input
                    value={taskTitle}
                    onChange={(e) => setTaskTitle(e.target.value)}
                    placeholder={
                      locale === 'id' ? 'Judul milestone atau tugas...' : 'Milestone or task title...'
                    }
                    required
                  />
                  <input
                    value={taskAssignee}
                    onChange={(e) => setTaskAssignee(e.target.value)}
                    placeholder={locale === 'id' ? 'Assignee' : 'Assignee'}
                  />
                </div>
                <button type="submit" className="admin-btn admin-btn-dark" disabled={busy}>
                  <Plus size={14} />
                  {locale === 'id' ? 'Tambah Item' : 'Add Task / Milestone'}
                </button>
              </form>

              {detailLoading ? (
                <p className="admin-muted-line">{locale === 'id' ? 'Memuat tugas...' : 'Loading tasks...'}</p>
              ) : tasks.length === 0 ? (
                <p className="admin-muted-line">
                  {locale === 'id' ? 'Belum ada tugas di proyek ini.' : 'No milestones or tasks added yet.'}
                </p>
              ) : (
                <ul className="admin-task-list">
                  {tasks.map((task) => (
                    <li key={task.id} className={task.status === 'done' ? 'is-completed' : undefined}>
                      <div className="admin-task-main">
                        <div className="admin-task-title">
                          {task.kind === 'milestone' ? <Flag size={13} aria-label="Milestone" /> : null}
                          <strong>{task.title}</strong>
                        </div>
                        <span className="admin-mono">
                          {task.kind.toUpperCase()} · {task.priority.toUpperCase()}
                          {task.assignee ? ` · ${task.assignee}` : ''}
                          {task.dueDate ? ` · DUE ${task.dueDate}` : ''}
                        </span>
                      </div>
                      <div className="admin-task-actions">
                        <AvatarStatusLabel
                          label={task.status.replace('_', ' ').toUpperCase()}
                          tone={taskTone(task.status)}
                        />
                        <select
                          aria-label={`Change status for ${task.title}`}
                          value={task.status}
                          onChange={(e) =>
                            void onUpdateTask(selected.id, task.id, {
                              status: e.target.value as TaskStatus,
                            })
                          }
                        >
                          {TASK_STATUSES.map((st) => (
                            <option key={st} value={st}>
                              {st.replace('_', ' ').toUpperCase()}
                            </option>
                          ))}
                        </select>
                        <button
                          type="button"
                          className="admin-icon-btn"
                          aria-label={`Delete ${task.title}`}
                          onClick={() => void onDeleteTask(selected.id, task.id)}
                        >
                          <Trash2 size={14} />
                        </button>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </div>

            <div className="admin-notes-section">
              <div className="admin-notes-head">
                <span className="mono-label">
                  {locale === 'id' ? 'RIWAYAT AKTIVITAS' : 'ACTIVITY HISTORY'}
                </span>
                <span className="admin-mono">{activity.length}</span>
              </div>
              <form className="admin-inline-input" onSubmit={(e) => void handleActivitySubmit(e)}>
                <input
                  value={activityText}
                  onChange={(e) => setActivityText(e.target.value)}
                  placeholder={
                    locale === 'id'
                      ? 'Catat update pengiriman, rilis, atau blocker...'
                      : 'Log delivery note, release, or blocker...'
                  }
                  required
                />
                <button type="submit" className="admin-btn" disabled={busy}>
                  {locale === 'id' ? 'Catat' : 'Log'}
                </button>
              </form>
              {activity.length === 0 ? (
                <p className="admin-muted-line">
                  {locale === 'id' ? 'Belum ada catatan aktivitas.' : 'No activity entries yet.'}
                </p>
              ) : (
                <ul className="admin-activity-list">
                  {activity.map((entry) => (
                    <li key={entry.id}>
                      <span className="admin-mono">
                        {entry.createdAt.slice(0, 16).replace('T', ' ')} · {entry.authorEmail}
                      </span>
                      <p>{entry.message}</p>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        )}
      </aside>
    </div>
  )
}
