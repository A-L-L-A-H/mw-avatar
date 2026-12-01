export const INQUIRY_CATEGORIES = [
  'contact',
  'project_proposal',
  'collaboration',
  'partnership',
  'general',
] as const
export type InquiryCategory = (typeof INQUIRY_CATEGORIES)[number]

export const INQUIRY_STATUSES = [
  'new',
  'reviewing',
  'qualified',
  'in_discussion',
  'proposal_sent',
  'accepted',
  'rejected',
  'archived',
] as const
export type InquiryStatus = (typeof INQUIRY_STATUSES)[number]

export const PRIORITIES = ['low', 'medium', 'high', 'urgent'] as const
export type Priority = (typeof PRIORITIES)[number]

export const NOTE_KINDS = ['internal_note', 'follow_up', 'status_change'] as const
export type InquiryNoteKind = (typeof NOTE_KINDS)[number]

export const PROJECT_DISCIPLINES = [
  'connect',
  'host',
  'build',
  'run',
  'radar',
  'e-isp',
  'calo',
  'mixed',
] as const
export type ProjectDiscipline = (typeof PROJECT_DISCIPLINES)[number]

export const PROJECT_STATUSES = [
  'planning',
  'active',
  'on_hold',
  'completed',
  'archived',
] as const
export type ProjectStatus = (typeof PROJECT_STATUSES)[number]

export const TASK_KINDS = ['task', 'milestone'] as const
export type TaskKind = (typeof TASK_KINDS)[number]

export const TASK_STATUSES = [
  'todo',
  'in_progress',
  'review',
  'done',
  'blocked',
] as const
export type TaskStatus = (typeof TASK_STATUSES)[number]

export const PUBLIC_INQUIRY_STATUS_LABELS = [
  'Received',
  'Under Review',
  'Proposal Sent',
  'Active Project',
  'Archived',
] as const
export type InquiryPublicStatusLabel = (typeof PUBLIC_INQUIRY_STATUS_LABELS)[number]

export const BOOTSTRAPPED_OWNER_EMAIL = 'mohammedrezzafahlevi@gmail.com'

export interface AdminActor {
  uid: string
  email: string
  displayName: string
  role: 'owner' | 'admin'
}

export interface AdminProfile {
  uid: string
  email: string
  displayName: string
  role: 'owner' | 'admin'
  active: boolean
  createdAt: string
  updatedAt: string
}

export interface AdminProfileUpsertInput {
  uid: string
  email: string
  displayName: string
  role: 'owner' | 'admin'
  active: boolean
}

export interface InquiryPublicStatus {
  lookupHash: string
  referenceCode: string
  statusLabel: InquiryPublicStatusLabel
  updatedAt: string
}

export interface InquiryConversionLock {
  inquiryId: string
  projectId: string
  projectCode: string
  convertedByUid: string
  createdAt: string
}

export interface ConvertInquiryResult {
  project: Project
  alreadyConverted: boolean
}

export interface Inquiry {
  id: string
  referenceCode: string
  name: string
  email: string
  organization: string
  category: InquiryCategory
  topic: string
  projectScope: string
  budgetRange: string
  timeline: string
  message: string
  locale: 'en' | 'id'
  status: InquiryStatus
  priority: Priority
  assignedTo: string
  createdAt: string
  updatedAt: string
}

export interface InquiryQueryFilter {
  search?: string
  status?: InquiryStatus | 'all' | 'open'
  category?: InquiryCategory | 'all'
  priority?: Priority | 'all'
}

export interface PublicInquiryPayload {
  name: string
  email: string
  organization?: string
  category: InquiryCategory
  topic: string
  projectScope?: string
  budgetRange?: string
  timeline?: string
  message: string
  locale: 'en' | 'id'
  website?: string // Honeypot field — must stay empty
}

export interface ValidatedPublicInquiry {
  id: string
  referenceCode: string
  name: string
  email: string
  organization: string
  category: InquiryCategory
  topic: string
  projectScope: string
  budgetRange: string
  timeline: string
  message: string
  locale: 'en' | 'id'
  status: 'new'
  priority: 'medium'
  assignedTo: ''
}

export interface InquiryUpdateInput {
  status?: InquiryStatus
  priority?: Priority
  assignedTo?: string
  category?: InquiryCategory
  topic?: string
  projectScope?: string
  budgetRange?: string
  timeline?: string
  organization?: string
}

export interface InquiryNote {
  id: string
  inquiryId: string
  kind: InquiryNoteKind
  content: string
  dueDate: string
  completed: boolean
  authorUid: string
  authorEmail: string
  createdAt: string
  updatedAt: string
}

export interface InquiryNoteCreateInput {
  kind: InquiryNoteKind
  content: string
  dueDate?: string
  completed?: boolean
}

export interface Project {
  id: string
  code: string
  title: string
  clientName: string
  summary: string
  discipline: ProjectDiscipline
  status: ProjectStatus
  priority: Priority
  ownerName: string
  ownerUid: string
  sourceInquiryId: string
  targetDate: string
  createdAt: string
  updatedAt: string
}

export interface ProjectCreateInput {
  title: string
  clientName: string
  summary?: string
  discipline: ProjectDiscipline
  status?: ProjectStatus
  priority?: Priority
  ownerName?: string
  sourceInquiryId?: string
  targetDate?: string
}

export interface ProjectUpdateInput {
  title?: string
  clientName?: string
  summary?: string
  discipline?: ProjectDiscipline
  status?: ProjectStatus
  priority?: Priority
  ownerName?: string
  sourceInquiryId?: string
  targetDate?: string
}

export interface ProjectTask {
  id: string
  projectId: string
  kind: TaskKind
  title: string
  description: string
  status: TaskStatus
  priority: Priority
  assignee: string
  dueDate: string
  ownerUid: string
  createdAt: string
  updatedAt: string
}

export interface ProjectTaskCreateInput {
  kind: TaskKind
  title: string
  description?: string
  status?: TaskStatus
  priority?: Priority
  assignee?: string
  dueDate?: string
}

export interface ProjectTaskUpdateInput {
  kind?: TaskKind
  title?: string
  description?: string
  status?: TaskStatus
  priority?: Priority
  assignee?: string
  dueDate?: string
}

export interface ProjectActivity {
  id: string
  projectId: string
  message: string
  authorUid: string
  authorEmail: string
  createdAt: string
}

export interface ProjectProgressSummary {
  total: number
  done: number
  inProgress: number
  blocked: number
  milestonesTotal: number
  milestonesDone: number
  overdue: number
  percent: number
}

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/
const SAFE_ID_RE = /^[a-zA-Z0-9_-]{1,128}$/

export function isValidEntityId(id: string): boolean {
  return SAFE_ID_RE.test(id)
}

export function cleanText(value: unknown, maxLength: number): string {
  if (typeof value !== 'string') return ''
  return value.replace(/\r\n/g, '\n').trim().slice(0, maxLength)
}

export function generateEntityId(prefix: string): string {
  const safePrefix = prefix.replace(/[^a-zA-Z0-9_-]/g, '').slice(0, 12) || 'rec'
  const ts = Date.now().toString(36)
  const rand = Math.random().toString(36).slice(2, 10)
  return `${safePrefix}_${ts}_${rand}`
}

export function generateReferenceCode(prefix = 'AVT'): string {
  const year = new Date().getUTCFullYear()
  const rand = Math.random().toString(36).toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 4).padEnd(4, 'X')
  return `${prefix}-${year}-${rand}`
}

export function generateProjectCode(): string {
  const rand = Math.random().toString(36).toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 4).padEnd(4, '0')
  return `PRJ-${rand}`
}

export function validatePublicInquiryInput(
  raw: Record<string, unknown>,
): { ok: true; data: ValidatedPublicInquiry } | { ok: false; error: string; field?: string } {
  const honeypot = cleanText(raw.website, 120)
  if (honeypot.length > 0) {
    return { ok: false, error: 'Invalid submission detected.' }
  }

  const name = cleanText(raw.name, 120)
  if (name.length < 2) {
    return { ok: false, field: 'name', error: 'Name must be at least 2 characters.' }
  }

  const email = cleanText(raw.email, 200).toLowerCase()
  if (email.length < 5 || !EMAIL_RE.test(email)) {
    return { ok: false, field: 'email', error: 'Provide a valid email address.' }
  }

  const categoryRaw = cleanText(raw.category, 40)
  const category: InquiryCategory = (INQUIRY_CATEGORIES as readonly string[]).includes(categoryRaw)
    ? (categoryRaw as InquiryCategory)
    : 'contact'

  const topic = cleanText(raw.topic, 120) || 'General'
  const organization = cleanText(raw.organization, 160)
  const projectScope = cleanText(raw.projectScope, 300)
  const budgetRange = cleanText(raw.budgetRange, 80)
  const timeline = cleanText(raw.timeline, 80)
  const message = cleanText(raw.message, 4000)
  if (message.length < 10) {
    return { ok: false, field: 'message', error: 'Message must be at least 10 characters so we have real context.' }
  }

  const locale: 'en' | 'id' = raw.locale === 'id' ? 'id' : 'en'

  return {
    ok: true,
    data: {
      id: generateEntityId('inq'),
      referenceCode: generateReferenceCode('AVT'),
      name,
      email,
      organization,
      category,
      topic,
      projectScope,
      budgetRange,
      timeline,
      message,
      locale,
      status: 'new',
      priority: 'medium',
      assignedTo: '',
    },
  }
}

export function validateProjectCreateInput(
  raw: ProjectCreateInput,
): { ok: true; data: Required<ProjectCreateInput> } | { ok: false; error: string } {
  const title = cleanText(raw.title, 160)
  if (title.length < 2) {
    return { ok: false, error: 'Project title must be at least 2 characters.' }
  }
  const clientName = cleanText(raw.clientName, 160)
  if (clientName.length < 1) {
    return { ok: false, error: 'Client or internal owner name is required.' }
  }
  const discipline: ProjectDiscipline = (PROJECT_DISCIPLINES as readonly string[]).includes(raw.discipline)
    ? raw.discipline
    : 'mixed'
  const status: ProjectStatus = raw.status && (PROJECT_STATUSES as readonly string[]).includes(raw.status)
    ? raw.status
    : 'planning'
  const priority: Priority = raw.priority && (PRIORITIES as readonly string[]).includes(raw.priority)
    ? raw.priority
    : 'medium'

  return {
    ok: true,
    data: {
      title,
      clientName,
      summary: cleanText(raw.summary, 2000),
      discipline,
      status,
      priority,
      ownerName: cleanText(raw.ownerName, 120),
      sourceInquiryId: cleanText(raw.sourceInquiryId, 128),
      targetDate: cleanText(raw.targetDate, 32),
    },
  }
}

export function validateTaskCreateInput(
  raw: ProjectTaskCreateInput,
): { ok: true; data: Required<ProjectTaskCreateInput> } | { ok: false; error: string } {
  const title = cleanText(raw.title, 200)
  if (title.length < 2) {
    return { ok: false, error: 'Task or milestone title must be at least 2 characters.' }
  }
  const kind: TaskKind = raw.kind === 'milestone' ? 'milestone' : 'task'
  const status: TaskStatus = raw.status && (TASK_STATUSES as readonly string[]).includes(raw.status)
    ? raw.status
    : 'todo'
  const priority: Priority = raw.priority && (PRIORITIES as readonly string[]).includes(raw.priority)
    ? raw.priority
    : 'medium'

  return {
    ok: true,
    data: {
      kind,
      title,
      description: cleanText(raw.description, 2000),
      status,
      priority,
      assignee: cleanText(raw.assignee, 120),
      dueDate: cleanText(raw.dueDate, 32),
    },
  }
}

export function computeProjectProgress(tasks: readonly ProjectTask[], todayIso?: string): ProjectProgressSummary {
  const today = (todayIso ?? new Date().toISOString()).slice(0, 10)
  let done = 0
  let inProgress = 0
  let blocked = 0
  let milestonesTotal = 0
  let milestonesDone = 0
  let overdue = 0

  for (const task of tasks) {
    if (task.kind === 'milestone') {
      milestonesTotal++
      if (task.status === 'done') milestonesDone++
    }
    if (task.status === 'done') {
      done++
    } else {
      if (task.status === 'in_progress' || task.status === 'review') inProgress++
      if (task.status === 'blocked') blocked++
      if (task.dueDate && task.dueDate.length >= 10 && task.dueDate.slice(0, 10) < today) {
        overdue++
      }
    }
  }

  const total = tasks.length
  const percent = total === 0 ? 0 : Math.round((done / total) * 100)
  return { total, done, inProgress, blocked, milestonesTotal, milestonesDone, overdue, percent }
}

export function filterInquiries(
  inquiries: readonly Inquiry[],
  opts: InquiryQueryFilter,
): Inquiry[] {
  const q = (opts.search ?? '').trim().toLowerCase()
  return inquiries.filter((item) => {
    if (opts.status && opts.status !== 'all') {
      if (opts.status === 'open') {
        if (item.status === 'archived' || item.status === 'rejected') return false
      } else if (item.status !== opts.status) {
        return false
      }
    }
    if (opts.category && opts.category !== 'all' && item.category !== opts.category) {
      return false
    }
    if (opts.priority && opts.priority !== 'all' && item.priority !== opts.priority) {
      return false
    }
    if (!q) return true
    const haystack = [
      item.referenceCode,
      item.name,
      item.email,
      item.organization,
      item.topic,
      item.projectScope,
      item.assignedTo,
      item.message,
    ]
      .join(' ')
      .toLowerCase()
    return haystack.includes(q)
  })
}

export function filterProjects(
  projects: readonly Project[],
  opts: {
    search?: string
    status?: ProjectStatus | 'all'
    discipline?: ProjectDiscipline | 'all'
  },
): Project[] {
  const q = (opts.search ?? '').trim().toLowerCase()
  return projects.filter((item) => {
    if (opts.status && opts.status !== 'all' && item.status !== opts.status) return false
    if (opts.discipline && opts.discipline !== 'all' && item.discipline !== opts.discipline) return false
    if (!q) return true
    const haystack = [item.code, item.title, item.clientName, item.ownerName, item.summary]
      .join(' ')
      .toLowerCase()
    return haystack.includes(q)
  })
}

export function mapTopicToDiscipline(topic: string): ProjectDiscipline {
  const lower = topic.toLowerCase()
  if (lower.includes('radar') || lower.includes('dns') || lower.includes('telemetry')) return 'radar'
  if (lower.includes('e-isp') || lower.includes('eisp') || lower.includes('billing') || lower.includes('qris') || lower.includes('isolir')) return 'e-isp'
  if (lower.includes('calo') || lower.includes('moe') || lower.includes('ai gateway') || lower.includes('llm')) return 'calo'
  if (lower.includes('connect') || lower.includes('mikrotik') || lower.includes('network')) return 'connect'
  if (lower.includes('host') || lower.includes('server') || lower.includes('vps')) return 'host'
  if (lower.includes('build') || lower.includes('software') || lower.includes('web')) return 'build'
  if (lower.includes('run') || lower.includes('support') || lower.includes('audit')) return 'run'
  return 'mixed'
}

export function mapInquiryStatusToPublicLabel(status: InquiryStatus): InquiryPublicStatusLabel {
  switch (status) {
    case 'new':
      return 'Received'
    case 'reviewing':
    case 'qualified':
    case 'in_discussion':
      return 'Under Review'
    case 'proposal_sent':
      return 'Proposal Sent'
    case 'accepted':
      return 'Active Project'
    case 'rejected':
    case 'archived':
      return 'Archived'
  }
}

const LOOKUP_HASH_RE = /^[a-f0-9]{64}$/

export function isValidLookupHash(hash: string): boolean {
  return LOOKUP_HASH_RE.test(hash)
}

export function generateLookupToken(byteLength = 16): string {
  const bytes = new Uint8Array(byteLength)
  if (typeof globalThis.crypto !== 'undefined' && typeof globalThis.crypto.getRandomValues === 'function') {
    globalThis.crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < byteLength; i++) {
      bytes[i] = Math.floor(Math.random() * 256)
    }
  }
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
}

export async function computeInquiryLookupHash(
  referenceCode: string,
  lookupToken: string,
): Promise<string> {
  const normalized = `${cleanText(referenceCode, 32).toUpperCase()}:${cleanText(lookupToken, 128)}`
  const encoded = new TextEncoder().encode(normalized)
  const digest = await globalThis.crypto.subtle.digest('SHA-256', encoded)
  return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('')
}

export function validateAdminProfileInput(
  raw: AdminProfileUpsertInput,
): { ok: true; data: AdminProfileUpsertInput } | { ok: false; error: string } {
  const uid = cleanText(raw.uid, 128)
  if (!isValidEntityId(uid)) {
    return { ok: false, error: 'Invalid admin uid.' }
  }
  const email = cleanText(raw.email, 200).toLowerCase()
  if (email.length < 5 || !EMAIL_RE.test(email)) {
    return { ok: false, error: 'Provide a valid admin email address.' }
  }
  const displayName = cleanText(raw.displayName, 120)
  if (displayName.length < 1) {
    return { ok: false, error: 'Admin display name is required.' }
  }
  const role: 'owner' | 'admin' = raw.role === 'owner' ? 'owner' : 'admin'
  const active = email === BOOTSTRAPPED_OWNER_EMAIL ? true : Boolean(raw.active)
  return {
    ok: true,
    data: {
      uid,
      email,
      displayName,
      role,
      active,
    },
  }
}

export function canDeactivateAdmin(targetEmail: string, active: boolean): boolean {
  if (active) return true
  return targetEmail.trim().toLowerCase() !== BOOTSTRAPPED_OWNER_EMAIL
}

export const INQUIRY_STATUS_LABELS: Record<InquiryStatus, string> = {
  new: 'New',
  reviewing: 'Reviewing',
  qualified: 'Qualified',
  in_discussion: 'In Discussion',
  proposal_sent: 'Proposal Sent',
  accepted: 'Accepted',
  rejected: 'Rejected',
  archived: 'Archived',
}

export const INQUIRY_CATEGORY_LABELS: Record<InquiryCategory, string> = {
  contact: 'Contact',
  project_proposal: 'Project Proposal',
  collaboration: 'Collaboration',
  partnership: 'Partnership',
  general: 'General',
}
