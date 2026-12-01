import test from 'node:test'
import assert from 'node:assert/strict'
import {
  computeProjectProgress,
  filterInquiries,
  filterProjects,
  InMemoryOperationsAdapter,
  isValidEntityId,
  mapTopicToDiscipline,
  validatePublicInquiryInput,
} from '../../../../packages/db/src/index'
import { SlidingWindowRateLimiter } from '../security/rate-limit'

const TEST_ACTOR = {
  uid: 'admin_test_01',
  email: 'ops@avatar.net.id',
  displayName: 'AVATAR Ops',
  role: 'owner' as const,
}

test('validatePublicInquiryInput rejects invalid email, short message, and filled honeypot', () => {
  const badEmail = validatePublicInquiryInput({
    name: 'Nadia',
    email: 'not-an-email',
    category: 'project_proposal',
    topic: 'RADAR',
    message: 'Need MikroTik analytics for 25 studio laptops.',
  })
  assert.equal(badEmail.ok, false)

  const shortMsg = validatePublicInquiryInput({
    name: 'Nadia',
    email: 'nadia@studio.id',
    category: 'contact',
    topic: 'CONNECT',
    message: 'hi',
  })
  assert.equal(shortMsg.ok, false)

  const bot = validatePublicInquiryInput({
    name: 'Bot',
    email: 'bot@spam.example',
    category: 'general',
    topic: 'General',
    message: 'Legit looking message with hidden honeypot field filled.',
    website: 'https://spam.example',
  })
  assert.equal(bot.ok, false)
})

test('validatePublicInquiryInput produces safe Firestore ID, reference code, and forced initial status', () => {
  const res = validatePublicInquiryInput({
    name: 'Raka Pratama',
    email: 'RAKA@KANTOR.ID',
    organization: 'Studio Selatan',
    category: 'project_proposal',
    topic: 'RADAR',
    projectScope: 'Self-hosted RADAR on office mini-PC',
    budgetRange: 'IDR 15–25M',
    timeline: '2 weeks',
    message: 'We run MikroTik RB5009 and want clean internal traffic visibility without DPI.',
    locale: 'id',
  })
  assert.equal(res.ok, true)
  if (!res.ok) return
  assert.equal(isValidEntityId(res.data.id), true)
  assert.match(res.data.referenceCode, /^AVT-\d{4}-[A-Z0-9]{4}$/)
  assert.equal(res.data.email, 'raka@kantor.id')
  assert.equal(res.data.status, 'new')
  assert.equal(res.data.priority, 'medium')
  assert.equal(res.data.assignedTo, '')
})

test('InMemoryOperationsAdapter supports inquiry workflow, private notes, and project/task lifecycle', async () => {
  const repo = new InMemoryOperationsAdapter()
  const validated = validatePublicInquiryInput({
    name: 'Dina Kusuma',
    email: 'dina@agency.id',
    organization: 'Karsa Collective',
    category: 'project_proposal',
    topic: 'CONNECT — Network',
    projectScope: 'VLAN isolation + MikroTik failover',
    message: 'Dual-ISP failover drops video calls twice a week and needs clean routing.',
    locale: 'en',
  })
  assert.equal(validated.ok, true)
  if (!validated.ok) return

  const created = await repo.inquiries.createPublicInquiry(validated.data)
  assert.equal(created.id, validated.data.id)

  await repo.inquiries.updateInquiry(created.id, {
    status: 'qualified',
    priority: 'high',
    assignedTo: 'Rezza',
  })
  const note = await repo.inquiries.addInquiryNote(
    created.id,
    { kind: 'follow_up', content: 'Schedule router config review call', dueDate: '2026-12-10' },
    TEST_ACTOR,
  )
  await repo.inquiries.toggleInquiryNoteComplete(created.id, note.id, true)

  const inquiries = await repo.inquiries.listInquiries()
  assert.equal(inquiries.length, 1)
  assert.equal(inquiries[0].status, 'qualified')
  assert.equal(inquiries[0].priority, 'high')
  assert.equal(inquiries[0].assignedTo, 'Rezza')
  // Private notes are isolated from inquiry record
  assert.equal('notes' in inquiries[0], false)

  const notes = await repo.inquiries.listInquiryNotes(created.id)
  assert.equal(notes.length, 1)
  assert.equal(notes[0].completed, true)

  // Convert inquiry into a tracked project
  const project = await repo.projects.createProject(
    {
      title: 'Karsa VLAN & Failover',
      clientName: inquiries[0].organization,
      discipline: mapTopicToDiscipline(inquiries[0].topic),
      status: 'active',
      priority: 'high',
      sourceInquiryId: inquiries[0].id,
      targetDate: '2026-12-20',
    },
    TEST_ACTOR,
  )
  assert.equal(project.discipline, 'connect')

  const m1 = await repo.projects.createProjectTask(
    project.id,
    { kind: 'milestone', title: 'Audit RB5009 routing table', status: 'done', dueDate: '2026-12-05' },
    TEST_ACTOR,
  )
  await repo.projects.createProjectTask(
    project.id,
    { kind: 'task', title: 'Configure dual-WAN recursive failover', status: 'in_progress', dueDate: '2026-11-20' },
    TEST_ACTOR,
  )
  await repo.projects.addProjectActivity(project.id, 'Initial MikroTik backup exported.', TEST_ACTOR)

  const tasks = await repo.projects.listProjectTasks(project.id)
  const progress = computeProjectProgress(tasks, '2026-12-01')
  assert.equal(progress.total, 2)
  assert.equal(progress.done, 1)
  assert.equal(progress.milestonesTotal, 1)
  assert.equal(progress.milestonesDone, 1)
  assert.equal(progress.overdue, 1)
  assert.equal(progress.percent, 50)

  await repo.projects.updateProjectTask(project.id, m1.id, { status: 'review' })
  const updatedTasks = await repo.projects.listProjectTasks(project.id)
  assert.equal(updatedTasks.find((t) => t.id === m1.id)?.status, 'review')

  const filteredInq = filterInquiries(inquiries, { status: 'open', search: 'karsa' })
  assert.equal(filteredInq.length, 1)
  const filteredPrj = filterProjects(await repo.projects.listProjects(), { discipline: 'connect' })
  assert.equal(filteredPrj.length, 1)
})

test('SlidingWindowRateLimiter enforces request cap and recovers after window expiry', () => {
  const limiter = new SlidingWindowRateLimiter(2, 60_000)
  const t0 = 1_000_000
  assert.equal(limiter.check('1.2.3.4', t0).allowed, true)
  assert.equal(limiter.check('1.2.3.4', t0 + 1000).allowed, true)
  const blocked = limiter.check('1.2.3.4', t0 + 2000)
  assert.equal(blocked.allowed, false)
  assert.ok(blocked.retryAfterSeconds >= 58)
  assert.equal(limiter.check('1.2.3.4', t0 + 61_000).allowed, true)
})
