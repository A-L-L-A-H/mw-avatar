import assert from 'node:assert/strict'
import test from 'node:test'
import {
  buildQrisPayload,
  buildQrisVisualMatrix,
  buildRouterOsCommand,
  buildWhatsAppBillingMessage,
  computeCrc16Ccitt,
  createEispSeedState,
  createQrisCheckout,
  executePendingJobs,
  exportRouterOsBundle,
  generateMonthlyInvoices,
  isolateAllOverdue,
  queueSubscriberAction,
  resolveQrisCheckout,
  syncRoutersFromRadar,
} from './eisp-engine'

test('buildQrisPayload emits spec-compliant EMVCo string with valid CRC16-CCITT', () => {
  const payload = buildQrisPayload('AVATAR NET 06S', 'JAKARTA', 165000, 'QRIS-1201-001')
  assert.ok(payload.startsWith('000201010212'))
  assert.ok(payload.includes('5406165000'))
  assert.ok(payload.includes('5802ID'))

  const body = payload.slice(0, -4)
  const crc = payload.slice(-4)
  assert.equal(crc, computeCrc16Ccitt(body))
})

test('buildQrisVisualMatrix returns a deterministic 25x25 matrix with intact finder corners', () => {
  const payload = buildQrisPayload('AVATAR NET', 'JAKARTA', 265000, 'QRIS-TEST')
  const m1 = buildQrisVisualMatrix(payload)
  const m2 = buildQrisVisualMatrix(payload)
  assert.equal(m1.length, 25)
  assert.equal(m1[0].length, 25)
  assert.deepEqual(m1, m2)
  // Top-left 7x7 finder border & 3x3 center
  assert.equal(m1[0][0], true)
  assert.equal(m1[3][3], true)
  assert.equal(m1[1][1], false)
})

test('QRIS PAID confirmation automatically restores an ISOLATED subscriber via AUTO_QRIS job', () => {
  const now = new Date('2026-12-01T08:00:00.000Z')
  const state = createEispSeedState('rtrw-3pop', now)

  // sub-02 is seeded ISOLATED with OVERDUE invoice INV-2026-12-002
  const inv = state.invoices.find((i) => i.subscriberId === 'sub-02')
  assert.ok(inv)
  assert.equal(inv.status, 'OVERDUE')

  const { session } = createQrisCheckout(state, inv.id, now)
  assert.equal(session.status, 'PENDING')

  const { autoRestoreJob, snapshot } = resolveQrisCheckout(state, session.refId, 'PAID', now)
  assert.ok(autoRestoreJob)
  assert.equal(autoRestoreJob.action, 'RESTORE')
  assert.equal(autoRestoreJob.trigger, 'AUTO_QRIS')
  assert.equal(autoRestoreJob.status, 'EXECUTED')

  const restoredSub = snapshot.subscribers.find((s) => s.id === 'sub-02')
  assert.equal(restoredSub?.status, 'ACTIVE')

  const paidInv = snapshot.invoices.find((i) => i.id === inv.id)
  assert.equal(paidInv?.status, 'PAID')
})

test('syncRoutersFromRadar imports discovered router clients and generateMonthlyInvoices bills them', () => {
  const now = new Date('2026-12-01T09:00:00.000Z')
  const state = createEispSeedState('rtrw-3pop', now)
  const initialCount = state.subscribers.length

  const { addedCount, snapshot: afterSync } = syncRoutersFromRadar(state, undefined, now)
  assert.equal(addedCount, 3)
  assert.equal(afterSync.summary.pendingDiscovery, 0)
  assert.equal(afterSync.subscribers.length, initialCount + 3)

  const { createdCount, snapshot: afterBill } = generateMonthlyInvoices(state, now)
  assert.equal(createdCount, 3)
  assert.equal(afterBill.invoices.length, state.subscribers.length)
})

test('batch overdue isolation and queued execution update statuses and export clean RouterOS script', () => {
  const now = new Date('2026-12-01T10:00:00.000Z')
  const state = createEispSeedState('tanggal-20', now)

  const { count, snapshot: queuedSnap } = isolateAllOverdue(state, false, now)
  assert.ok(count >= 2)
  assert.equal(queuedSnap.summary.queuedJobsCount, count)

  const { executedCount, snapshot: execSnap } = executePendingJobs(state, now)
  assert.equal(executedCount, count)
  assert.equal(execSnap.summary.queuedJobsCount, 0)

  const script = exportRouterOsBundle(state, now)
  assert.ok(script.includes('/ppp secret set') || script.includes('/ip hotspot user set'))
})

test('buildRouterOsCommand strips shell/RouterOS injection tokens and WhatsApp builder formats polite receipt', () => {
  const cmd = buildRouterOsCommand('evil"; /system reboot; #', 'pppoe', 'ISOLATE', 'pppoe-20m', 'ISOLIR-HALUS')
  assert.ok(!cmd.includes('"; /system'))

  const state = createEispSeedState('rtrw-3pop', new Date('2026-12-01T10:00:00.000Z'))
  const unpaid = state.invoices.find((i) => i.status === 'OVERDUE')!
  const msg = buildWhatsAppBillingMessage(unpaid, 'id', 'QRIS-1201-011')
  assert.ok(msg.includes('QRIS-1201-011'))
  assert.ok(msg.includes('AVATAR E-ISP'))

  // Queue manual restore check
  const { job } = queueSubscriberAction(state, 'sub-02', 'RESTORE', false)
  assert.equal(job.status, 'QUEUED')
})
