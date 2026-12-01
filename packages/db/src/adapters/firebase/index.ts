'use client'

import {
  collection,
  deleteDoc,
  doc,
  getDoc,
  getDocs,
  orderBy,
  query,
  serverTimestamp,
  setDoc,
  updateDoc,
  writeBatch,
  type FieldValue,
  type Firestore,
} from 'firebase/firestore'
import {
  canDeactivateAdmin,
  cleanText,
  filterInquiries,
  generateEntityId,
  generateProjectCode,
  isValidEntityId,
  isValidLookupHash,
  mapTopicToDiscipline,
  validateAdminProfileInput,
  type AdminActor,
  type AdminProfile,
  type AdminProfileUpsertInput,
  type ConvertInquiryResult,
  type Inquiry,
  type InquiryNote,
  type InquiryNoteCreateInput,
  type InquiryPublicStatus,
  type InquiryQueryFilter,
  type InquiryUpdateInput,
  type Project,
  type ValidatedPublicInquiry,
} from '../../domain/operations'
import type {
  AdminRepository,
  InquiryRepository,
  OperationsDataProvider,
  ProjectRepository,
} from '../../repository'
import {
  configureFirebaseAdapter,
  getFirebaseDb,
  handleFirestoreError,
  OperationType,
  testFirestoreConnection,
  type FirebaseAdapterConfig,
} from './client'
import {
  FIRESTORE_COLLECTIONS,
  mapFirestoreDocToAdminProfile,
  mapFirestoreDocToInquiry,
  mapFirestoreDocToInquiryNote,
  mapFirestoreDocToInquiryPublicStatus,
  mapFirestoreDocToProject,
  mapInquiryNoteToFirestoreCreate,
  mapInquiryPatchToFirestoreUpdate,
  mapInquiryToFirestoreCreate,
} from './mappers'
import { FirebaseProjectRepository } from './project-repository'

/**
 * Firestore-backed Admin RBAC repository.
 * Enforces owner anti-lockout both in domain logic and in `firestore.rules`.
 */
export class FirebaseAdminRepository implements AdminRepository {
  private readonly getDb: () => Firestore

  constructor(dbProvider: () => Firestore = getFirebaseDb) {
    this.getDb = dbProvider
  }

  private adminDocRef(uid: string) {
    return doc(this.getDb(), FIRESTORE_COLLECTIONS.admins, uid)
  }

  async listAdmins(): Promise<AdminProfile[]> {
    const path = FIRESTORE_COLLECTIONS.admins
    try {
      const q = query(
        collection(this.getDb(), FIRESTORE_COLLECTIONS.admins),
        orderBy('createdAt', 'desc'),
      )
      const snap = await getDocs(q)
      return snap.docs.map((item) =>
        mapFirestoreDocToAdminProfile(item.id, item.data() as Record<string, unknown>),
      )
    } catch (error) {
      handleFirestoreError(error, OperationType.LIST, path)
    }
  }

  async upsertAdmin(input: AdminProfileUpsertInput): Promise<AdminProfile> {
    const validated = validateAdminProfileInput(input)
    if (!validated.ok) throw new Error(validated.error)
    const { uid, email, displayName, role, active } = validated.data
    const path = `${FIRESTORE_COLLECTIONS.admins}/${uid}`
    try {
      const ref = this.adminDocRef(uid)
      const existingSnap = await getDoc(ref)
      const now = new Date().toISOString()
      if (existingSnap.exists()) {
        const existingData = mapFirestoreDocToAdminProfile(
          existingSnap.id,
          existingSnap.data() as Record<string, unknown>,
        )
        if (!canDeactivateAdmin(existingData.email, active)) {
          throw new Error('Cannot deactivate the bootstrapped owner account.')
        }
        await updateDoc(ref, {
          displayName,
          role,
          active,
          updatedAt: serverTimestamp(),
        })
        return {
          ...existingData,
          displayName,
          role,
          active,
          updatedAt: now,
        }
      }

      await setDoc(ref, {
        uid,
        email,
        displayName,
        role,
        active,
        createdAt: serverTimestamp(),
        updatedAt: serverTimestamp(),
      })
      return {
        uid,
        email,
        displayName,
        role,
        active,
        createdAt: now,
        updatedAt: now,
      }
    } catch (error) {
      handleFirestoreError(error, OperationType.WRITE, path)
    }
  }

  async setAdminActive(uid: string, active: boolean): Promise<void> {
    if (!isValidEntityId(uid)) throw new Error(`Invalid admin uid: ${uid}`)
    const path = `${FIRESTORE_COLLECTIONS.admins}/${uid}`
    try {
      const ref = this.adminDocRef(uid)
      const snap = await getDoc(ref)
      if (!snap.exists()) throw new Error(`Admin ${uid} not found`)
      const existingData = mapFirestoreDocToAdminProfile(
        snap.id,
        snap.data() as Record<string, unknown>,
      )
      if (!canDeactivateAdmin(existingData.email, active)) {
        throw new Error('Cannot deactivate the bootstrapped owner account.')
      }
      await updateDoc(ref, {
        active: Boolean(active),
        updatedAt: serverTimestamp(),
      })
    } catch (error) {
      handleFirestoreError(error, OperationType.UPDATE, path)
    }
  }
}

/**
 * Firestore-backed implementation of the `InquiryRepository` CRUD interface.
 *
 * Collection mapping:
 * - Inquiry domain records       -> `inquiries/{inquiryId}`
 * - Private internal notes       -> `inquiries/{inquiryId}/notes/{noteId}`
 * - Zero-PII public status shadow-> `inquiry_status/{lookupHash}`
 * - Atomic conversion lock       -> `inquiry_conversion_locks/{inquiryId}`
 */
export class FirebaseInquiryRepository implements InquiryRepository {
  private readonly getDb: () => Firestore

  constructor(dbProvider: () => Firestore = getFirebaseDb) {
    this.getDb = dbProvider
  }

  private inquiryDocRef(inquiryId: string) {
    return doc(this.getDb(), FIRESTORE_COLLECTIONS.inquiries, inquiryId)
  }

  private notesCollectionRef(inquiryId: string) {
    return collection(
      this.getDb(),
      FIRESTORE_COLLECTIONS.inquiries,
      inquiryId,
      FIRESTORE_COLLECTIONS.inquiryNotes,
    )
  }

  private noteDocRef(inquiryId: string, noteId: string) {
    return doc(
      this.getDb(),
      FIRESTORE_COLLECTIONS.inquiries,
      inquiryId,
      FIRESTORE_COLLECTIONS.inquiryNotes,
      noteId,
    )
  }

  private statusShadowDocRef(lookupHash: string) {
    return doc(this.getDb(), FIRESTORE_COLLECTIONS.inquiryStatus, lookupHash)
  }

  private conversionLockDocRef(inquiryId: string) {
    return doc(this.getDb(), FIRESTORE_COLLECTIONS.inquiryConversionLocks, inquiryId)
  }

  async create(input: ValidatedPublicInquiry, lookupHash?: string): Promise<Inquiry> {
    if (!isValidEntityId(input.id)) {
      throw new Error(`Invalid inquiry id: ${input.id}`)
    }
    const path = `${FIRESTORE_COLLECTIONS.inquiries}/${input.id}`
    const payload = mapInquiryToFirestoreCreate<FieldValue>(input, serverTimestamp())
    try {
      if (lookupHash && isValidLookupHash(lookupHash)) {
        const batch = writeBatch(this.getDb())
        batch.set(this.inquiryDocRef(input.id), payload)
        batch.set(this.statusShadowDocRef(lookupHash), {
          referenceCode: cleanText(input.referenceCode, 32),
          statusLabel: 'Received',
          updatedAt: serverTimestamp(),
        })
        await batch.commit()
      } else {
        await setDoc(this.inquiryDocRef(input.id), payload)
      }
      const now = new Date().toISOString()
      return {
        ...input,
        status: 'new',
        priority: 'medium',
        assignedTo: '',
        createdAt: now,
        updatedAt: now,
      }
    } catch (error) {
      handleFirestoreError(error, OperationType.CREATE, path)
    }
  }

  async createPublicInquiry(
    input: ValidatedPublicInquiry,
    lookupHash?: string,
  ): Promise<{ id: string; referenceCode: string }> {
    const created = await this.create(input, lookupHash)
    return { id: created.id, referenceCode: created.referenceCode }
  }

  async getPublicStatusByHash(lookupHash: string): Promise<InquiryPublicStatus | null> {
    if (!isValidLookupHash(lookupHash)) return null
    const path = `${FIRESTORE_COLLECTIONS.inquiryStatus}/${lookupHash}`
    try {
      const snap = await getDoc(this.statusShadowDocRef(lookupHash))
      if (!snap.exists()) return null
      return mapFirestoreDocToInquiryPublicStatus(
        snap.id,
        snap.data() as Record<string, unknown>,
      )
    } catch (error) {
      handleFirestoreError(error, OperationType.GET, path)
    }
  }

  async convertToProjectAtomically(
    inquiry: Inquiry,
    actor: AdminActor,
  ): Promise<ConvertInquiryResult> {
    if (!isValidEntityId(inquiry.id)) {
      throw new Error(`Invalid inquiry id: ${inquiry.id}`)
    }
    if (inquiry.status === 'rejected' || inquiry.status === 'archived') {
      throw new Error(`Cannot convert ${inquiry.status} inquiry ${inquiry.referenceCode} to a project.`)
    }
    const db = this.getDb()
    const lockRef = this.conversionLockDocRef(inquiry.id)
    const path = `${FIRESTORE_COLLECTIONS.inquiryConversionLocks}/${inquiry.id}`
    try {
      const existingLock = await getDoc(lockRef)
      if (existingLock.exists()) {
        const lockData = existingLock.data() as Record<string, unknown>
        const existingProjectId = String(lockData.projectId ?? '')
        if (isValidEntityId(existingProjectId)) {
          const projectSnap = await getDoc(doc(db, FIRESTORE_COLLECTIONS.projects, existingProjectId))
          if (projectSnap.exists()) {
            return {
              project: mapFirestoreDocToProject(
                projectSnap.id,
                projectSnap.data() as Record<string, unknown>,
              ),
              alreadyConverted: true,
            }
          }
        }
        throw new Error(`Inquiry ${inquiry.referenceCode} is already converted.`)
      }

      const projectId = generateEntityId('prj')
      const projectCode = generateProjectCode()
      const noteId = generateEntityId('note')
      const activityId = generateEntityId('act')
      const title = cleanText(`${inquiry.topic} — ${inquiry.organization || inquiry.name}`, 160)
      const clientName = cleanText(inquiry.organization || inquiry.name, 160)
      const summary = cleanText(
        inquiry.projectScope ? `${inquiry.projectScope}\n\n${inquiry.message}` : inquiry.message,
        2000,
      )
      const discipline = mapTopicToDiscipline(inquiry.topic)
      const ownerName = cleanText(actor.displayName || actor.email, 120)

      const batch = writeBatch(db)
      batch.set(lockRef, {
        inquiryId: inquiry.id,
        projectId,
        projectCode,
        convertedByUid: actor.uid,
        createdAt: serverTimestamp(),
      })
      batch.set(doc(db, FIRESTORE_COLLECTIONS.projects, projectId), {
        code: projectCode,
        title,
        clientName,
        summary,
        discipline,
        status: 'planning',
        priority: inquiry.priority,
        ownerName,
        ownerUid: actor.uid,
        sourceInquiryId: inquiry.id,
        targetDate: '',
        createdAt: serverTimestamp(),
        updatedAt: serverTimestamp(),
      })
      batch.update(this.inquiryDocRef(inquiry.id), {
        status: 'accepted',
        updatedAt: serverTimestamp(),
      })
      batch.set(
        this.noteDocRef(inquiry.id, noteId),
        mapInquiryNoteToFirestoreCreate<FieldValue>(
          inquiry.id,
          {
            kind: 'status_change',
            content: `Converted atomically to delivery project ${projectCode} (${title}).`,
            dueDate: '',
            completed: true,
          },
          actor,
          serverTimestamp(),
        ),
      )
      batch.set(
        doc(
          db,
          FIRESTORE_COLLECTIONS.projects,
          projectId,
          FIRESTORE_COLLECTIONS.projectActivity,
          activityId,
        ),
        {
          projectId,
          message: `Created from inquiry ${inquiry.referenceCode} (${inquiry.name}).`,
          authorUid: actor.uid,
          authorEmail: cleanText(actor.email, 200),
          createdAt: serverTimestamp(),
        },
      )
      await batch.commit()

      const now = new Date().toISOString()
      const project: Project = {
        id: projectId,
        code: projectCode,
        title,
        clientName,
        summary,
        discipline,
        status: 'planning',
        priority: inquiry.priority,
        ownerName,
        ownerUid: actor.uid,
        sourceInquiryId: inquiry.id,
        targetDate: '',
        createdAt: now,
        updatedAt: now,
      }
      return { project, alreadyConverted: false }
    } catch (error) {
      handleFirestoreError(error, OperationType.WRITE, path)
    }
  }

  async getById(id: string): Promise<Inquiry | null> {
    if (!isValidEntityId(id)) return null
    const path = `${FIRESTORE_COLLECTIONS.inquiries}/${id}`
    try {
      const snap = await getDoc(this.inquiryDocRef(id))
      if (!snap.exists()) return null
      return mapFirestoreDocToInquiry(snap.id, snap.data() as Record<string, unknown>)
    } catch (error) {
      handleFirestoreError(error, OperationType.GET, path)
    }
  }

  async list(filter?: InquiryQueryFilter): Promise<Inquiry[]> {
    const path = FIRESTORE_COLLECTIONS.inquiries
    try {
      const q = query(
        collection(this.getDb(), FIRESTORE_COLLECTIONS.inquiries),
        orderBy('createdAt', 'desc'),
      )
      const snap = await getDocs(q)
      const items = snap.docs.map((item) =>
        mapFirestoreDocToInquiry(item.id, item.data() as Record<string, unknown>),
      )
      return filter ? filterInquiries(items, filter) : items
    } catch (error) {
      handleFirestoreError(error, OperationType.LIST, path)
    }
  }

  async listInquiries(filter?: InquiryQueryFilter): Promise<Inquiry[]> {
    return this.list(filter)
  }

  async update(id: string, patch: InquiryUpdateInput): Promise<void> {
    if (!isValidEntityId(id)) {
      throw new Error(`Invalid inquiry id: ${id}`)
    }
    const path = `${FIRESTORE_COLLECTIONS.inquiries}/${id}`
    const safePatch = mapInquiryPatchToFirestoreUpdate<FieldValue>(patch, serverTimestamp())
    try {
      await updateDoc(this.inquiryDocRef(id), safePatch)
    } catch (error) {
      handleFirestoreError(error, OperationType.UPDATE, path)
    }
  }

  async updateInquiry(id: string, patch: InquiryUpdateInput): Promise<void> {
    await this.update(id, patch)
  }

  async archiveInquiry(id: string): Promise<void> {
    await this.update(id, { status: 'archived' })
  }

  async delete(id: string): Promise<void> {
    if (!isValidEntityId(id)) {
      throw new Error(`Invalid inquiry id: ${id}`)
    }
    const path = `${FIRESTORE_COLLECTIONS.inquiries}/${id}`
    try {
      const notesSnap = await getDocs(this.notesCollectionRef(id))
      if (notesSnap.empty) {
        await deleteDoc(this.inquiryDocRef(id))
        return
      }
      const batch = writeBatch(this.getDb())
      for (const noteDoc of notesSnap.docs) {
        batch.delete(noteDoc.ref)
      }
      batch.delete(this.inquiryDocRef(id))
      await batch.commit()
    } catch (error) {
      handleFirestoreError(error, OperationType.DELETE, path)
    }
  }

  async deleteInquiry(id: string): Promise<void> {
    await this.delete(id)
  }

  async listInquiryNotes(inquiryId: string): Promise<InquiryNote[]> {
    if (!isValidEntityId(inquiryId)) return []
    const path = `${FIRESTORE_COLLECTIONS.inquiries}/${inquiryId}/${FIRESTORE_COLLECTIONS.inquiryNotes}`
    try {
      const q = query(this.notesCollectionRef(inquiryId), orderBy('createdAt', 'desc'))
      const snap = await getDocs(q)
      return snap.docs.map((item) =>
        mapFirestoreDocToInquiryNote(
          item.id,
          inquiryId,
          item.data() as Record<string, unknown>,
        ),
      )
    } catch (error) {
      handleFirestoreError(error, OperationType.LIST, path)
    }
  }

  async addInquiryNote(
    inquiryId: string,
    input: InquiryNoteCreateInput,
    actor: AdminActor,
  ): Promise<InquiryNote> {
    if (!isValidEntityId(inquiryId)) {
      throw new Error(`Invalid inquiry id: ${inquiryId}`)
    }
    const noteId = generateEntityId('note')
    const path = `${FIRESTORE_COLLECTIONS.inquiries}/${inquiryId}/${FIRESTORE_COLLECTIONS.inquiryNotes}/${noteId}`
    const content = cleanText(input.content, 2000)
    const dueDate = cleanText(input.dueDate, 32)
    const completed = Boolean(input.completed)
    const payload = mapInquiryNoteToFirestoreCreate<FieldValue>(
      inquiryId,
      { kind: input.kind, content, dueDate, completed },
      actor,
      serverTimestamp(),
    )
    try {
      await setDoc(this.noteDocRef(inquiryId, noteId), payload)
      const now = new Date().toISOString()
      return {
        id: noteId,
        inquiryId,
        kind: input.kind,
        content,
        dueDate,
        completed,
        authorUid: actor.uid,
        authorEmail: actor.email,
        createdAt: now,
        updatedAt: now,
      }
    } catch (error) {
      handleFirestoreError(error, OperationType.CREATE, path)
    }
  }

  async toggleInquiryNoteComplete(
    inquiryId: string,
    noteId: string,
    completed: boolean,
  ): Promise<void> {
    if (!isValidEntityId(inquiryId) || !isValidEntityId(noteId)) {
      throw new Error('Invalid inquiry or note id.')
    }
    const path = `${FIRESTORE_COLLECTIONS.inquiries}/${inquiryId}/${FIRESTORE_COLLECTIONS.inquiryNotes}/${noteId}`
    try {
      await updateDoc(this.noteDocRef(inquiryId, noteId), {
        completed,
        updatedAt: serverTimestamp(),
      })
    } catch (error) {
      handleFirestoreError(error, OperationType.UPDATE, path)
    }
  }

  async deleteInquiryNote(inquiryId: string, noteId: string): Promise<void> {
    if (!isValidEntityId(inquiryId) || !isValidEntityId(noteId)) {
      throw new Error('Invalid inquiry or note id.')
    }
    const path = `${FIRESTORE_COLLECTIONS.inquiries}/${inquiryId}/${FIRESTORE_COLLECTIONS.inquiryNotes}/${noteId}`
    try {
      await deleteDoc(this.noteDocRef(inquiryId, noteId))
    } catch (error) {
      handleFirestoreError(error, OperationType.DELETE, path)
    }
  }
}

export function createFirebaseInquiryRepository(
  config?: FirebaseAdapterConfig,
): InquiryRepository {
  if (config) {
    configureFirebaseAdapter(config)
  }
  if (typeof window !== 'undefined') {
    void testFirestoreConnection()
  }
  return new FirebaseInquiryRepository(getFirebaseDb)
}

export class FirebaseOperationsAdapter implements OperationsDataProvider {
  readonly providerName = 'firebase' as const
  readonly admins: AdminRepository
  readonly inquiries: InquiryRepository
  readonly projects: ProjectRepository

  constructor(config?: FirebaseAdapterConfig) {
    if (config) {
      configureFirebaseAdapter(config)
    }
    this.admins = new FirebaseAdminRepository(getFirebaseDb)
    this.inquiries = new FirebaseInquiryRepository(getFirebaseDb)
    this.projects = new FirebaseProjectRepository(getFirebaseDb)
    if (typeof window !== 'undefined') {
      void testFirestoreConnection()
    }
  }
}

export * from './client'
export * from './mappers'
export { FirebaseProjectRepository } from './project-repository'
