import {
  cleanText,
  INQUIRY_CATEGORIES,
  INQUIRY_STATUSES,
  NOTE_KINDS,
  PRIORITIES,
  PROJECT_DISCIPLINES,
  PROJECT_STATUSES,
  PUBLIC_INQUIRY_STATUS_LABELS,
  TASK_KINDS,
  TASK_STATUSES,
  type AdminActor,
  type AdminProfile,
  type Inquiry,
  type InquiryCategory,
  type InquiryNote,
  type InquiryNoteCreateInput,
  type InquiryNoteKind,
  type InquiryPublicStatus,
  type InquiryPublicStatusLabel,
  type InquiryStatus,
  type InquiryUpdateInput,
  type Priority,
  type Project,
  type ProjectActivity,
  type ProjectDiscipline,
  type ProjectStatus,
  type ProjectTask,
  type TaskKind,
  type TaskStatus,
  type ValidatedPublicInquiry,
} from '../../domain/operations'

export const FIRESTORE_COLLECTIONS = {
  admins: 'admins',
  inquiries: 'inquiries',
  inquiryNotes: 'notes',
  inquiryStatus: 'inquiry_status',
  inquiryConversionLocks: 'inquiry_conversion_locks',
  projects: 'projects',
  projectTasks: 'tasks',
  projectActivity: 'activity',
} as const

export function timestampToIso(value: unknown): string {
  if (
    value &&
    typeof value === 'object' &&
    'toDate' in value &&
    typeof (value as { toDate: () => Date }).toDate === 'function'
  ) {
    return (value as { toDate: () => Date }).toDate().toISOString()
  }
  if (value instanceof Date) {
    return value.toISOString()
  }
  if (typeof value === 'string' && value.length > 0) {
    return value
  }
  return new Date().toISOString()
}

function asEnum<T extends string>(
  value: unknown,
  allowed: readonly T[],
  fallback: T,
): T {
  return typeof value === 'string' && (allowed as readonly string[]).includes(value)
    ? (value as T)
    : fallback
}

/**
 * Maps a validated inquiry domain payload to the exact Firestore document shape
 * enforced by `firebase-blueprint.json` and `firestore.rules`.
 */
export function mapInquiryToFirestoreCreate<TTimestamp>(
  input: ValidatedPublicInquiry,
  timestampValue: TTimestamp,
): Record<string, string | TTimestamp> {
  return {
    referenceCode: cleanText(input.referenceCode, 32),
    name: cleanText(input.name, 120),
    email: cleanText(input.email, 200).toLowerCase(),
    organization: cleanText(input.organization, 160),
    category: asEnum<InquiryCategory>(input.category, INQUIRY_CATEGORIES, 'contact'),
    topic: cleanText(input.topic, 120) || 'General',
    projectScope: cleanText(input.projectScope, 300),
    budgetRange: cleanText(input.budgetRange, 80),
    timeline: cleanText(input.timeline, 80),
    message: cleanText(input.message, 4000),
    locale: input.locale === 'id' ? 'id' : 'en',
    status: 'new',
    priority: 'medium',
    assignedTo: '',
    createdAt: timestampValue,
    updatedAt: timestampValue,
  }
}

/**
 * Maps an admin inquiry patch to an allowlisted Firestore update document.
 * Immutable fields (`referenceCode`, `name`, `email`, `message`, `locale`, `createdAt`)
 * are intentionally excluded so security rules and audit trails stay intact.
 */
export function mapInquiryPatchToFirestoreUpdate<TTimestamp>(
  patch: InquiryUpdateInput,
  updatedAtValue: TTimestamp,
): Record<string, string | TTimestamp> {
  const safePatch: Record<string, string | TTimestamp> = {
    updatedAt: updatedAtValue,
  }
  if (patch.status !== undefined) {
    safePatch.status = asEnum<InquiryStatus>(patch.status, INQUIRY_STATUSES, 'new')
  }
  if (patch.priority !== undefined) {
    safePatch.priority = asEnum<Priority>(patch.priority, PRIORITIES, 'medium')
  }
  if (patch.assignedTo !== undefined) {
    safePatch.assignedTo = cleanText(patch.assignedTo, 160)
  }
  if (patch.category !== undefined) {
    safePatch.category = asEnum<InquiryCategory>(patch.category, INQUIRY_CATEGORIES, 'contact')
  }
  if (patch.topic !== undefined) {
    safePatch.topic = cleanText(patch.topic, 120) || 'General'
  }
  if (patch.projectScope !== undefined) {
    safePatch.projectScope = cleanText(patch.projectScope, 300)
  }
  if (patch.budgetRange !== undefined) {
    safePatch.budgetRange = cleanText(patch.budgetRange, 80)
  }
  if (patch.timeline !== undefined) {
    safePatch.timeline = cleanText(patch.timeline, 80)
  }
  if (patch.organization !== undefined) {
    safePatch.organization = cleanText(patch.organization, 160)
  }
  return safePatch
}

export function mapFirestoreDocToInquiry(
  id: string,
  data: Record<string, unknown>,
): Inquiry {
  return {
    id,
    referenceCode: String(data.referenceCode ?? ''),
    name: String(data.name ?? ''),
    email: String(data.email ?? ''),
    organization: String(data.organization ?? ''),
    category: asEnum<InquiryCategory>(data.category, INQUIRY_CATEGORIES, 'contact'),
    topic: String(data.topic ?? ''),
    projectScope: String(data.projectScope ?? ''),
    budgetRange: String(data.budgetRange ?? ''),
    timeline: String(data.timeline ?? ''),
    message: String(data.message ?? ''),
    locale: data.locale === 'id' ? 'id' : 'en',
    status: asEnum<InquiryStatus>(data.status, INQUIRY_STATUSES, 'new'),
    priority: asEnum<Priority>(data.priority, PRIORITIES, 'medium'),
    assignedTo: String(data.assignedTo ?? ''),
    createdAt: timestampToIso(data.createdAt),
    updatedAt: timestampToIso(data.updatedAt),
  }
}

export function mapInquiryNoteToFirestoreCreate<TTimestamp>(
  inquiryId: string,
  input: InquiryNoteCreateInput,
  actor: AdminActor,
  timestampValue: TTimestamp,
): Record<string, string | boolean | TTimestamp> {
  return {
    inquiryId,
    kind: asEnum<InquiryNoteKind>(input.kind, NOTE_KINDS, 'internal_note'),
    content: cleanText(input.content, 2000),
    dueDate: cleanText(input.dueDate, 32),
    completed: Boolean(input.completed),
    authorUid: actor.uid,
    authorEmail: cleanText(actor.email, 200),
    createdAt: timestampValue,
    updatedAt: timestampValue,
  }
}

export function mapFirestoreDocToInquiryNote(
  id: string,
  fallbackInquiryId: string,
  data: Record<string, unknown>,
): InquiryNote {
  return {
    id,
    inquiryId: String(data.inquiryId ?? fallbackInquiryId),
    kind: asEnum<InquiryNoteKind>(data.kind, NOTE_KINDS, 'internal_note'),
    content: String(data.content ?? ''),
    dueDate: String(data.dueDate ?? ''),
    completed: Boolean(data.completed),
    authorUid: String(data.authorUid ?? ''),
    authorEmail: String(data.authorEmail ?? ''),
    createdAt: timestampToIso(data.createdAt),
    updatedAt: timestampToIso(data.updatedAt),
  }
}

export function mapFirestoreDocToProject(
  id: string,
  data: Record<string, unknown>,
): Project {
  return {
    id,
    code: String(data.code ?? ''),
    title: String(data.title ?? ''),
    clientName: String(data.clientName ?? ''),
    summary: String(data.summary ?? ''),
    discipline: asEnum<ProjectDiscipline>(data.discipline, PROJECT_DISCIPLINES, 'mixed'),
    status: asEnum<ProjectStatus>(data.status, PROJECT_STATUSES, 'planning'),
    priority: asEnum<Priority>(data.priority, PRIORITIES, 'medium'),
    ownerName: String(data.ownerName ?? ''),
    ownerUid: String(data.ownerUid ?? ''),
    sourceInquiryId: String(data.sourceInquiryId ?? ''),
    targetDate: String(data.targetDate ?? ''),
    createdAt: timestampToIso(data.createdAt),
    updatedAt: timestampToIso(data.updatedAt),
  }
}

export function mapFirestoreDocToProjectTask(
  id: string,
  fallbackProjectId: string,
  data: Record<string, unknown>,
): ProjectTask {
  return {
    id,
    projectId: String(data.projectId ?? fallbackProjectId),
    kind: asEnum<TaskKind>(data.kind, TASK_KINDS, 'task'),
    title: String(data.title ?? ''),
    description: String(data.description ?? ''),
    status: asEnum<TaskStatus>(data.status, TASK_STATUSES, 'todo'),
    priority: asEnum<Priority>(data.priority, PRIORITIES, 'medium'),
    assignee: String(data.assignee ?? ''),
    dueDate: String(data.dueDate ?? ''),
    ownerUid: String(data.ownerUid ?? ''),
    createdAt: timestampToIso(data.createdAt),
    updatedAt: timestampToIso(data.updatedAt),
  }
}

export function mapFirestoreDocToProjectActivity(
  id: string,
  fallbackProjectId: string,
  data: Record<string, unknown>,
): ProjectActivity {
  return {
    id,
    projectId: String(data.projectId ?? fallbackProjectId),
    message: String(data.message ?? ''),
    authorUid: String(data.authorUid ?? ''),
    authorEmail: String(data.authorEmail ?? ''),
    createdAt: timestampToIso(data.createdAt),
  }
}

export function mapFirestoreDocToAdminProfile(
  uid: string,
  data: Record<string, unknown>,
): AdminProfile {
  return {
    uid: String(data.uid ?? uid),
    email: String(data.email ?? ''),
    displayName: String(data.displayName ?? ''),
    role: data.role === 'owner' ? 'owner' : 'admin',
    active: Boolean(data.active),
    createdAt: timestampToIso(data.createdAt),
    updatedAt: timestampToIso(data.updatedAt),
  }
}

export function mapFirestoreDocToInquiryPublicStatus(
  lookupHash: string,
  data: Record<string, unknown>,
): InquiryPublicStatus {
  return {
    lookupHash,
    referenceCode: String(data.referenceCode ?? ''),
    statusLabel: asEnum<InquiryPublicStatusLabel>(
      data.statusLabel,
      PUBLIC_INQUIRY_STATUS_LABELS,
      'Received',
    ),
    updatedAt: timestampToIso(data.updatedAt),
  }
}
