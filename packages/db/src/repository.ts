import type {
  AdminActor,
  AdminProfile,
  AdminProfileUpsertInput,
  ConvertInquiryResult,
  Inquiry,
  InquiryNote,
  InquiryNoteCreateInput,
  InquiryPublicStatus,
  InquiryQueryFilter,
  InquiryUpdateInput,
  Project,
  ProjectActivity,
  ProjectCreateInput,
  ProjectTask,
  ProjectTaskCreateInput,
  ProjectTaskUpdateInput,
  ProjectUpdateInput,
  ValidatedPublicInquiry,
} from './domain/operations'

export type DatabaseProviderName = 'firebase' | 'memory'

/**
 * Storage-agnostic CRUD repository contract.
 * Adapters (Firebase, PostgreSQL, SQLite, In-Memory) implement this contract
 * while mapping domain entities to their underlying persistence engine.
 */
export interface Repository<
  TEntity,
  TCreateInput,
  TUpdateInput,
  TFilter = Record<string, never>,
> {
  create(input: TCreateInput): Promise<TEntity>
  getById(id: string): Promise<TEntity | null>
  list(filter?: TFilter): Promise<TEntity[]>
  update(id: string, patch: TUpdateInput): Promise<void>
  delete(id: string): Promise<void>
}

export interface AdminRepository {
  listAdmins(): Promise<AdminProfile[]>
  upsertAdmin(input: AdminProfileUpsertInput, actor: AdminActor): Promise<AdminProfile>
  setAdminActive(uid: string, active: boolean, actor: AdminActor): Promise<void>
}

/**
 * Specialized repository contract for inquiries, private internal notes,
 * zero-PII public status shadows, and atomic project conversion.
 */
export interface InquiryRepository
  extends Repository<Inquiry, ValidatedPublicInquiry, InquiryUpdateInput, InquiryQueryFilter> {
  createPublicInquiry(
    input: ValidatedPublicInquiry,
    lookupHash?: string,
  ): Promise<{ id: string; referenceCode: string }>
  getPublicStatusByHash(lookupHash: string): Promise<InquiryPublicStatus | null>
  listInquiries(filter?: InquiryQueryFilter): Promise<Inquiry[]>
  updateInquiry(id: string, patch: InquiryUpdateInput): Promise<void>
  archiveInquiry(id: string): Promise<void>
  deleteInquiry(id: string): Promise<void>
  convertToProjectAtomically(
    inquiry: Inquiry,
    actor: AdminActor,
  ): Promise<ConvertInquiryResult>
  listInquiryNotes(inquiryId: string): Promise<InquiryNote[]>
  addInquiryNote(
    inquiryId: string,
    input: InquiryNoteCreateInput,
    actor: AdminActor,
  ): Promise<InquiryNote>
  toggleInquiryNoteComplete(
    inquiryId: string,
    noteId: string,
    completed: boolean,
  ): Promise<void>
  deleteInquiryNote(inquiryId: string, noteId: string): Promise<void>
}

export interface ProjectRepository {
  listProjects(): Promise<Project[]>
  createProject(input: ProjectCreateInput, actor: AdminActor): Promise<Project>
  updateProject(projectId: string, patch: ProjectUpdateInput): Promise<void>
  listProjectTasks(projectId: string): Promise<ProjectTask[]>
  createProjectTask(
    projectId: string,
    input: ProjectTaskCreateInput,
    actor: AdminActor,
  ): Promise<ProjectTask>
  updateProjectTask(
    projectId: string,
    taskId: string,
    patch: ProjectTaskUpdateInput,
  ): Promise<void>
  deleteProjectTask(projectId: string, taskId: string): Promise<void>
  listProjectActivity(projectId: string): Promise<ProjectActivity[]>
  addProjectActivity(
    projectId: string,
    message: string,
    actor: AdminActor,
  ): Promise<ProjectActivity>
}

export interface OperationsDataProvider {
  readonly providerName: DatabaseProviderName
  readonly admins: AdminRepository
  readonly inquiries: InquiryRepository
  readonly projects: ProjectRepository
}
