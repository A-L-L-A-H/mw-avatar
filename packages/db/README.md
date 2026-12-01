# `@avatar/db`

Storage-agnostic persistence infrastructure for **MW-AVATAR-V2**.

## Architecture

```text
packages/db/
├── src/
│   ├── domain/operations.ts              # Canonical domain entities, validation & filters
│   ├── repository.ts                     # Generic Repository<T, Create, Update, Filter> & domain contracts
│   ├── adapters/
│   │   ├── firebase/
│   │   │   ├── client.ts                 # Firebase App/Auth/Firestore init, connection check & error wrapper
│   │   │   ├── mappers.ts                # Pure domain <-> Firestore document mappers
│   │   │   ├── inquiry-repository.ts     # FirebaseInquiryRepository (CRUD + private notes)
│   │   │   ├── project-repository.ts     # FirebaseProjectRepository
│   │   │   └── index.ts                  # FirebaseOperationsAdapter
│   │   └── memory/
│   │       └── index.ts                  # InMemoryInquiryRepository & InMemoryOperationsAdapter
│   └── __tests__/repository.test.ts      # Unit tests for CRUD contract & Firestore mappers
```

## `Repository` CRUD Contract

```ts
export interface Repository<TEntity, TCreateInput, TUpdateInput, TFilter = Record<string, never>> {
  create(input: TCreateInput): Promise<TEntity>
  getById(id: string): Promise<TEntity | null>
  list(filter?: TFilter): Promise<TEntity[]>
  update(id: string, patch: TUpdateInput): Promise<void>
  delete(id: string): Promise<void>
}
```

`InquiryRepository` extends `Repository<Inquiry, ValidatedPublicInquiry, InquiryUpdateInput, InquiryQueryFilter>` and adds inquiry-specific operations (`createPublicInquiry`, `archiveInquiry`, and private admin notes CRUD).

## Firestore Collection Mapping (`@avatar/db/firebase`)

| Domain Entity     | Firestore Path                        | Access Model (`firestore.rules`)                              |
| ----------------- | ------------------------------------- | ------------------------------------------------------------- |
| `Inquiry`         | `/inquiries/{inquiryId}`              | Public create (`status: "new"`), admin-only read/update/delete |
| `InquiryNote`     | `/inquiries/{inquiryId}/notes/{id}`   | Admin-only read/write (isolated from public inquiry docs)     |
| `Project`         | `/projects/{projectId}`               | Admin-only read/write                                         |
| `ProjectTask`     | `/projects/{projectId}/tasks/{id}`    | Admin-only read/write                                         |
| `ProjectActivity` | `/projects/{projectId}/activity/{id}` | Admin-only append-only create/read/delete                     |
| `AdminProfile`    | `/admins/{uid}`                       | Owner-managed allowlist                                       |

## Usage

```ts
import type { InquiryRepository } from '@avatar/db'
import { FirebaseInquiryRepository, FirebaseOperationsAdapter } from '@avatar/db/firebase'
import { InMemoryInquiryRepository } from '@avatar/db/memory'

const repo: InquiryRepository = new FirebaseInquiryRepository()
const allOpen = await repo.list({ status: 'open' })
```
