import test from 'node:test'
import assert from 'node:assert/strict'
import {
  validatePublicInquiryInput,
  type AdminActor,
  type InquiryRepository,
} from '../index'
import { InMemoryInquiryRepository } from '../adapters/memory/index'
import {
  FIRESTORE_COLLECTIONS,
  mapFirestoreDocToInquiry,
  mapFirestoreDocToInquiryNote,
  mapInquiryNoteToFirestoreCreate,
  mapInquiryPatchToFirestoreUpdate,
  mapInquiryToFirestoreCreate,
  timestampToIso,
} from '../adapters/firebase/mappers'

const adminActor: AdminActor = {
  uid: 'uid_owner_01',
  email: 'mohammedrezzafahlevi@gmail.com',
  displayName: 'AVATAR Owner',
  role: 'owner',
}

test('InquiryRepository CRUD lifecycle (create, getById, list with filters, update, archive, delete)', async () => {
  const repo: InquiryRepository = new InMemoryInquiryRepository()

  const first = validatePublicInquiryInput({
    name: 'Nadia Kusuma',
    email: 'nadia@studio.id',
    organization: 'Studio Pagi',
    category: 'project_proposal',
    topic: 'MikroTik',
    projectScope: 'Dual-WAN failover and RADAR node',
    budgetRange: 'IDR 25M',
    timeline: '3 weeks',
    message: 'We need clean dual-WAN MikroTik failover plus offline RADAR reporting.',
    locale: 'id',
  })
  assert.equal(first.ok, true)
  if (!first.ok) return

  const second = validatePublicInquiryInput({
    name: 'Alex Morgan',
    email: 'alex@acme.dev',
    category: 'collaboration',
    topic: 'Software development',
    message: 'Looking to collaborate on a Go CLI utility for internal infrastructure.',
    locale: 'en',
  })
  assert.equal(second.ok, true)
  if (!second.ok) return

  // CREATE
  const createdFirst = await repo.create(first.data)
  assert.equal(createdFirst.id, first.data.id)
  assert.equal(createdFirst.status, 'new')
  assert.equal(createdFirst.priority, 'medium')
  assert.equal(createdFirst.assignedTo, '')
  assert.ok(createdFirst.createdAt.length > 0)

  await repo.createPublicInquiry(second.data)

  // GET BY ID
  const fetched = await repo.getById(first.data.id)
  assert.ok(fetched)
  assert.equal(fetched.email, 'nadia@studio.id')
  assert.equal(await repo.getById('does-not-exist'), null)
  assert.equal(await repo.getById('../invalid/path'), null)

  // LIST + FILTERS
  const all = await repo.list()
  assert.equal(all.length, 2)

  const proposalsOnly = await repo.list({ category: 'project_proposal' })
  assert.equal(proposalsOnly.length, 1)
  assert.equal(proposalsOnly[0]?.id, first.data.id)

  const searchHit = await repo.list({ search: 'dual-wan' })
  assert.equal(searchHit.length, 1)
  assert.equal(searchHit[0]?.referenceCode, first.data.referenceCode)

  // UPDATE
  await repo.update(first.data.id, {
    status: 'qualified',
    priority: 'high',
    assignedTo: 'reza',
  })
  const updated = await repo.getById(first.data.id)
  assert.equal(updated?.status, 'qualified')
  assert.equal(updated?.priority, 'high')
  assert.equal(updated?.assignedTo, 'reza')

  // PRIVATE NOTES SUB-COLLECTION
  const note = await repo.addInquiryNote(
    first.data.id,
    { kind: 'follow_up', content: 'Send topology draft Friday', dueDate: '2026-12-05' },
    adminActor,
  )
  assert.equal(note.completed, false)
  await repo.toggleInquiryNoteComplete(first.data.id, note.id, true)
  const notes = await repo.listInquiryNotes(first.data.id)
  assert.equal(notes.length, 1)
  assert.equal(notes[0]?.completed, true)

  // ARCHIVE
  await repo.archiveInquiry(first.data.id)
  const openOnly = await repo.list({ status: 'open' })
  assert.equal(openOnly.length, 1)
  assert.equal(openOnly[0]?.id, second.data.id)

  // DELETE (also clears attached notes)
  await repo.delete(first.data.id)
  assert.equal(await repo.getById(first.data.id), null)
  assert.equal((await repo.listInquiryNotes(first.data.id)).length, 0)
  assert.equal((await repo.list()).length, 1)
})

test('mapInquiryToFirestoreCreate enforces exact blueprint schema keys and forced safe initial fields', () => {
  const validated = validatePublicInquiryInput({
    name: '  Siti Rahma  ',
    email: 'SITI@Example.ID',
    organization: 'PT Langit Biru',
    category: 'partnership',
    topic: 'Hosting',
    projectScope: 'Self-hosted Linux stack',
    budgetRange: 'TBD',
    timeline: 'Q1',
    message: 'Migrating three internal services off legacy shared hosting onto dedicated Linux.',
    locale: 'en',
  })
  assert.equal(validated.ok, true)
  if (!validated.ok) return

  const sentinel = { __serverTimestamp: true }
  const docData = mapInquiryToFirestoreCreate(validated.data, sentinel)

  const expectedKeys = [
    'referenceCode',
    'name',
    'email',
    'organization',
    'category',
    'topic',
    'projectScope',
    'budgetRange',
    'timeline',
    'message',
    'locale',
    'status',
    'priority',
    'assignedTo',
    'createdAt',
    'updatedAt',
  ].sort()

  assert.deepEqual(Object.keys(docData).sort(), expectedKeys)
  assert.equal(docData.email, 'siti@example.id')
  assert.equal(docData.status, 'new')
  assert.equal(docData.priority, 'medium')
  assert.equal(docData.assignedTo, '')
  assert.equal(docData.createdAt, sentinel)
  assert.equal(docData.updatedAt, sentinel)
  assert.equal(FIRESTORE_COLLECTIONS.inquiries, 'inquiries')
})

test('mapInquiryPatchToFirestoreUpdate only emits allowlisted mutable keys and sanitizes values', () => {
  const sentinel = { __serverTimestamp: true }
  const patch = mapInquiryPatchToFirestoreUpdate(
    {
      status: 'in_discussion',
      priority: 'urgent',
      assignedTo: '  avatar-lead  ',
      topic: 'RADAR Analytics',
    },
    sentinel,
  )

  assert.deepEqual(Object.keys(patch).sort(), [
    'assignedTo',
    'priority',
    'status',
    'topic',
    'updatedAt',
  ])
  assert.equal(patch.assignedTo, 'avatar-lead')
  assert.equal(patch.updatedAt, sentinel)
  assert.equal('referenceCode' in patch, false)
  assert.equal('createdAt' in patch, false)
  assert.equal('email' in patch, false)
})

test('mapFirestoreDocToInquiry and mapFirestoreDocToInquiryNote deserialize Firestore Timestamps safely', () => {
  const fakeTimestamp = {
    toDate: () => new Date('2026-12-01T10:15:00.000Z'),
  }
  assert.equal(timestampToIso(fakeTimestamp), '2026-12-01T10:15:00.000Z')

  const inquiry = mapFirestoreDocToInquiry('inq_abc_123', {
    referenceCode: 'AVT-2026-99AB',
    name: 'Raka',
    email: 'raka@net.id',
    organization: 'Bengkel Raka',
    category: 'contact',
    topic: 'Networking',
    projectScope: 'Office Wi-Fi',
    budgetRange: '10M',
    timeline: 'ASAP',
    message: 'Need VLAN segmentation for 40 workstations and guest Wi-Fi.',
    locale: 'id',
    status: 'reviewing',
    priority: 'high',
    assignedTo: 'reza',
    createdAt: fakeTimestamp,
    updatedAt: fakeTimestamp,
  })

  assert.equal(inquiry.id, 'inq_abc_123')
  assert.equal(inquiry.locale, 'id')
  assert.equal(inquiry.status, 'reviewing')
  assert.equal(inquiry.createdAt, '2026-12-01T10:15:00.000Z')

  const noteDoc = mapInquiryNoteToFirestoreCreate(
    inquiry.id,
    { kind: 'internal_note', content: 'Verified router model RB5009' },
    adminActor,
    fakeTimestamp,
  )
  const note = mapFirestoreDocToInquiryNote('note_1', inquiry.id, noteDoc)
  assert.equal(note.inquiryId, inquiry.id)
  assert.equal(note.authorUid, adminActor.uid)
  assert.equal(note.content, 'Verified router model RB5009')
  assert.equal(note.createdAt, '2026-12-01T10:15:00.000Z')
})

test('FirebaseInquiryRepository enforces InquiryRepository contract and rejects invalid document IDs before touching Firestore', async () => {
  const { FirebaseInquiryRepository } = await import('../adapters/firebase/index')
  let dbAccessed = false
  const repo: InquiryRepository = new FirebaseInquiryRepository(() => {
    dbAccessed = true
    throw new Error('Firestore should not be accessed for invalid IDs')
  })

  assert.equal(await repo.getById('../escape'), null)
  assert.deepEqual(await repo.listInquiryNotes('bad/id'), [])
  await assert.rejects(() => repo.update('bad/id', { status: 'archived' }), /Invalid inquiry id/)
  await assert.rejects(() => repo.delete('bad/id'), /Invalid inquiry id/)
  await assert.rejects(() => repo.deleteInquiryNote('bad/id', 'note_1'), /Invalid inquiry or note id/)
  assert.equal(dbAccessed, false)
})

test('mapTopicToDiscipline routes RADAR, E-ISP, and CALO topics to first-class disciplines', async () => {
  const { mapTopicToDiscipline, PROJECT_DISCIPLINES } = await import('../domain/operations')
  assert.ok(PROJECT_DISCIPLINES.includes('e-isp'))
  assert.ok(PROJECT_DISCIPLINES.includes('calo'))
  assert.equal(mapTopicToDiscipline('RADAR telemetry node'), 'radar')
  assert.equal(mapTopicToDiscipline('E-ISP billing & QRIS'), 'e-isp')
  assert.equal(mapTopicToDiscipline('CALO MoE public API'), 'calo')
  assert.equal(mapTopicToDiscipline('MikroTik BGP edge'), 'connect')
})

test('AdminRepository enforces owner anti-lockout and input validation', async () => {
  const {
    BOOTSTRAPPED_OWNER_EMAIL,
    canDeactivateAdmin,
    InMemoryOperationsAdapter,
  } = await import('../index')

  const provider = new InMemoryOperationsAdapter()
  const owner = await provider.admins.upsertAdmin({
    uid: 'uid_owner_01',
    email: BOOTSTRAPPED_OWNER_EMAIL,
    displayName: 'Reza Owner',
    role: 'owner',
    active: true,
  })
  assert.equal(owner.role, 'owner')
  assert.equal(canDeactivateAdmin(owner.email, false), false)
  assert.equal(canDeactivateAdmin(owner.email, true), true)

  await assert.rejects(
    () => provider.admins.setAdminActive(owner.uid, false),
    /Cannot deactivate the bootstrapped owner/,
  )
  // Upserting bootstrapped owner with active: false coerces active back to true (anti-lockout)
  const coercedOwner = await provider.admins.upsertAdmin({
    uid: owner.uid,
    email: BOOTSTRAPPED_OWNER_EMAIL,
    displayName: 'Reza Owner',
    role: 'owner',
    active: false,
  })
  assert.equal(coercedOwner.active, true)

  const staff = await provider.admins.upsertAdmin({
    uid: 'uid_staff_02',
    email: 'ops@avatar.net.id',
    displayName: 'Ops Engineer',
    role: 'admin',
    active: true,
  })
  assert.equal(canDeactivateAdmin(staff.email, false), true)
  await provider.admins.setAdminActive(staff.uid, false)
  const admins = await provider.admins.listAdmins()
  const fetchedStaff = admins.find((a) => a.uid === 'uid_staff_02')
  assert.equal(fetchedStaff?.active, false)
})

test('Zero-PII InquiryPublicStatus shadow tracks status updates without exposing PII', async () => {
  const {
    computeInquiryLookupHash,
    InMemoryOperationsAdapter,
    generateLookupToken,
    isValidLookupHash,
    validatePublicInquiryInput,
  } = await import('../index')

  const provider = new InMemoryOperationsAdapter()
  const validated = validatePublicInquiryInput({
    name: 'Dewi Lestari',
    email: 'dewi@rtnet.id',
    organization: 'RT/RW Net Harapan',
    category: 'project_proposal',
    topic: 'E-ISP QRIS Deployment',
    message: 'Need portable E-ISP billing for 320 subscribers across 2 MikroTik routers.',
    locale: 'id',
  })
  assert.equal(validated.ok, true)
  if (!validated.ok) return

  const token = generateLookupToken()
  const lookupHash = await computeInquiryLookupHash(validated.data.referenceCode, token)
  assert.equal(isValidLookupHash(lookupHash), true)

  await provider.inquiries.createPublicInquiry(validated.data, lookupHash)

  const initialShadow = await provider.inquiries.getPublicStatusByHash(lookupHash)
  assert.ok(initialShadow)
  assert.equal(initialShadow.statusLabel, 'Received')
  assert.equal(initialShadow.referenceCode, validated.data.referenceCode)
  assert.equal('email' in initialShadow, false)
  assert.equal('name' in initialShadow, false)
  assert.equal('message' in initialShadow, false)

  await provider.inquiries.update(validated.data.id, { status: 'reviewing' })
  const reviewingShadow = await provider.inquiries.getPublicStatusByHash(lookupHash)
  assert.equal(reviewingShadow?.statusLabel, 'Under Review')

  await provider.inquiries.update(validated.data.id, { status: 'accepted' })
  const acceptedShadow = await provider.inquiries.getPublicStatusByHash(lookupHash)
  assert.equal(acceptedShadow?.statusLabel, 'Active Project')

  assert.equal(await provider.inquiries.getPublicStatusByHash('short-invalid-hash'), null)
})

test('convertToProjectAtomically guarantees 1:1 idempotent conversion and rejects terminal rejected/archived inquiries', async () => {
  const {
    InMemoryOperationsAdapter,
    validatePublicInquiryInput,
  } = await import('../index')

  const provider = new InMemoryOperationsAdapter()
  const validated = validatePublicInquiryInput({
    name: 'Budi Santoso',
    email: 'budi@ispdesa.id',
    organization: 'Desa Fiber',
    category: 'project_proposal',
    topic: 'E-ISP Rollout',
    projectScope: 'Portable billing + RADAR discovery',
    message: 'Rolling out E-ISP across 3 rural MikroTik sites next month.',
    locale: 'id',
  })
  assert.equal(validated.ok, true)
  if (!validated.ok) return

  const inquiry = await provider.inquiries.create(validated.data)

  const firstConversion = await provider.inquiries.convertToProjectAtomically(inquiry, adminActor)
  assert.equal(firstConversion.alreadyConverted, false)
  assert.equal(firstConversion.project.sourceInquiryId, inquiry.id)
  assert.equal(firstConversion.project.discipline, 'e-isp')

  const updatedInquiry = await provider.inquiries.getById(inquiry.id)
  assert.equal(updatedInquiry?.status, 'accepted')

  const inquiryNotes = await provider.inquiries.listInquiryNotes(inquiry.id)
  assert.equal(inquiryNotes.some((n) => n.kind === 'status_change'), true)

  const projectActivities = await provider.projects.listProjectActivity(firstConversion.project.id)
  assert.equal(projectActivities.length, 1)

  // Replay conversion: must be strictly idempotent and return the same project without creating duplicates
  const replayConversion = await provider.inquiries.convertToProjectAtomically(inquiry, adminActor)
  assert.equal(replayConversion.alreadyConverted, true)
  assert.equal(replayConversion.project.id, firstConversion.project.id)

  const allProjects = await provider.projects.listProjects()
  assert.equal(allProjects.length, 1)

  // Rejected inquiry must not convert
  const rejectedInput = validatePublicInquiryInput({
    name: 'Spam Test',
    email: 'spam@example.com',
    category: 'contact',
    topic: 'General',
    message: 'Unqualified inquiry that will be rejected before conversion.',
    locale: 'en',
  })
  assert.equal(rejectedInput.ok, true)
  if (!rejectedInput.ok) return
  const rejectedInq = await provider.inquiries.create(rejectedInput.data)
  await provider.inquiries.update(rejectedInq.id, { status: 'rejected' })

  await assert.rejects(
    () => provider.inquiries.convertToProjectAtomically(rejectedInq, adminActor),
    /Cannot convert rejected inquiry/,
  )
})

