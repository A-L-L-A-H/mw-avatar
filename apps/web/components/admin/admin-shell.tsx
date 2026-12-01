'use client'

import Link from 'next/link'
import { useCallback, useEffect, useState } from 'react'
import { ArrowLeft, LogIn, LogOut, RefreshCw, ShieldAlert, ShieldCheck } from 'lucide-react'
import { AvatarMetricCell, AvatarSectionKicker } from '@avatar/ui'
import {
  signInWithGoogleAdmin,
  signOutAdmin,
  subscribeAdminAuth,
  verifyAdminRole,
} from '@/lib/adapters/firebase/client'
import {
  type AdminActor,
  type AdminProfile,
  type AdminProfileUpsertInput,
  type Inquiry,
  type InquiryNote,
  type InquiryNoteKind,
  type Project,
  type ProjectActivity,
  type ProjectCreateInput,
  type ProjectTask,
  type ProjectTaskCreateInput,
  type ProjectTaskUpdateInput,
  type ProjectUpdateInput,
} from '@avatar/db'
import { getOperationsProvider } from '@/lib/repositories/provider'
import { localizedPath, type Locale } from '@/lib/i18n'
import { InquiriesPanel } from '@/components/admin/inquiries-panel'
import { ProjectsPanel } from '@/components/admin/projects-panel'
import { TeamPanel } from '@/components/admin/team-panel'

type AdminTab = 'inquiries' | 'projects' | 'team'

export function AdminDashboard({ locale }: { locale: Locale }) {
  const [authState, setAuthState] = useState<'loading' | 'signed_out' | 'unauthorized' | 'authorized'>('loading')
  const [actor, setActor] = useState<AdminActor | null>(null)
  const [signedOutEmail, setSignedOutEmail] = useState<string | null>(null)
  const [authError, setAuthError] = useState<string | null>(null)

  const [tab, setTab] = useState<AdminTab>('inquiries')
  const [inquiries, setInquiries] = useState<Inquiry[]>([])
  const [selectedInquiryId, setSelectedInquiryId] = useState<string | null>(null)
  const [inquiryNotes, setInquiryNotes] = useState<InquiryNote[]>([])
  const [notesLoading, setNotesLoading] = useState(false)

  const [projects, setProjects] = useState<Project[]>([])
  const [selectedProjectId, setSelectedProjectId] = useState<string | null>(null)
  const [projectTasks, setProjectTasks] = useState<ProjectTask[]>([])
  const [projectActivity, setProjectActivity] = useState<ProjectActivity[]>([])
  const [projectDetailLoading, setProjectDetailLoading] = useState(false)
  const [admins, setAdmins] = useState<AdminProfile[]>([])

  const [loadingData, setLoadingData] = useState(false)
  const [bannerError, setBannerError] = useState<string | null>(null)
  const [bannerNotice, setBannerNotice] = useState<string | null>(null)

  const provider = getOperationsProvider()

  useEffect(() => {
    const unsubscribe = subscribeAdminAuth((user) => {
      if (!user) {
        setActor(null)
        setSignedOutEmail(null)
        setAuthState('signed_out')
        return
      }
      setAuthState('loading')
      void verifyAdminRole(user)
        .then((res) => {
          if (res.isAdmin && res.role) {
            setActor({
              uid: user.uid,
              email: user.email || '',
              displayName: user.displayName || user.email || 'AVATAR Admin',
              role: res.role,
            })
            setAuthState('authorized')
          } else {
            setActor(null)
            setSignedOutEmail(user.email || user.uid)
            setAuthState('unauthorized')
          }
        })
        .catch(() => {
          setActor(null)
          setSignedOutEmail(user.email || user.uid)
          setAuthState('unauthorized')
        })
    })
    return unsubscribe
  }, [])

  const refreshWorkspace = useCallback(async () => {
    if (authState !== 'authorized') return
    setLoadingData(true)
    setBannerError(null)
    try {
      const [inqList, prjList, adminList] = await Promise.all([
        provider.inquiries.listInquiries(),
        provider.projects.listProjects(),
        actor?.role === 'owner' ? provider.admins.listAdmins().catch(() => []) : Promise.resolve([]),
      ])
      setInquiries(inqList)
      setProjects(prjList)
      setAdmins(adminList)
      setSelectedInquiryId((prev) => (prev && inqList.some((i) => i.id === prev) ? prev : inqList[0]?.id ?? null))
      setSelectedProjectId((prev) => (prev && prjList.some((p) => p.id === prev) ? prev : prjList[0]?.id ?? null))
    } catch (err) {
      setBannerError(err instanceof Error ? err.message : 'Failed to load workspace data.')
    } finally {
      setLoadingData(false)
    }
  }, [authState, actor?.role, provider])

  useEffect(() => {
    if (authState === 'authorized') {
      void refreshWorkspace()
    }
  }, [authState, refreshWorkspace])

  useEffect(() => {
    if (authState !== 'authorized' || !selectedInquiryId) {
      setInquiryNotes([])
      return
    }
    setNotesLoading(true)
    void provider.inquiries
      .listInquiryNotes(selectedInquiryId)
      .then((list) => setInquiryNotes(list))
      .catch((err) => setBannerError(err instanceof Error ? err.message : 'Failed to load notes.'))
      .finally(() => setNotesLoading(false))
  }, [authState, selectedInquiryId, provider])

  useEffect(() => {
    if (authState !== 'authorized' || !selectedProjectId) {
      setProjectTasks([])
      setProjectActivity([])
      return
    }
    setProjectDetailLoading(true)
    void Promise.all([
      provider.projects.listProjectTasks(selectedProjectId),
      provider.projects.listProjectActivity(selectedProjectId),
    ])
      .then(([tasks, act]) => {
        setProjectTasks(tasks)
        setProjectActivity(act)
      })
      .catch((err) => setBannerError(err instanceof Error ? err.message : 'Failed to load project detail.'))
      .finally(() => setProjectDetailLoading(false))
  }, [authState, selectedProjectId, provider])

  async function handleSignIn() {
    setAuthError(null)
    try {
      await signInWithGoogleAdmin()
    } catch (err) {
      setAuthError(
        err instanceof Error
          ? err.message
          : locale === 'id'
            ? 'Gagal masuk dengan Google.'
            : 'Google sign-in failed.',
      )
    }
  }

  async function handleSignOut() {
    await signOutAdmin()
    setInquiries([])
    setProjects([])
    setAdmins([])
    setInquiryNotes([])
    setProjectTasks([])
    setProjectActivity([])
  }

  if (authState === 'loading') {
    return (
      <main id="main-content" className="admin-gate section-pad">
        <div className="admin-gate-card">
          <span className="mono-label">AVATAR · OPERATIONS AUTH</span>
          <h1>{locale === 'id' ? 'Memverifikasi sesi admin...' : 'Verifying admin session...'}</h1>
          <p>{locale === 'id' ? 'Memeriksa kredensial dan izin peran di Firebase.' : 'Checking credentials and role permissions.'}</p>
        </div>
      </main>
    )
  }

  if (authState === 'signed_out') {
    return (
      <main id="main-content" className="admin-gate section-pad">
        <div className="admin-gate-card">
          <AvatarSectionKicker
            left={locale === 'id' ? 'AVATAR · OPERASIONAL INTERNAL' : 'AVATAR · INTERNAL OPERATIONS'}
            right={`PROVIDER: ${provider.providerName.toUpperCase()}`}
          />
          <h1>
            {locale === 'id' ? (
              <>
                Masuk ke <span className="split-highlight">Admin</span>.
              </>
            ) : (
              <>
                Sign in to <span className="split-highlight">Admin</span>.
              </>
            )}
          </h1>
          <p>
            {locale === 'id'
              ? 'Konsol internal untuk mengelola inquiry masuk, catatan privat, dan progres proyek AVATAR. Akses dibatasi hanya untuk akun admin terverifikasi.'
              : 'Internal console for triaging incoming inquiries, private follow-up notes, and AVATAR project delivery. Restricted to verified admin accounts.'}
          </p>
          {authError ? (
            <p className="admin-alert" role="alert">
              {authError}
            </p>
          ) : null}
          <div className="admin-gate-actions">
            <button type="button" className="button button-dark" onClick={() => void handleSignIn()}>
              <LogIn size={16} />
              {locale === 'id' ? 'Masuk dengan Google' : 'Sign in with Google'}
            </button>
            <Link className="text-link" href={localizedPath(locale, 'about#admin-onboarding')}>
              {locale === 'id' ? 'Panduan onboarding admin' : 'Admin onboarding guide'}
            </Link>
            <Link className="text-link" href={localizedPath(locale)}>
              <ArrowLeft size={14} />
              {locale === 'id' ? 'Kembali ke situs publik' : 'Return to public site'}
            </Link>
          </div>
          <div className="admin-gate-foot">
            <span>{locale === 'id' ? 'AKSES: OWNER / ADMIN SAJA' : 'RBAC: OWNER / ADMIN ONLY'}</span>
            <span>{locale === 'id' ? 'TANPA AKSES BACA PUBLIK' : 'NO PUBLIC READ ACCESS'}</span>
          </div>
        </div>
      </main>
    )
  }

  if (authState === 'unauthorized' || !actor) {
    return (
      <main id="main-content" className="admin-gate section-pad">
        <div className="admin-gate-card">
          <span className="mono-label">ACCESS RESTRICTED · RBAC</span>
          <h1 className="admin-gate-heading-icon">
            <ShieldAlert size={28} aria-hidden="true" />
            <span>{locale === 'id' ? 'Akun belum terdaftar sebagai admin.' : 'Account is not authorized.'}</span>
          </h1>
          <p>
            {locale === 'id'
              ? `Akun ${signedOutEmail ?? ''} terautentikasi tetapi belum memiliki peran admin aktif di AVATAR.`
              : `Account ${signedOutEmail ?? ''} is signed in, but does not hold an active AVATAR admin role.`}
          </p>
          <div className="admin-gate-actions">
            <button type="button" className="button button-dark" onClick={() => void handleSignOut()}>
              <LogOut size={16} />
              {locale === 'id' ? 'Keluar & ganti akun' : 'Sign out & switch account'}
            </button>
            <Link className="text-link" href={localizedPath(locale, 'about#admin-onboarding')}>
              {locale === 'id' ? 'Baca panduan akses RBAC' : 'Read RBAC onboarding guide'}
            </Link>
            <Link className="text-link" href={localizedPath(locale)}>
              <ArrowLeft size={14} />
              {locale === 'id' ? 'Kembali ke situs publik' : 'Back to public site'}
            </Link>
          </div>
        </div>
      </main>
    )
  }

  const openInquiriesCount = inquiries.filter((i) => i.status !== 'archived' && i.status !== 'rejected').length
  const newInquiriesCount = inquiries.filter((i) => i.status === 'new').length
  const activeProjectsCount = projects.filter((p) => p.status === 'active' || p.status === 'planning').length
  const urgentCount =
    inquiries.filter((i) => i.priority === 'urgent' && i.status !== 'archived').length +
    projects.filter((p) => p.priority === 'urgent' && p.status !== 'archived').length

  return (
    <main id="main-content" className="admin-shell">
      <header className="admin-topbar">
        <div className="admin-topbar-left">
          <span className="mono-label">AVATAR OPERATIONS</span>
          <h1>{locale === 'id' ? 'Konsol Inquiry & Proyek' : 'Inquiries & Projects Console'}</h1>
        </div>
        <div className="admin-topbar-right">
          <div className="admin-actor-meta">
            <ShieldCheck size={14} aria-hidden="true" />
            <span>{actor.email}</span>
            <span aria-hidden="true">·</span>
            <span>{actor.role.toUpperCase()}</span>
          </div>
          <button
            type="button"
            className="admin-btn"
            disabled={loadingData}
            onClick={() => void refreshWorkspace()}
          >
            <RefreshCw size={14} />
            {locale === 'id' ? 'Muat Ulang' : 'Refresh'}
          </button>
          <button type="button" className="admin-btn" onClick={() => void handleSignOut()}>
            <LogOut size={14} />
            {locale === 'id' ? 'Keluar' : 'Sign Out'}
          </button>
        </div>
      </header>

      <section className="admin-kpi-strip" aria-label="Operations summary">
        <AvatarMetricCell
          label={locale === 'id' ? 'INQUIRY AKTIF' : 'OPEN INQUIRIES'}
          value={openInquiriesCount}
          note={`${newInquiriesCount} ${locale === 'id' ? 'baru masuk' : 'new'}`}
        />
        <AvatarMetricCell
          label={locale === 'id' ? 'TOTAL INQUIRY' : 'TOTAL INQUIRIES'}
          value={inquiries.length}
          note={locale === 'id' ? 'termasuk arsip' : 'including archived'}
        />
        <AvatarMetricCell
          label={locale === 'id' ? 'PROYEK BERJALAN' : 'ACTIVE PROJECTS'}
          value={activeProjectsCount}
          note={`${projects.length} total`}
        />
        <AvatarMetricCell
          label={locale === 'id' ? 'PRIORITAS URGENT' : 'URGENT ITEMS'}
          value={urgentCount}
          note={`DB: ${provider.providerName.toUpperCase()}`}
        />
      </section>

      <nav className="admin-primary-tabs" aria-label="Admin sections">
        <button
          type="button"
          className={tab === 'inquiries' ? 'admin-primary-tab is-active' : 'admin-primary-tab'}
          onClick={() => setTab('inquiries')}
        >
          01. {locale === 'id' ? 'Inquiry Masuk' : 'Incoming Inquiries'} ({inquiries.length})
        </button>
        <button
          type="button"
          className={tab === 'projects' ? 'admin-primary-tab is-active' : 'admin-primary-tab'}
          onClick={() => setTab('projects')}
        >
          02. {locale === 'id' ? 'Manajemen Proyek' : 'Project Management'} ({projects.length})
        </button>
        {actor.role === 'owner' ? (
          <button
            type="button"
            className={tab === 'team' ? 'admin-primary-tab is-active' : 'admin-primary-tab'}
            onClick={() => setTab('team')}
          >
            03. {locale === 'id' ? 'Tim & Akses RBAC' : 'Team & RBAC'} ({admins.length})
          </button>
        ) : null}
      </nav>

      {bannerError ? (
        <div className="admin-banner admin-banner-error" role="alert">
          <span>{bannerError}</span>
          <button type="button" onClick={() => setBannerError(null)}>
            Dismiss
          </button>
        </div>
      ) : null}

      {bannerNotice ? (
        <div className="admin-banner admin-banner-notice" role="status">
          <span>{bannerNotice}</span>
          <button type="button" onClick={() => setBannerNotice(null)}>
            Dismiss
          </button>
        </div>
      ) : null}

      {tab === 'inquiries' ? (
        <InquiriesPanel
          locale={locale}
          actor={actor}
          inquiries={inquiries}
          selectedId={selectedInquiryId}
          notes={inquiryNotes}
          notesLoading={notesLoading}
          onSelect={(id) => setSelectedInquiryId(id)}
          onUpdate={async (id, patch) => {
            setBannerError(null)
            await provider.inquiries.updateInquiry(id, patch)
            setInquiries((prev) =>
              prev.map((item) =>
                item.id === id ? { ...item, ...patch, updatedAt: new Date().toISOString() } : item,
              ),
            )
            setBannerNotice(locale === 'id' ? 'Status inquiry diperbarui.' : 'Inquiry updated.')
          }}
          onArchive={async (id) => {
            setBannerError(null)
            await provider.inquiries.archiveInquiry(id)
            setInquiries((prev) =>
              prev.map((item) =>
                item.id === id
                  ? { ...item, status: 'archived', updatedAt: new Date().toISOString() }
                  : item,
              ),
            )
            setBannerNotice(locale === 'id' ? 'Inquiry diarsipkan.' : 'Inquiry archived.')
          }}
          onAddNote={async (inquiryId, kind: InquiryNoteKind, content, dueDate) => {
            setBannerError(null)
            const created = await provider.inquiries.addInquiryNote(
              inquiryId,
              { kind, content, dueDate },
              actor,
            )
            setInquiryNotes((prev) => [created, ...prev])
          }}
          onToggleNote={async (inquiryId, noteId, completed) => {
            setBannerError(null)
            await provider.inquiries.toggleInquiryNoteComplete(inquiryId, noteId, completed)
            setInquiryNotes((prev) =>
              prev.map((n) => (n.id === noteId ? { ...n, completed } : n)),
            )
          }}
          onDeleteNote={async (inquiryId, noteId) => {
            setBannerError(null)
            await provider.inquiries.deleteInquiryNote(inquiryId, noteId)
            setInquiryNotes((prev) => prev.filter((n) => n.id !== noteId))
          }}
          onConvertToProject={async (inquiry) => {
            setBannerError(null)
            const result = await provider.inquiries.convertToProjectAtomically(inquiry, actor)
            const created = result.project
            setProjects((prev) =>
              prev.some((p) => p.id === created.id) ? prev : [created, ...prev],
            )
            setInquiries((prev) =>
              prev.map((item) => (item.id === inquiry.id ? { ...item, status: 'accepted' } : item)),
            )
            setSelectedProjectId(created.id)
            setTab('projects')
            setBannerNotice(
              result.alreadyConverted
                ? locale === 'id'
                  ? `Inquiry ${inquiry.referenceCode} sudah terhubung ke proyek ${created.code} (idempoten).`
                  : `Inquiry ${inquiry.referenceCode} was already converted to project ${created.code}.`
                : locale === 'id'
                  ? `Proyek ${created.code} dibuat secara atomik dari inquiry ${inquiry.referenceCode}.`
                  : `Project ${created.code} created atomically from inquiry ${inquiry.referenceCode}.`,
            )
          }}
        />
      ) : tab === 'projects' ? (
        <ProjectsPanel
          locale={locale}
          projects={projects}
          selectedId={selectedProjectId}
          tasks={projectTasks}
          activity={projectActivity}
          detailLoading={projectDetailLoading}
          onSelect={(id) => setSelectedProjectId(id)}
          onCreateProject={async (input: ProjectCreateInput) => {
            setBannerError(null)
            const created = await provider.projects.createProject(input, actor)
            setProjects((prev) => [created, ...prev])
            setSelectedProjectId(created.id)
            setBannerNotice(
              locale === 'id' ? `Proyek ${created.code} berhasil dibuat.` : `Project ${created.code} created.`,
            )
          }}
          onUpdateProject={async (projectId: string, patch: ProjectUpdateInput) => {
            setBannerError(null)
            await provider.projects.updateProject(projectId, patch)
            setProjects((prev) =>
              prev.map((p) =>
                p.id === projectId ? { ...p, ...patch, updatedAt: new Date().toISOString() } : p,
              ),
            )
          }}
          onCreateTask={async (projectId: string, input: ProjectTaskCreateInput) => {
            setBannerError(null)
            const created = await provider.projects.createProjectTask(projectId, input, actor)
            setProjectTasks((prev) => [...prev, created])
          }}
          onUpdateTask={async (projectId: string, taskId: string, patch: ProjectTaskUpdateInput) => {
            setBannerError(null)
            await provider.projects.updateProjectTask(projectId, taskId, patch)
            setProjectTasks((prev) =>
              prev.map((t) =>
                t.id === taskId ? { ...t, ...patch, updatedAt: new Date().toISOString() } : t,
              ),
            )
          }}
          onDeleteTask={async (projectId: string, taskId: string) => {
            setBannerError(null)
            await provider.projects.deleteProjectTask(projectId, taskId)
            setProjectTasks((prev) => prev.filter((t) => t.id !== taskId))
          }}
          onAddActivity={async (projectId: string, message: string) => {
            setBannerError(null)
            const entry = await provider.projects.addProjectActivity(projectId, message, actor)
            setProjectActivity((prev) => [entry, ...prev])
          }}
        />
      ) : (
        <TeamPanel
          locale={locale}
          actor={actor}
          admins={admins}
          loading={loadingData}
          onUpsertAdmin={async (input: AdminProfileUpsertInput) => {
            setBannerError(null)
            const saved = await provider.admins.upsertAdmin(input, actor)
            setAdmins((prev) => {
              const exists = prev.some((item) => item.uid === saved.uid)
              return exists
                ? prev.map((item) => (item.uid === saved.uid ? saved : item))
                : [saved, ...prev]
            })
            setBannerNotice(
              locale === 'id'
                ? `Akun admin ${saved.email} berhasil disimpan.`
                : `Admin account ${saved.email} saved.`,
            )
          }}
          onToggleActive={async (uid: string, active: boolean) => {
            setBannerError(null)
            await provider.admins.setAdminActive(uid, active, actor)
            setAdmins((prev) =>
              prev.map((item) =>
                item.uid === uid
                  ? { ...item, active, updatedAt: new Date().toISOString() }
                  : item,
              ),
            )
            setBannerNotice(
              locale === 'id'
                ? active
                  ? 'Akses admin diaktifkan kembali.'
                  : 'Akses admin dinonaktifkan.'
                : active
                  ? 'Admin access re-activated.'
                  : 'Admin access deactivated.',
            )
          }}
        />
      )}
    </main>
  )
}
