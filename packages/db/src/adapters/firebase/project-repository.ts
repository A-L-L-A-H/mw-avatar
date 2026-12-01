'use client'

import {
  collection,
  deleteDoc,
  doc,
  getDocs,
  orderBy,
  query,
  serverTimestamp,
  setDoc,
  updateDoc,
  type FieldValue,
  type Firestore,
} from 'firebase/firestore'
import {
  cleanText,
  generateEntityId,
  generateProjectCode,
  isValidEntityId,
  validateProjectCreateInput,
  validateTaskCreateInput,
  type AdminActor,
  type Project,
  type ProjectActivity,
  type ProjectCreateInput,
  type ProjectTask,
  type ProjectTaskCreateInput,
  type ProjectTaskUpdateInput,
  type ProjectUpdateInput,
} from '../../domain/operations'
import type { ProjectRepository } from '../../repository'
import {
  getFirebaseDb,
  handleFirestoreError,
  OperationType,
} from './client'
import {
  FIRESTORE_COLLECTIONS,
  mapFirestoreDocToProject,
  mapFirestoreDocToProjectActivity,
  mapFirestoreDocToProjectTask,
} from './mappers'

export class FirebaseProjectRepository implements ProjectRepository {
  private readonly getDb: () => Firestore

  constructor(dbProvider: () => Firestore = getFirebaseDb) {
    this.getDb = dbProvider
  }

  async listProjects(): Promise<Project[]> {
    const db = this.getDb()
    const path = FIRESTORE_COLLECTIONS.projects
    try {
      const q = query(
        collection(db, FIRESTORE_COLLECTIONS.projects),
        orderBy('updatedAt', 'desc'),
      )
      const snap = await getDocs(q)
      return snap.docs.map((item) =>
        mapFirestoreDocToProject(item.id, item.data() as Record<string, unknown>),
      )
    } catch (error) {
      handleFirestoreError(error, OperationType.LIST, path)
    }
  }

  async createProject(input: ProjectCreateInput, actor: AdminActor): Promise<Project> {
    const validated = validateProjectCreateInput(input)
    if (!validated.ok) throw new Error(validated.error)
    const db = this.getDb()
    const projectId = generateEntityId('prj')
    const code = generateProjectCode()
    const path = `${FIRESTORE_COLLECTIONS.projects}/${projectId}`
    const ownerName = validated.data.ownerName || actor.displayName || actor.email
    try {
      await setDoc(doc(db, FIRESTORE_COLLECTIONS.projects, projectId), {
        code,
        title: validated.data.title,
        clientName: validated.data.clientName,
        summary: validated.data.summary,
        discipline: validated.data.discipline,
        status: validated.data.status,
        priority: validated.data.priority,
        ownerName,
        ownerUid: actor.uid,
        sourceInquiryId: validated.data.sourceInquiryId,
        targetDate: validated.data.targetDate,
        createdAt: serverTimestamp(),
        updatedAt: serverTimestamp(),
      })
      const now = new Date().toISOString()
      return {
        id: projectId,
        code,
        ...validated.data,
        ownerName,
        ownerUid: actor.uid,
        createdAt: now,
        updatedAt: now,
      }
    } catch (error) {
      handleFirestoreError(error, OperationType.CREATE, path)
    }
  }

  async updateProject(projectId: string, patch: ProjectUpdateInput): Promise<void> {
    if (!isValidEntityId(projectId)) throw new Error(`Invalid project id: ${projectId}`)
    const db = this.getDb()
    const path = `${FIRESTORE_COLLECTIONS.projects}/${projectId}`
    const safePatch: Record<string, FieldValue | string> = { updatedAt: serverTimestamp() }
    if (patch.title !== undefined) safePatch.title = cleanText(patch.title, 160)
    if (patch.clientName !== undefined) safePatch.clientName = cleanText(patch.clientName, 160)
    if (patch.summary !== undefined) safePatch.summary = cleanText(patch.summary, 2000)
    if (patch.discipline !== undefined) safePatch.discipline = patch.discipline
    if (patch.status !== undefined) safePatch.status = patch.status
    if (patch.priority !== undefined) safePatch.priority = patch.priority
    if (patch.ownerName !== undefined) safePatch.ownerName = cleanText(patch.ownerName, 120)
    if (patch.sourceInquiryId !== undefined) safePatch.sourceInquiryId = cleanText(patch.sourceInquiryId, 128)
    if (patch.targetDate !== undefined) safePatch.targetDate = cleanText(patch.targetDate, 32)
    try {
      await updateDoc(doc(db, FIRESTORE_COLLECTIONS.projects, projectId), safePatch)
    } catch (error) {
      handleFirestoreError(error, OperationType.UPDATE, path)
    }
  }

  async listProjectTasks(projectId: string): Promise<ProjectTask[]> {
    if (!isValidEntityId(projectId)) return []
    const db = this.getDb()
    const path = `${FIRESTORE_COLLECTIONS.projects}/${projectId}/${FIRESTORE_COLLECTIONS.projectTasks}`
    try {
      const q = query(
        collection(
          db,
          FIRESTORE_COLLECTIONS.projects,
          projectId,
          FIRESTORE_COLLECTIONS.projectTasks,
        ),
        orderBy('createdAt', 'asc'),
      )
      const snap = await getDocs(q)
      return snap.docs.map((item) =>
        mapFirestoreDocToProjectTask(item.id, projectId, item.data() as Record<string, unknown>),
      )
    } catch (error) {
      handleFirestoreError(error, OperationType.LIST, path)
    }
  }

  async createProjectTask(
    projectId: string,
    input: ProjectTaskCreateInput,
    actor: AdminActor,
  ): Promise<ProjectTask> {
    if (!isValidEntityId(projectId)) throw new Error(`Invalid project id: ${projectId}`)
    const validated = validateTaskCreateInput(input)
    if (!validated.ok) throw new Error(validated.error)
    const db = this.getDb()
    const taskId = generateEntityId('tsk')
    const path = `${FIRESTORE_COLLECTIONS.projects}/${projectId}/${FIRESTORE_COLLECTIONS.projectTasks}/${taskId}`
    try {
      await setDoc(
        doc(
          db,
          FIRESTORE_COLLECTIONS.projects,
          projectId,
          FIRESTORE_COLLECTIONS.projectTasks,
          taskId,
        ),
        {
          projectId,
          kind: validated.data.kind,
          title: validated.data.title,
          description: validated.data.description,
          status: validated.data.status,
          priority: validated.data.priority,
          assignee: validated.data.assignee,
          dueDate: validated.data.dueDate,
          ownerUid: actor.uid,
          createdAt: serverTimestamp(),
          updatedAt: serverTimestamp(),
        },
      )
      const now = new Date().toISOString()
      return {
        id: taskId,
        projectId,
        ...validated.data,
        ownerUid: actor.uid,
        createdAt: now,
        updatedAt: now,
      }
    } catch (error) {
      handleFirestoreError(error, OperationType.CREATE, path)
    }
  }

  async updateProjectTask(
    projectId: string,
    taskId: string,
    patch: ProjectTaskUpdateInput,
  ): Promise<void> {
    if (!isValidEntityId(projectId) || !isValidEntityId(taskId)) {
      throw new Error('Invalid project or task id.')
    }
    const db = this.getDb()
    const path = `${FIRESTORE_COLLECTIONS.projects}/${projectId}/${FIRESTORE_COLLECTIONS.projectTasks}/${taskId}`
    const safePatch: Record<string, FieldValue | string> = { updatedAt: serverTimestamp() }
    if (patch.kind !== undefined) safePatch.kind = patch.kind
    if (patch.title !== undefined) safePatch.title = cleanText(patch.title, 200)
    if (patch.description !== undefined) safePatch.description = cleanText(patch.description, 2000)
    if (patch.status !== undefined) safePatch.status = patch.status
    if (patch.priority !== undefined) safePatch.priority = patch.priority
    if (patch.assignee !== undefined) safePatch.assignee = cleanText(patch.assignee, 120)
    if (patch.dueDate !== undefined) safePatch.dueDate = cleanText(patch.dueDate, 32)
    try {
      await updateDoc(
        doc(
          db,
          FIRESTORE_COLLECTIONS.projects,
          projectId,
          FIRESTORE_COLLECTIONS.projectTasks,
          taskId,
        ),
        safePatch,
      )
    } catch (error) {
      handleFirestoreError(error, OperationType.UPDATE, path)
    }
  }

  async deleteProjectTask(projectId: string, taskId: string): Promise<void> {
    if (!isValidEntityId(projectId) || !isValidEntityId(taskId)) {
      throw new Error('Invalid project or task id.')
    }
    const db = this.getDb()
    const path = `${FIRESTORE_COLLECTIONS.projects}/${projectId}/${FIRESTORE_COLLECTIONS.projectTasks}/${taskId}`
    try {
      await deleteDoc(
        doc(
          db,
          FIRESTORE_COLLECTIONS.projects,
          projectId,
          FIRESTORE_COLLECTIONS.projectTasks,
          taskId,
        ),
      )
    } catch (error) {
      handleFirestoreError(error, OperationType.DELETE, path)
    }
  }

  async listProjectActivity(projectId: string): Promise<ProjectActivity[]> {
    if (!isValidEntityId(projectId)) return []
    const db = this.getDb()
    const path = `${FIRESTORE_COLLECTIONS.projects}/${projectId}/${FIRESTORE_COLLECTIONS.projectActivity}`
    try {
      const q = query(
        collection(
          db,
          FIRESTORE_COLLECTIONS.projects,
          projectId,
          FIRESTORE_COLLECTIONS.projectActivity,
        ),
        orderBy('createdAt', 'desc'),
      )
      const snap = await getDocs(q)
      return snap.docs.map((item) =>
        mapFirestoreDocToProjectActivity(
          item.id,
          projectId,
          item.data() as Record<string, unknown>,
        ),
      )
    } catch (error) {
      handleFirestoreError(error, OperationType.LIST, path)
    }
  }

  async addProjectActivity(
    projectId: string,
    message: string,
    actor: AdminActor,
  ): Promise<ProjectActivity> {
    if (!isValidEntityId(projectId)) throw new Error(`Invalid project id: ${projectId}`)
    const cleanMsg = cleanText(message, 1000)
    if (cleanMsg.length < 2) throw new Error('Activity note must be at least 2 characters.')
    const db = this.getDb()
    const entryId = generateEntityId('act')
    const path = `${FIRESTORE_COLLECTIONS.projects}/${projectId}/${FIRESTORE_COLLECTIONS.projectActivity}/${entryId}`
    try {
      await setDoc(
        doc(
          db,
          FIRESTORE_COLLECTIONS.projects,
          projectId,
          FIRESTORE_COLLECTIONS.projectActivity,
          entryId,
        ),
        {
          projectId,
          message: cleanMsg,
          authorUid: actor.uid,
          authorEmail: actor.email,
          createdAt: serverTimestamp(),
        },
      )
      return {
        id: entryId,
        projectId,
        message: cleanMsg,
        authorUid: actor.uid,
        authorEmail: actor.email,
        createdAt: new Date().toISOString(),
      }
    } catch (error) {
      handleFirestoreError(error, OperationType.CREATE, path)
    }
  }
}
