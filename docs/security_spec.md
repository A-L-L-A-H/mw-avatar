# AVATAR Firestore Security Specification (MVP)

## 1. Data Invariants
1. **Default Deny**: Every unmatched path is denied read and write access (`match /{document=**}`).
2. **Public Inquiry Write-Once Isolation**: Public visitors can create a new document under `/inquiries/{inquiryId}` ONLY when `status == 'new'`, `priority == 'medium'`, `assignedTo == ''`, timestamps equal `request.time`, and all string lengths/enums pass `isValidInquiry`. Public visitors can NEVER `get`, `list`, `update`, or `delete` any inquiry.
3. **Private Internal Notes Isolation**: Admin notes and follow-ups live in `/inquiries/{inquiryId}/notes/{noteId}` (split collection). Only verified admins (`isAdmin()`) may read or write them, and every write requires parent inquiry existence (`exists(...)`).
4. **Verified Admin RBAC**: Admin access requires an authenticated user with `request.auth.token.email_verified == true` who either matches the bootstrapped owner email or has an active record in `/admins/{uid}`. Unverified email spoofing is rejected.
5. **Relational Master Gate for Projects**: Tasks (`/projects/{projectId}/tasks/{taskId}`) and activity entries (`/projects/{projectId}/activity/{entryId}`) require verified admin access and an existing parent `/projects/{projectId}` document.
6. **Immutable Audit Fields & Server Timestamps**: `createdAt`, `referenceCode`, `code`, `ownerUid`, and `authorUid` are immutable after creation; `createdAt` and `updatedAt` must equal `request.time`.

## 2. Adversarial Test Matrix ("Dirty Dozen" Payloads)
| # | Attack Vector | Target Path | Expected Outcome |
|---|---------------|-------------|------------------|
| 1 | Unauthenticated inquiry listing / scraping | `LIST /inquiries` | `PERMISSION_DENIED` |
| 2 | Unauthenticated single inquiry PII read | `GET /inquiries/inq_001` | `PERMISSION_DENIED` |
| 3 | Public inquiry with forged status (`accepted`) | `CREATE /inquiries/inq_002` | `PERMISSION_DENIED` |
| 4 | Public inquiry with ghost shadow field (`isAdmin: true`) | `CREATE /inquiries/inq_003` | `PERMISSION_DENIED` |
| 5 | Public inquiry with 10KB message overflow | `CREATE /inquiries/inq_004` | `PERMISSION_DENIED` |
| 6 | Public inquiry with poisoned path ID (`../admin` or 200-char ID) | `CREATE /inquiries/<invalid>` | `PERMISSION_DENIED` |
| 7 | Client-backdated `createdAt` timestamp | `CREATE /inquiries/inq_005` | `PERMISSION_DENIED` |
| 8 | Email spoofing (`email` matches owner, `email_verified: false`) | `GET /projects/prj_001` | `PERMISSION_DENIED` |
| 9 | Signed-in non-admin reading private internal notes | `GET /inquiries/inq_001/notes/n1` | `PERMISSION_DENIED` |
| 10 | Signed-in non-admin self-promoting in `/admins/{uid}` | `CREATE /admins/<uid>` | `PERMISSION_DENIED` |
| 11 | Orphaned task created for non-existent project | `CREATE /projects/missing/tasks/t1` | `PERMISSION_DENIED` |
| 12 | Mutating append-only project activity entry | `UPDATE /projects/prj_001/activity/a1` | `PERMISSION_DENIED` |
