import {
  canDeactivateAdmin,
  cleanText,
  filterInquiries,
  generateEntityId,
  generateProjectCode,
  isValidEntityId,
  isValidLookupHash,
  mapInquiryStatusToPublicLabel,
  mapTopicToDiscipline,
  validateAdminProfileInput,
  validateProjectCreateInput,
  validateTaskCreateInput,
  type AdminActor,
  type AdminProfile,
  type AdminProfileUpsertInput,
  type ConvertInquiryResult,
  type Inquiry,
  type InquiryConversionLock,
  type InquiryNote,
  type InquiryNoteCreateInput,
  type InquiryPublicStatus,
  type InquiryQueryFilter,
  type InquiryUpdateInput,
  type Project,
  type ProjectActivity,
  type ProjectCreateInput,
  type ProjectTask,
  type ProjectTaskCreateInput,
  type ProjectTaskUpdateInput,
  type ProjectUpdateInput,
  type ValidatedPublicInquiry,
} from '../../domain/operations'
import type {
  AdminRepository,
  InquiryRepository,
  OperationsDataProvider,
  ProjectRepository,
} from '../../repository'

export class InMemoryAdminRepository implements AdminRepository {
  private readonly store = new Map<string, AdminProfile>()

  async listAdmins(): Promise<AdminProfile[]> {
    return [...this.store.values()]
      .sort((a, b) => b.createdAt.localeCompare(a.createdAt))
      .map((item) => ({ ...item }))
  }

  async upsertAdmin(input: AdminProfileUpsertInput): Promise<AdminProfile> {
    const validated = validateAdminProfileInput(input)
    if (!validated.ok) throw new Error(validated.error)
    const { uid, email, displayName, role, active } = validated.data
    const now = new Date().toISOString()
    const existing = this.store.get(uid)
    if (existing) {
      if (!canDeactivateAdmin(existing.email, active)) {
        throw new Error('Cannot deactivate the bootstrapped owner account.')
      }
      const updated: AdminProfile = {
        ...existing,
        displayName,
        role,
        active,
        updatedAt: now,
      }
      this.store.set(uid, updated)
      return { ...updated }
    }
    const created: AdminProfile = {
      uid,
      email,
      displayName,
      role,
      active,
      createdAt: now,
      updatedAt: now,
    }
    this.store.set(uid, created)
    return { ...created }
  }

  async setAdminActive(uid: string, active: boolean): Promise<void> {
    if (!isValidEntityId(uid)) throw new Error(`Invalid admin uid: ${uid}`)
    const existing = this.store.get(uid)
    if (!existing) throw new Error(`Admin ${uid} not found`)
    if (!canDeactivateAdmin(existing.email, active)) {
      throw new Error('Cannot deactivate the bootstrapped owner account.')
    }
    this.store.set(uid, {
      ...existing,
      active: Boolean(active),
      updatedAt: new Date().toISOString(),
    })
  }
}

export class InMemoryInquiryRepository implements InquiryRepository {
  private readonly inquiryStore = new Map<string, Inquiry>()
  private readonly notesStore = new Map<string, InquiryNote[]>()
  private readonly statusShadowStore = new Map<string, InquiryPublicStatus>()
  private readonly inquiryToHashIndex = new Map<string, string>()
  private readonly conversionLockStore = new Map<string, InquiryConversionLock>()
  private readonly projectStoreRef: Map<string, Project>
  private readonly activityStoreRef: Map<string, ProjectActivity[]>

  constructor(
    projectStoreRef: Map<string, Project> = new Map(),
    activityStoreRef: Map<string, ProjectActivity[]> = new Map(),
  ) {
    this.projectStoreRef = projectStoreRef
    this.activityStoreRef = activityStoreRef
  }

  async create(input: ValidatedPublicInquiry, lookupHash?: string): Promise<Inquiry> {
    if (!isValidEntityId(input.id)) {
      throw new Error(`Invalid inquiry id: ${input.id}`)
    }
    const now = new Date().toISOString()
    const record: Inquiry = {
      ...input,
      status: 'new',
      priority: 'medium',
      assignedTo: '',
      createdAt: now,
      updatedAt: now,
    }
    this.inquiryStore.set(record.id, record)
    if (lookupHash && isValidLookupHash(lookupHash)) {
      this.statusShadowStore.set(lookupHash, {
        lookupHash,
        referenceCode: record.referenceCode,
        statusLabel: 'Received',
        updatedAt: now,
      })
      this.inquiryToHashIndex.set(record.id, lookupHash)
    }
    return { ...record }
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
    const found = this.statusShadowStore.get(lookupHash)
    return found ? { ...found } : null
  }

  async convertToProjectAtomically(
    inquiry: Inquiry,
    actor: AdminActor,
  ): Promise<ConvertInquiryResult> {
    if (!isValidEntityId(inquiry.id)) {
      throw new Error(`Invalid inquiry id: ${inquiry.id}`)
    }
    const stored = this.inquiryStore.get(inquiry.id)
    if (!stored) {
      throw new Error(`Inquiry ${inquiry.id} not found`)
    }
    if (stored.status === 'rejected' || stored.status === 'archived') {
      throw new Error(`Cannot convert ${stored.status} inquiry ${stored.referenceCode} to a project.`)
    }

    const existingLock = this.conversionLockStore.get(inquiry.id)
    if (existingLock) {
      const existingProject = this.projectStoreRef.get(existingLock.projectId)
      if (!existingProject) {
        throw new Error(`Conversion lock exists for ${inquiry.referenceCode} without target project.`)
      }
      return { project: { ...existingProject }, alreadyConverted: true }
    }

    const now = new Date().toISOString()
    const projectId = generateEntityId('prj')
    const projectCode = generateProjectCode()
    const title = cleanText(`${stored.topic} — ${stored.organization || stored.name}`, 160)
    const clientName = cleanText(stored.organization || stored.name, 160)
    const summary = cleanText(
      stored.projectScope ? `${stored.projectScope}\n\n${stored.message}` : stored.message,
      2000,
    )
    const project: Project = {
      id: projectId,
      code: projectCode,
      title,
      clientName,
      summary,
      discipline: mapTopicToDiscipline(stored.topic),
      status: 'planning',
      priority: stored.priority,
      ownerName: cleanText(actor.displayName || actor.email, 120),
      ownerUid: actor.uid,
      sourceInquiryId: stored.id,
      targetDate: '',
      createdAt: now,
      updatedAt: now,
    }

    // Atomic in-memory commit: lock + project + inquiry status + audit note + project activity
    this.conversionLockStore.set(stored.id, {
      inquiryId: stored.id,
      projectId,
      projectCode,
      convertedByUid: actor.uid,
      createdAt: now,
    })
    this.projectStoreRef.set(projectId, project)
    this.inquiryStore.set(stored.id, {
      ...stored,
      status: 'accepted',
      updatedAt: now,
    })
    const hash = this.inquiryToHashIndex.get(stored.id)
    if (hash) {
      const shadow = this.statusShadowStore.get(hash)
      if (shadow) {
        this.statusShadowStore.set(hash, {
          ...shadow,
          statusLabel: mapInquiryStatusToPublicLabel('accepted'),
          updatedAt: now,
        })
      }
    }

    const note: InquiryNote = {
      id: generateEntityId('note'),
      inquiryId: stored.id,
      kind: 'status_change',
      content: `Converted atomically to delivery project ${projectCode} (${title}).`,
      dueDate: '',
      completed: true,
      authorUid: actor.uid,
      authorEmail: actor.email,
      createdAt: now,
      updatedAt: now,
    }
    const notes = this.notesStore.get(stored.id) ?? []
    notes.unshift(note)
    this.notesStore.set(stored.id, notes)

    const activity: ProjectActivity = {
      id: generateEntityId('act'),
      projectId,
      message: `Created from inquiry ${stored.referenceCode} (${stored.name}).`,
      authorUid: actor.uid,
      authorEmail: actor.email,
      createdAt: now,
    }
    const activities = this.activityStoreRef.get(projectId) ?? []
    activities.unshift(activity)
    this.activityStoreRef.set(projectId, activities)

    return { project: { ...project }, alreadyConverted: false }
  }

  async getById(id: string): Promise<Inquiry | null> {
    if (!isValidEntityId(id)) return null
    const found = this.inquiryStore.get(id)
    return found ? { ...found } : null
  }

  async list(filter?: InquiryQueryFilter): Promise<Inquiry[]> {
    const sorted = [...this.inquiryStore.values()].sort((a, b) =>
      b.createdAt.localeCompare(a.createdAt),
    )
    const result = filter ? filterInquiries(sorted, filter) : sorted
    return result.map((item) => ({ ...item }))
  }

  async listInquiries(filter?: InquiryQueryFilter): Promise<Inquiry[]> {
    return this.list(filter)
  }

  async update(id: string, patch: InquiryUpdateInput): Promise<void> {
    if (!isValidEntityId(id)) throw new Error(`Invalid inquiry id: ${id}`)
    const current = this.inquiryStore.get(id)
    if (!current) throw new Error(`Inquiry ${id} not found`)
    const now = new Date().toISOString()
    const nextStatus = patch.status !== undefined ? patch.status : current.status
    this.inquiryStore.set(id, {
      ...current,
      ...(patch.status !== undefined ? { status: patch.status } : {}),
      ...(patch.priority !== undefined ? { priority: patch.priority } : {}),
      ...(patch.assignedTo !== undefined ? { assignedTo: cleanText(patch.assignedTo, 160) } : {}),
      ...(patch.category !== undefined ? { category: patch.category } : {}),
      ...(patch.topic !== undefined ? { topic: cleanText(patch.topic, 120) } : {}),
      ...(patch.projectScope !== undefined
        ? { projectScope: cleanText(patch.projectScope, 300) }
        : {}),
      ...(patch.budgetRange !== undefined ? { budgetRange: cleanText(patch.budgetRange, 80) } : {}),
      ...(patch.timeline !== undefined ? { timeline: cleanText(patch.timeline, 80) } : {}),
      ...(patch.organization !== undefined
        ? { organization: cleanText(patch.organization, 160) }
        : {}),
      updatedAt: now,
    })
    const hash = this.inquiryToHashIndex.get(id)
    if (hash && patch.status !== undefined) {
      const shadow = this.statusShadowStore.get(hash)
      if (shadow) {
        this.statusShadowStore.set(hash, {
          ...shadow,
          statusLabel: mapInquiryStatusToPublicLabel(nextStatus),
          updatedAt: now,
        })
      }
    }
  }

  async updateInquiry(id: string, patch: InquiryUpdateInput): Promise<void> {
    await this.update(id, patch)
  }

  async archiveInquiry(id: string): Promise<void> {
    await this.update(id, { status: 'archived' })
  }

  async delete(id: string): Promise<void> {
    if (!isValidEntityId(id)) throw new Error(`Invalid inquiry id: ${id}`)
    this.inquiryStore.delete(id)
    this.notesStore.delete(id)
    const hash = this.inquiryToHashIndex.get(id)
    if (hash) {
      this.statusShadowStore.delete(hash)
      this.inquiryToHashIndex.delete(id)
    }
  }

  async deleteInquiry(id: string): Promise<void> {
    await this.delete(id)
  }

  async listInquiryNotes(inquiryId: string): Promise<InquiryNote[]> {
    return [...(this.notesStore.get(inquiryId) ?? [])]
      .sort((a, b) => b.createdAt.localeCompare(a.createdAt))
      .map((item) => ({ ...item }))
  }

  async addInquiryNote(
    inquiryId: string,
    input: InquiryNoteCreateInput,
    actor: AdminActor,
  ): Promise<InquiryNote> {
    if (!this.inquiryStore.has(inquiryId)) throw new Error(`Inquiry ${inquiryId} not found`)
    const now = new Date().toISOString()
    const note: InquiryNote = {
      id: generateEntityId('note'),
      inquiryId,
      kind: input.kind,
      content: cleanText(input.content, 2000),
      dueDate: cleanText(input.dueDate, 32),
      completed: Boolean(input.completed),
      authorUid: actor.uid,
      authorEmail: actor.email,
      createdAt: now,
      updatedAt: now,
    }
    const list = this.notesStore.get(inquiryId) ?? []
    list.unshift(note)
    this.notesStore.set(inquiryId, list)
    return { ...note }
  }

  async toggleInquiryNoteComplete(
    inquiryId: string,
    noteId: string,
    completed: boolean,
  ): Promise<void> {
    const list = this.notesStore.get(inquiryId) ?? []
    const target = list.find((item) => item.id === noteId)
    if (!target) throw new Error(`Note ${noteId} not found`)
    target.completed = completed
    target.updatedAt = new Date().toISOString()
  }

  async deleteInquiryNote(inquiryId: string, noteId: string): Promise<void> {
    const list = this.notesStore.get(inquiryId) ?? []
    this.notesStore.set(
      inquiryId,
      list.filter((item) => item.id !== noteId),
    )
  }
}

export class InMemoryOperationsAdapter implements OperationsDataProvider {
  readonly providerName = 'memory' as const
  readonly admins: AdminRepository = new InMemoryAdminRepository()

  private readonly projectStore = new Map<string, Project>()
  private readonly taskStore = new Map<string, ProjectTask[]>()
  private readonly activityStore = new Map<string, ProjectActivity[]>()
  readonly inquiries: InquiryRepository = new InMemoryInquiryRepository(
    this.projectStore,
    this.activityStore,
  )

  readonly projects: ProjectRepository = {
    listProjects: async () => {
      return [...this.projectStore.values()].sort((a, b) =>
        b.updatedAt.localeCompare(a.updatedAt),
      )
    },

    createProject: async (input: ProjectCreateInput, actor: AdminActor) => {
      const validated = validateProjectCreateInput(input)
      if (!validated.ok) throw new Error(validated.error)
      const now = new Date().toISOString()
      const project: Project = {
        id: generateEntityId('prj'),
        code: generateProjectCode(),
        ...validated.data,
        ownerName: validated.data.ownerName || actor.displayName || actor.email,
        ownerUid: actor.uid,
        createdAt: now,
        updatedAt: now,
      }
      this.projectStore.set(project.id, project)
      return project
    },

    updateProject: async (projectId: string, patch: ProjectUpdateInput) => {
      const current = this.projectStore.get(projectId)
      if (!current) throw new Error(`Project ${projectId} not found`)
      this.projectStore.set(projectId, {
        ...current,
        ...patch,
        updatedAt: new Date().toISOString(),
      })
    },

    listProjectTasks: async (projectId: string) => {
      return [...(this.taskStore.get(projectId) ?? [])].sort((a, b) =>
        a.createdAt.localeCompare(b.createdAt),
      )
    },

    createProjectTask: async (
      projectId: string,
      input: ProjectTaskCreateInput,
      actor: AdminActor,
    ) => {
      if (!this.projectStore.has(projectId)) throw new Error(`Project ${projectId} not found`)
      const validated = validateTaskCreateInput(input)
      if (!validated.ok) throw new Error(validated.error)
      const now = new Date().toISOString()
      const task: ProjectTask = {
        id: generateEntityId('tsk'),
        projectId,
        ...validated.data,
        ownerUid: actor.uid,
        createdAt: now,
        updatedAt: now,
      }
      const list = this.taskStore.get(projectId) ?? []
      list.push(task)
      this.taskStore.set(projectId, list)
      return task
    },

    updateProjectTask: async (
      projectId: string,
      taskId: string,
      patch: ProjectTaskUpdateInput,
    ) => {
      const list = this.taskStore.get(projectId) ?? []
      const idx = list.findIndex((item) => item.id === taskId)
      if (idx === -1) throw new Error(`Task ${taskId} not found`)
      list[idx] = { ...list[idx], ...patch, updatedAt: new Date().toISOString() }
    },

    deleteProjectTask: async (projectId: string, taskId: string) => {
      const list = this.taskStore.get(projectId) ?? []
      this.taskStore.set(
        projectId,
        list.filter((item) => item.id !== taskId),
      )
    },

    listProjectActivity: async (projectId: string) => {
      return [...(this.activityStore.get(projectId) ?? [])].sort((a, b) =>
        b.createdAt.localeCompare(a.createdAt),
      )
    },

    addProjectActivity: async (projectId: string, message: string, actor: AdminActor) => {
      if (!this.projectStore.has(projectId)) throw new Error(`Project ${projectId} not found`)
      const cleanMsg = cleanText(message, 1000)
      if (cleanMsg.length < 2) throw new Error('Activity message must be at least 2 characters.')
      const entry: ProjectActivity = {
        id: generateEntityId('act'),
        projectId,
        message: cleanMsg,
        authorUid: actor.uid,
        authorEmail: actor.email,
        createdAt: new Date().toISOString(),
      }
      const list = this.activityStore.get(projectId) ?? []
      list.unshift(entry)
      this.activityStore.set(projectId, list)
      return entry
    },
  }
}
