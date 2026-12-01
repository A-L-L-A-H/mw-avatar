'use client'

import { useState } from 'react'
import { Archive, ArrowUpRight, CheckSquare, FolderPlus, Plus, Search, Square, Trash2 } from 'lucide-react'
import { AvatarEmptyState, AvatarStatusLabel, type StatusTone } from '@avatar/ui'
import {
  filterInquiries,
  INQUIRY_CATEGORIES,
  INQUIRY_CATEGORY_LABELS,
  INQUIRY_STATUS_LABELS,
  INQUIRY_STATUSES,
  PRIORITIES,
  type AdminActor,
  type Inquiry,
  type InquiryCategory,
  type InquiryNote,
  type InquiryNoteKind,
  type InquiryStatus,
  type Priority,
} from '@avatar/db'

interface InquiriesPanelProps {
  locale: 'en' | 'id'
  actor: AdminActor
  inquiries: Inquiry[]
  selectedId: string | null
  notes: InquiryNote[]
  notesLoading: boolean
  onSelect: (id: string) => void
  onUpdate: (id: string, patch: Partial<Pick<Inquiry, 'status' | 'priority' | 'assignedTo'>>) => Promise<void>
  onArchive: (id: string) => Promise<void>
  onAddNote: (inquiryId: string, kind: InquiryNoteKind, content: string, dueDate: string) => Promise<void>
  onToggleNote: (inquiryId: string, noteId: string, completed: boolean) => Promise<void>
  onDeleteNote: (inquiryId: string, noteId: string) => Promise<void>
  onConvertToProject: (inquiry: Inquiry) => Promise<void>
}

function statusTone(status: InquiryStatus): StatusTone {
  if (status === 'accepted') return 'ok'
  if (status === 'new' || status === 'proposal_sent') return 'accent'
  if (status === 'in_discussion' || status === 'qualified' || status === 'reviewing') return 'warn'
  if (status === 'rejected') return 'alert'
  return 'neutral'
}

function priorityTone(priority: Priority): StatusTone {
  if (priority === 'urgent') return 'alert'
  if (priority === 'high') return 'warn'
  return 'neutral'
}

export function InquiriesPanel({
  locale,
  inquiries,
  selectedId,
  notes,
  notesLoading,
  onSelect,
  onUpdate,
  onArchive,
  onAddNote,
  onToggleNote,
  onDeleteNote,
  onConvertToProject,
}: InquiriesPanelProps) {
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState<InquiryStatus | 'all' | 'open'>('open')
  const [categoryFilter, setCategoryFilter] = useState<InquiryCategory | 'all'>('all')
  const [priorityFilter, setPriorityFilter] = useState<Priority | 'all'>('all')
  const [assigneeDraft, setAssigneeDraft] = useState('')
  const [noteKind, setNoteKind] = useState<InquiryNoteKind>('internal_note')
  const [noteText, setNoteText] = useState('')
  const [noteDueDate, setNoteDueDate] = useState('')
  const [busy, setBusy] = useState(false)

  const filtered = filterInquiries(inquiries, {
    search,
    status: statusFilter,
    category: categoryFilter,
    priority: priorityFilter,
  })
  const selected = inquiries.find((item) => item.id === selectedId) ?? filtered[0] ?? null

  async function handleSaveAssignee(inquiry: Inquiry) {
    setBusy(true)
    try {
      await onUpdate(inquiry.id, { assignedTo: assigneeDraft.trim() })
    } finally {
      setBusy(false)
    }
  }

  async function handleNoteSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!selected || !noteText.trim()) return
    setBusy(true)
    try {
      await onAddNote(selected.id, noteKind, noteText.trim(), noteDueDate)
      setNoteText('')
      setNoteDueDate('')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="admin-workspace-grid">
      <section className="admin-list-pane" aria-label={locale === 'id' ? 'Daftar inquiry' : 'Inquiries list'}>
        <div className="admin-toolbar">
          <label className="admin-search">
            <Search size={14} aria-hidden="true" />
            <input
              type="search"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={
                locale === 'id'
                  ? 'Cari kode, nama, organisasi, topik...'
                  : 'Search reference, name, org, topic...'
              }
              aria-label={locale === 'id' ? 'Cari inquiry' : 'Search inquiries'}
            />
          </label>
          <select
            value={categoryFilter}
            onChange={(e) => setCategoryFilter(e.target.value as InquiryCategory | 'all')}
            aria-label="Filter category"
          >
            <option value="all">{locale === 'id' ? 'Semua kategori' : 'All categories'}</option>
            {INQUIRY_CATEGORIES.map((cat) => (
              <option key={cat} value={cat}>
                {INQUIRY_CATEGORY_LABELS[cat]}
              </option>
            ))}
          </select>
          <select
            value={priorityFilter}
            onChange={(e) => setPriorityFilter(e.target.value as Priority | 'all')}
            aria-label="Filter priority"
          >
            <option value="all">{locale === 'id' ? 'Semua prioritas' : 'All priorities'}</option>
            {PRIORITIES.map((p) => (
              <option key={p} value={p}>
                {p.toUpperCase()}
              </option>
            ))}
          </select>
        </div>

        <div className="admin-status-tabs" role="tablist" aria-label="Inquiry status filters">
          {(['open', 'all', ...INQUIRY_STATUSES] as const).map((status) => (
            <button
              key={status}
              type="button"
              role="tab"
              aria-selected={statusFilter === status}
              className={statusFilter === status ? 'admin-tab is-active' : 'admin-tab'}
              onClick={() => setStatusFilter(status)}
            >
              {status === 'open'
                ? locale === 'id'
                  ? 'Aktif'
                  : 'Open'
                : status === 'all'
                  ? locale === 'id'
                    ? 'Semua'
                    : 'All'
                  : INQUIRY_STATUS_LABELS[status]}
            </button>
          ))}
        </div>

        {filtered.length === 0 ? (
          <AvatarEmptyState
            kicker="INQUIRY LEDGER / EMPTY"
            title={locale === 'id' ? 'Belum ada inquiry di filter ini.' : 'No inquiries match this filter.'}
            description={
              locale === 'id'
                ? 'Semua pengajuan dari formulir kontak publik akan langsung masuk ke daftar ini.'
                : 'Submissions from the public Contact & Project Inquiry form will appear here automatically.'
            }
          />
        ) : (
          <div className="admin-table-wrap">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>Ref</th>
                  <th>{locale === 'id' ? 'Pengirim' : 'Sender'}</th>
                  <th>{locale === 'id' ? 'Kategori' : 'Category'}</th>
                  <th>Status</th>
                  <th>{locale === 'id' ? 'Prioritas' : 'Priority'}</th>
                  <th>{locale === 'id' ? 'Tanggal' : 'Date'}</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map((item) => {
                  const isSelected = selected?.id === item.id
                  return (
                    <tr
                      key={item.id}
                      tabIndex={0}
                      aria-selected={isSelected}
                      className={isSelected ? 'is-selected' : undefined}
                      onClick={() => {
                        onSelect(item.id)
                        setAssigneeDraft(item.assignedTo)
                      }}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter' || e.key === ' ') {
                          e.preventDefault()
                          onSelect(item.id)
                          setAssigneeDraft(item.assignedTo)
                        }
                      }}
                    >
                      <td className="admin-mono">{item.referenceCode}</td>
                      <td>
                        <div className="admin-cell-primary">{item.name}</div>
                        <div className="admin-cell-sub">
                          {item.organization ? `${item.organization} · ` : ''}
                          {item.topic}
                        </div>
                      </td>
                      <td className="admin-mono">{INQUIRY_CATEGORY_LABELS[item.category]}</td>
                      <td>
                        <AvatarStatusLabel
                          label={INQUIRY_STATUS_LABELS[item.status]}
                          tone={statusTone(item.status)}
                        />
                      </td>
                      <td>
                        <AvatarStatusLabel
                          label={item.priority.toUpperCase()}
                          tone={priorityTone(item.priority)}
                        />
                      </td>
                      <td className="admin-mono">{item.createdAt.slice(0, 10)}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <aside className="admin-detail-pane" aria-label={locale === 'id' ? 'Detail inquiry' : 'Inquiry detail'}>
        {!selected ? (
          <AvatarEmptyState
            kicker="DETAIL INSPECTOR"
            title={locale === 'id' ? 'Pilih satu inquiry.' : 'Select an inquiry.'}
            description={
              locale === 'id'
                ? 'Klik baris di sebelah kiri untuk ubah status, assign PIC, tulis catatan internal, atau konversi jadi proyek.'
                : 'Select any row to update workflow status, assign an owner, log internal notes, or convert into a tracked project.'
            }
          />
        ) : (
          <div className="admin-detail-body">
            <div className="admin-detail-head">
              <div>
                <span className="mono-label">
                  {selected.referenceCode} · {INQUIRY_CATEGORY_LABELS[selected.category]} · {selected.locale.toUpperCase()}
                </span>
                <h2>{selected.name}</h2>
                <p className="admin-detail-sub">
                  <a href={`mailto:${selected.email}`}>
                    {selected.email} <ArrowUpRight size={13} />
                  </a>
                  {selected.organization ? ` · ${selected.organization}` : ''}
                </p>
              </div>
              <div className="admin-detail-actions">
                <button
                  type="button"
                  className="admin-btn admin-btn-accent"
                  disabled={busy}
                  onClick={() => void onConvertToProject(selected)}
                >
                  <FolderPlus size={14} />
                  {locale === 'id' ? 'Jadikan Proyek' : 'Convert to Project'}
                </button>
                {selected.status !== 'archived' && (
                  <button
                    type="button"
                    className="admin-btn"
                    disabled={busy}
                    onClick={() => void onArchive(selected.id)}
                  >
                    <Archive size={14} />
                    {locale === 'id' ? 'Arsipkan' : 'Archive'}
                  </button>
                )}
              </div>
            </div>

            <div className="admin-meta-grid">
              <div>
                <span className="mono-label">Topic</span>
                <p>{selected.topic}</p>
              </div>
              <div>
                <span className="mono-label">{locale === 'id' ? 'Ruang Lingkup' : 'Project Scope'}</span>
                <p>{selected.projectScope || '—'}</p>
              </div>
              <div>
                <span className="mono-label">{locale === 'id' ? 'Estimasi Budget' : 'Budget'}</span>
                <p>{selected.budgetRange || '—'}</p>
              </div>
              <div>
                <span className="mono-label">Timeline</span>
                <p>{selected.timeline || '—'}</p>
              </div>
            </div>

            <div className="admin-message-box">
              <span className="mono-label">{locale === 'id' ? 'PESAN MASUK' : 'SUBMITTED BRIEF'}</span>
              <p>{selected.message}</p>
            </div>

            <div className="admin-controls-grid">
              <label>
                <span>Workflow Status</span>
                <select
                  value={selected.status}
                  onChange={(e) => void onUpdate(selected.id, { status: e.target.value as InquiryStatus })}
                >
                  {INQUIRY_STATUSES.map((st) => (
                    <option key={st} value={st}>
                      {INQUIRY_STATUS_LABELS[st]}
                    </option>
                  ))}
                </select>
              </label>

              <label>
                <span>Priority</span>
                <select
                  value={selected.priority}
                  onChange={(e) => void onUpdate(selected.id, { priority: e.target.value as Priority })}
                >
                  {PRIORITIES.map((p) => (
                    <option key={p} value={p}>
                      {p.toUpperCase()}
                    </option>
                  ))}
                </select>
              </label>

              <label className="admin-assignee-field">
                <span>{locale === 'id' ? 'Penanggung Jawab' : 'Assigned Owner'}</span>
                <div className="admin-inline-input">
                  <input
                    value={assigneeDraft}
                    onChange={(e) => setAssigneeDraft(e.target.value)}
                    placeholder={selected.assignedTo || 'Unassigned'}
                  />
                  <button
                    type="button"
                    className="admin-btn"
                    disabled={busy}
                    onClick={() => void handleSaveAssignee(selected)}
                  >
                    {locale === 'id' ? 'Simpan' : 'Assign'}
                  </button>
                </div>
              </label>
            </div>

            <div className="admin-notes-section">
              <div className="admin-notes-head">
                <span className="mono-label">
                  {locale === 'id'
                    ? 'CATATAN INTERNAL & FOLLOW-UP (PRIVAT)'
                    : 'INTERNAL NOTES & FOLLOW-UPS (PRIVATE)'}
                </span>
                <span className="admin-mono">{notes.length}</span>
              </div>

              <form className="admin-note-form" onSubmit={(e) => void handleNoteSubmit(e)}>
                <div className="admin-note-form-row">
                  <select
                    value={noteKind}
                    onChange={(e) => setNoteKind(e.target.value as InquiryNoteKind)}
                    aria-label="Note type"
                  >
                    <option value="internal_note">Internal Note</option>
                    <option value="follow_up">Follow-Up</option>
                    <option value="status_change">Status Log</option>
                  </select>
                  <input
                    type="date"
                    value={noteDueDate}
                    onChange={(e) => setNoteDueDate(e.target.value)}
                    aria-label="Follow-up due date"
                  />
                </div>
                <textarea
                  rows={2}
                  value={noteText}
                  onChange={(e) => setNoteText(e.target.value)}
                  placeholder={
                    locale === 'id'
                      ? 'Catatan internal tim atau jadwal follow-up (tidak pernah tampil ke publik)...'
                      : 'Private team note or follow-up item (never exposed publicly)...'
                  }
                  required
                />
                <button type="submit" className="admin-btn admin-btn-dark" disabled={busy}>
                  <Plus size={14} />
                  {locale === 'id' ? 'Tambah Catatan' : 'Add Internal Note'}
                </button>
              </form>

              {notesLoading ? (
                <p className="admin-muted-line">{locale === 'id' ? 'Memuat catatan...' : 'Loading notes...'}</p>
              ) : notes.length === 0 ? (
                <p className="admin-muted-line">
                  {locale === 'id' ? 'Belum ada catatan internal.' : 'No internal notes recorded yet.'}
                </p>
              ) : (
                <ul className="admin-note-list">
                  {notes.map((note) => (
                    <li key={note.id} className={note.completed ? 'is-completed' : undefined}>
                      <div className="admin-note-meta">
                        <span className="admin-mono">
                          {note.kind.replace('_', ' ').toUpperCase()} · {note.authorEmail}
                          {note.dueDate ? ` · DUE ${note.dueDate}` : ''}
                        </span>
                        <div className="admin-note-actions">
                          {note.kind === 'follow_up' && (
                            <button
                              type="button"
                              className="admin-icon-btn"
                              aria-label={note.completed ? 'Mark follow-up open' : 'Mark follow-up complete'}
                              onClick={() => void onToggleNote(selected.id, note.id, !note.completed)}
                            >
                              {note.completed ? <CheckSquare size={14} /> : <Square size={14} />}
                            </button>
                          )}
                          <button
                            type="button"
                            className="admin-icon-btn"
                            aria-label="Delete internal note"
                            onClick={() => void onDeleteNote(selected.id, note.id)}
                          >
                            <Trash2 size={14} />
                          </button>
                        </div>
                      </div>
                      <p>{note.content}</p>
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
