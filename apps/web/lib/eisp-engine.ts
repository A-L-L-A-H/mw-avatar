import type { Locale } from './i18n'

export type EispPresetId = 'rtrw-3pop' | 'kos-hotspot' | 'tanggal-20'
export type EispAccessType = 'pppoe' | 'hotspot' | 'dhcp'
export type EispSubscriberStatus = 'ACTIVE' | 'ISOLATED'
export type EispInvoiceStatus = 'UNPAID' | 'OVERDUE' | 'PAID'
export type EispQrisStatus = 'PENDING' | 'PAID' | 'FAILED' | 'EXPIRED'
export type EispJobAction = 'ISOLATE' | 'RESTORE' | 'SYNC_PROFILE'
export type EispJobTrigger = 'MANUAL' | 'AUTO_QRIS' | 'AUTO_CASH' | 'BATCH_OVERDUE'
export type EispJobStatus = 'QUEUED' | 'EXECUTED'
export type EispPaymentMethod = 'QRIS' | 'CASH' | 'TRANSFER'
export type EispErrorCode =
  | 'NOT_FOUND'
  | 'DUPLICATE_PAYMENT_CONFLICT'
  | 'STALE_BATCH_SNAPSHOT'
  | 'INVALID_INPUT'

export class EispDomainError extends Error {
  readonly code: EispErrorCode

  constructor(code: EispErrorCode, message: string) {
    super(message)
    this.name = 'EispDomainError'
    this.code = code
  }
}

export interface EispDiscoveredClient {
  username: string
  routerId: string
  routerName: string
  accessType: EispAccessType
  ip: string
  mac: string
  profile: string
}

export interface EispRouterNode {
  id: string
  name: string
  host: string
  mode: 'pppoe' | 'hotspot' | 'hybrid'
  discovered: number
  mapped: number
  lastSyncAt: string
  online: boolean
  pendingDiscovered: EispDiscoveredClient[]
}

export interface EispBillingPlan {
  id: string
  name: string
  profile: string
  isolateProfile: string
  priceIdr: number
  bandwidth: string
}

export interface EispSubscriber {
  id: string
  name: string
  username: string
  accessType: EispAccessType
  routerId: string
  routerName: string
  ip: string
  mac: string
  planId: string
  planName: string
  priceIdr: number
  dueDay: number
  phone: string
  status: EispSubscriberStatus
}

export interface EispInvoice {
  id: string
  subscriberId: string
  subscriber: string
  username: string
  routerId: string
  routerName: string
  period: string
  amountIdr: number
  dueDate: string
  status: EispInvoiceStatus
  paidAt?: string
  qrisRef?: string
  paymentMethod?: EispPaymentMethod
  mdrFeeIdr?: number
  netAmountIdr?: number
  collectedBy?: string
  cashSettledAt?: string
  settlementBatchId?: string
}

export interface EispQrisSession {
  refId: string
  invoiceId: string
  subscriberId: string
  merchantName: string
  amountIdr: number
  payload: string
  status: EispQrisStatus
  createdAt: string
  expiresAt: string
  resolvedAt?: string
}

export interface EispExecutionJob {
  id: string
  routerId: string
  routerName: string
  subscriberId: string
  username: string
  accessType: EispAccessType
  action: EispJobAction
  trigger: EispJobTrigger
  command: string
  status: EispJobStatus
  createdAt: string
  executedAt?: string
}

export interface EispSummary {
  routerCount: number
  subscriberCount: number
  activeCount: number
  isolatedCount: number
  pendingDiscovery: number
  collectedIdr: number
  outstandingIdr: number
  overdueCount: number
  queuedJobsCount: number
  executedJobsCount: number
  qrisCollectedIdr: number
  cashCollectedIdr: number
  cashUnsettledIdr: number
  totalMdrFeeIdr: number
  netCollectedIdr: number
}

export interface EispBatchIsolirPreview {
  batchSnapshotToken: string
  affectedCount: number
  affectedSubscribers: Array<{
    subscriberId: string
    name: string
    username: string
    routerName: string
    accessType: EispAccessType
    overdueAmountIdr: number
  }>
  forwardScript: string
  rollbackScript: string
  generatedAt: string
}

export interface EispSnapshot {
  preset: EispPresetId
  period: string
  merchant: string
  updatedAt: string
  summary: EispSummary
  routers: EispRouterNode[]
  plans: EispBillingPlan[]
  subscribers: EispSubscriber[]
  invoices: EispInvoice[]
  qrisSessions: EispQrisSession[]
  jobs: EispExecutionJob[]
}

export interface EispState {
  preset: EispPresetId
  period: string
  merchant: string
  seq: number
  routers: EispRouterNode[]
  plans: EispBillingPlan[]
  subscribers: EispSubscriber[]
  invoices: EispInvoice[]
  qrisSessions: EispQrisSession[]
  jobs: EispExecutionJob[]
}

export const EISP_PRESET_LABELS: Record<
  EispPresetId,
  { id: string; en: string; descId: string; descEn: string }
> = {
  'rtrw-3pop': {
    id: 'RT/RW Net 3 POP MikroTik',
    en: '3-POP Community ISP',
    descId: '3 router POP aktif, campuran PPPoE & Hotspot, ada 2 akun baru terbaca RADAR + 1 pelanggan terisolir siap tes QRIS auto-buka.',
    descEn: '3 live MikroTik POPs, PPPoE & Hotspot mix, 2 new RADAR discoveries + 1 isolated account ready to test QRIS auto-restore.',
  },
  'kos-hotspot': {
    id: 'Kos & Hotspot Kampus',
    en: 'Boarding House & Hotspot',
    descId: '2 router hotspot + DHCP kamar kos, cocok buat simulasi tagihan cepat & isolir halus tanpa ribut.',
    descEn: '2 hotspot & room DHCP routers designed for fast monthly billing and humane isolation.',
  },
  'tanggal-20': {
    id: 'Siklus Jatuh Tempo Tgl 20',
    en: '20th Due-Date Rush',
    descId: 'Hari puncak tagihan: 3 akun lewat jatuh tempo siap dicoba isolir massal atau langsung dibayar via QRIS.',
    descEn: 'Billing peak day: 3 overdue accounts ready for batch isolation or instant QRIS settlement.',
  },
}

export function sanitizeRouterToken(raw: string, fallback: string): string {
  const cleaned = raw
    .trim()
    .replace(/[^a-zA-Z0-9._@-]/g, '')
    .slice(0, 64)
  return cleaned || fallback
}

/**
 * Computes EMVCo / ISO-13239 CRC-16/CCITT-FALSE (poly 0x1021, init 0xFFFF).
 */
export function computeCrc16Ccitt(input: string): string {
  let crc = 0xffff
  for (let i = 0; i < input.length; i++) {
    crc ^= (input.charCodeAt(i) & 0xff) << 8
    for (let bit = 0; bit < 8; bit++) {
      if ((crc & 0x8000) !== 0) {
        crc = ((crc << 1) ^ 0x1021) & 0xffff
      } else {
        crc = (crc << 1) & 0xffff
      }
    }
  }
  return crc.toString(16).toUpperCase().padStart(4, '0')
}

function emvTag(id: string, value: string): string {
  return `${id}${String(value.length).padStart(2, '0')}${value}`
}

/**
 * Generates a spec-formatted EMVCo QRIS dynamic payload string with valid CRC16 checksum.
 */
export function buildQrisPayload(
  merchantName: string,
  merchantCity: string,
  amountIdr: number,
  refId: string,
): string {
  const cleanName = (merchantName.trim().toUpperCase() || 'AVATAR E-ISP').slice(0, 25)
  const cleanCity = (merchantCity.trim().toUpperCase() || 'JAKARTA').slice(0, 15)
  const cleanRef = sanitizeRouterToken(refId, 'EISP001').slice(0, 20)
  const amount = String(Math.max(1000, Math.round(amountIdr)))

  const merchantAccount =
    emvTag('00', 'ID.CO.QRIS.WWW') +
    emvTag('01', '936009140000060001') +
    emvTag('03', 'UMI')
  const additionalData = emvTag('01', cleanRef)

  const body =
    emvTag('00', '01') +
    emvTag('01', '12') +
    emvTag('26', merchantAccount) +
    emvTag('52', '4814') +
    emvTag('53', '360') +
    emvTag('54', amount) +
    emvTag('58', 'ID') +
    emvTag('59', cleanName) +
    emvTag('60', cleanCity) +
    emvTag('62', additionalData) +
    '6304'

  return body + computeCrc16Ccitt(body)
}

/**
 * Generates a deterministic 25x25 QR-style binary matrix for crisp local SVG rendering
 * (includes authentic 7x7 finder corners, timing patterns, alignment square, and seeded payload modules).
 */
export function buildQrisVisualMatrix(payload: string): boolean[][] {
  const size = 25
  const grid: boolean[][] = Array.from({ length: size }, () => Array<boolean>(size).fill(false))
  const reserved: boolean[][] = Array.from({ length: size }, () => Array<boolean>(size).fill(false))

  const placeFinder = (top: number, left: number) => {
    for (let r = -1; r <= 7; r++) {
      for (let c = -1; c <= 7; c++) {
        const rr = top + r
        const cc = left + c
        if (rr < 0 || rr >= size || cc < 0 || cc >= size) continue
        reserved[rr][cc] = true
        if (r === -1 || r === 7 || c === -1 || c === 7) {
          grid[rr][cc] = false
        } else if (r === 0 || r === 6 || c === 0 || c === 6) {
          grid[rr][cc] = true
        } else if (r >= 2 && r <= 4 && c >= 2 && c <= 4) {
          grid[rr][cc] = true
        } else {
          grid[rr][cc] = false
        }
      }
    }
  }

  placeFinder(0, 0)
  placeFinder(0, size - 7)
  placeFinder(size - 7, 0)

  // Alignment square (18, 18)
  for (let r = -2; r <= 2; r++) {
    for (let c = -2; c <= 2; c++) {
      const rr = 18 + r
      const cc = 18 + c
      reserved[rr][cc] = true
      grid[rr][cc] = Math.abs(r) === 2 || Math.abs(c) === 2 || (r === 0 && c === 0)
    }
  }

  // Timing tracks
  for (let i = 8; i < size - 8; i++) {
    reserved[6][i] = true
    reserved[i][6] = true
    grid[6][i] = i % 2 === 0
    grid[i][6] = i % 2 === 0
  }

  // Deterministic PRNG seeded by EMVCo payload
  let hash = 2166136261
  for (let i = 0; i < payload.length; i++) {
    hash ^= payload.charCodeAt(i)
    hash = Math.imul(hash, 16777619) >>> 0
  }

  for (let r = 0; r < size; r++) {
    for (let c = 0; c < size; c++) {
      if (reserved[r][c]) continue
      hash ^= (r * 31 + c * 17) & 0xff
      hash = Math.imul(hash, 16777619) >>> 0
      grid[r][c] = ((hash >>> 13) & 1) === 1
    }
  }

  return grid
}

/**
 * Generates a sanitized RouterOS v7 command for PPPoE, Hotspot, or DHCP isolation/restoration.
 */
export function buildRouterOsCommand(
  username: string,
  accessType: EispAccessType,
  action: EispJobAction,
  planProfile: string,
  isolateProfile: string,
): string {
  const u = sanitizeRouterToken(username, 'subscriber')
  const plan = sanitizeRouterToken(planProfile, 'pppoe-20m')
  const iso = sanitizeRouterToken(isolateProfile, 'ISOLIR-HALUS')

  if (accessType === 'hotspot') {
    const target = action === 'ISOLATE' ? iso : plan
    return `/ip hotspot user set [find name="${u}"] profile="${target}"; /ip hotspot active remove [find user="${u}"]`
  }
  if (accessType === 'dhcp') {
    if (action === 'ISOLATE') {
      return `/ip firewall address-list add list=EISP_ISOLIR address=[/ip dhcp-server lease get [find host-name="${u}"] address] comment="E-ISP:${u}"`
    }
    return `/ip firewall address-list remove [find list=EISP_ISOLIR comment="E-ISP:${u}"]`
  }
  const target = action === 'ISOLATE' ? iso : plan
  return `/ppp secret set [find name="${u}"] profile="${target}"; /ppp active remove [find name="${u}"]`
}

export function formatIdr(amount: number): string {
  return `Rp ${Math.round(amount).toLocaleString('id-ID')}`
}

/**
 * Generates polite, humane, AVATAR-toned WhatsApp billing notices & paid receipts.
 */
export function buildWhatsAppBillingMessage(
  invoice: EispInvoice,
  locale: Locale,
  qrisRef?: string,
): string {
  const nominal = formatIdr(invoice.amountIdr)
  if (invoice.status === 'PAID') {
    return locale === 'id'
      ? [
          `Assalamualaikum / Halo Kak ${invoice.subscriber},`,
          `Terima kasih banyak — pembayaran internet periode ${invoice.period} sudah kami terima dengan aman.`,
          ``,
          `No. Tagihan : ${invoice.id}`,
          `Akun Router : ${invoice.username} (${invoice.routerName})`,
          `Nominal     : ${nominal}`,
          `Status      : LUNAS${qrisRef ? ` (${qrisRef})` : ''}`,
          ``,
          `Jalur internet aktif penuh. Kalau sinyal terasa aneh, langsung colek kami ya. Sehat & lancar terus rezekinya!`,
          `— AVATAR E-ISP · 06°S`,
        ].join('\n')
      : [
          `Hi ${invoice.subscriber},`,
          `Thank you — your internet payment for ${invoice.period} is confirmed.`,
          ``,
          `Invoice : ${invoice.id}`,
          `Account : ${invoice.username} (${invoice.routerName})`,
          `Amount  : ${nominal}`,
          `Status  : PAID${qrisRef ? ` (${qrisRef})` : ''}`,
          ``,
          `Your line is wide open. Ping us anytime if the Wi-Fi acts moody.`,
          `— AVATAR E-ISP · 06°S`,
        ].join('\n')
  }

  return locale === 'id'
    ? [
        `Assalamualaikum / Halo Kak ${invoice.subscriber},`,
        `Izin mengingatkan secara halus nih untuk tagihan internet periode ${invoice.period}:`,
        ``,
        `No. Tagihan : ${invoice.id}`,
        `Akun Router : ${invoice.username}`,
        `Nominal     : ${nominal}`,
        `Jatuh Tempo : ${invoice.dueDate}`,
        qrisRef ? `Ref QRIS    : ${qrisRef}` : null,
        ``,
        `Pembayaran bisa langsung scan QRIS terlampir — begitu masuk, jalur otomatis nyala kembali tanpa nunggu admin bangun tidur. Terima kasih banyak atas kepercayaannya!`,
        `— AVATAR E-ISP · 06°S`,
      ]
        .filter((line): line is string => line !== null)
        .join('\n')
    : [
        `Hi ${invoice.subscriber},`,
        `Friendly heads-up for your ${invoice.period} internet bill:`,
        ``,
        `Invoice  : ${invoice.id}`,
        `Account  : ${invoice.username}`,
        `Amount   : ${nominal}`,
        `Due Date : ${invoice.dueDate}`,
        qrisRef ? `QRIS Ref : ${qrisRef}` : null,
        ``,
        `Scan the attached QRIS code anytime — the moment it clears, your router profile reopens automatically. Appreciate your trust!`,
        `— AVATAR E-ISP · 06°S`,
      ]
        .filter((line): line is string => line !== null)
        .join('\n')
}

export function createEispSeedState(
  preset: EispPresetId = 'rtrw-3pop',
  now: Date = new Date(),
): EispState {
  const period = `${now.getUTCFullYear()}-${String(now.getUTCMonth() + 1).padStart(2, '0')}`
  const ts = now.toISOString()

  const plans: EispBillingPlan[] = [
    {
      id: 'plan-home-20',
      name: 'Rumahan 20M',
      profile: 'pppoe-20m',
      isolateProfile: 'ISOLIR-HALUS',
      priceIdr: 165000,
      bandwidth: '20 Mbps',
    },
    {
      id: 'plan-home-50',
      name: 'Keluarga 50M',
      profile: 'pppoe-50m',
      isolateProfile: 'ISOLIR-HALUS',
      priceIdr: 265000,
      bandwidth: '50 Mbps',
    },
    {
      id: 'plan-warung-100',
      name: 'Usaha & Warung 100M',
      profile: 'pppoe-100m',
      isolateProfile: 'ISOLIR-HALUS',
      priceIdr: 450000,
      bandwidth: '100 Mbps',
    },
  ]

  if (preset === 'kos-hotspot') {
    return {
      preset,
      period,
      merchant: 'AVATAR KOS-NET 06S',
      seq: 10,
      plans,
      routers: [
        {
          id: 'kos-blok-a',
          name: 'KOS-BLOK-A-HAP',
          host: '10.88.1.1',
          mode: 'hotspot',
          discovered: 4,
          mapped: 3,
          lastSyncAt: ts,
          online: true,
          pendingDiscovered: [
            {
              username: 'hs-kamar-14',
              routerId: 'kos-blok-a',
              routerName: 'KOS-BLOK-A-HAP',
              accessType: 'hotspot',
              ip: '10.88.1.44',
              mac: '48:A9:8A:88:14:01',
              profile: 'pppoe-20m',
            },
          ],
        },
        {
          id: 'kos-blok-b',
          name: 'KOS-BLOK-B-HEX',
          host: '10.88.2.1',
          mode: 'hybrid',
          discovered: 3,
          mapped: 2,
          lastSyncAt: ts,
          online: true,
          pendingDiscovered: [
            {
              username: 'dhcp-kamar-22',
              routerId: 'kos-blok-b',
              routerName: 'KOS-BLOK-B-HEX',
              accessType: 'dhcp',
              ip: '10.88.2.22',
              mac: 'D4:CA:6D:88:22:09',
              profile: 'pppoe-20m',
            },
          ],
        },
      ],
      subscribers: [
        {
          id: 'sub-k1',
          name: 'Kamar 01 · Raka',
          username: 'hs-kamar-01',
          accessType: 'hotspot',
          routerId: 'kos-blok-a',
          routerName: 'KOS-BLOK-A-HAP',
          ip: '10.88.1.11',
          mac: 'A8:51:AB:88:01:11',
          planId: 'plan-home-20',
          planName: 'Rumahan 20M',
          priceIdr: 165000,
          dueDay: 5,
          phone: '6281299000101',
          status: 'ACTIVE',
        },
        {
          id: 'sub-k2',
          name: 'Kamar 07 · Nadia',
          username: 'hs-kamar-07',
          accessType: 'hotspot',
          routerId: 'kos-blok-a',
          routerName: 'KOS-BLOK-A-HAP',
          ip: '10.88.1.17',
          mac: 'B0:6E:BF:88:07:17',
          planId: 'plan-home-20',
          planName: 'Rumahan 20M',
          priceIdr: 165000,
          dueDay: 5,
          phone: '6281299000107',
          status: 'ISOLATED',
        },
        {
          id: 'sub-k3',
          name: 'Kamar 11 · Fajar',
          username: 'hs-kamar-11',
          accessType: 'hotspot',
          routerId: 'kos-blok-a',
          routerName: 'KOS-BLOK-A-HAP',
          ip: '10.88.1.21',
          mac: 'D4:3D:7E:88:11:21',
          planId: 'plan-home-50',
          planName: 'Keluarga 50M',
          priceIdr: 265000,
          dueDay: 10,
          phone: '6281299000111',
          status: 'ACTIVE',
        },
        {
          id: 'sub-k4',
          name: 'Kantin Depan · Mbak Yuni',
          username: 'pppoe-kantin-yuni',
          accessType: 'pppoe',
          routerId: 'kos-blok-b',
          routerName: 'KOS-BLOK-B-HEX',
          ip: '10.88.2.10',
          mac: '7C:2E:BD:88:10:10',
          planId: 'plan-warung-100',
          planName: 'Usaha & Warung 100M',
          priceIdr: 450000,
          dueDay: 5,
          phone: '6281299000210',
          status: 'ACTIVE',
        },
        {
          id: 'sub-k5',
          name: 'Kamar 19 · Bagas',
          username: 'dhcp-kamar-19',
          accessType: 'dhcp',
          routerId: 'kos-blok-b',
          routerName: 'KOS-BLOK-B-HEX',
          ip: '10.88.2.19',
          mac: 'BC:A6:32:88:19:19',
          planId: 'plan-home-20',
          planName: 'Rumahan 20M',
          priceIdr: 165000,
          dueDay: 5,
          phone: '6281299000219',
          status: 'ACTIVE',
        },
      ],
      invoices: [
        {
          id: `INV-${period}-K01`,
          subscriberId: 'sub-k1',
          subscriber: 'Kamar 01 · Raka',
          username: 'hs-kamar-01',
          routerId: 'kos-blok-a',
          routerName: 'KOS-BLOK-A-HAP',
          period,
          amountIdr: 165000,
          dueDate: `${period}-05`,
          status: 'PAID',
          paidAt: ts,
        },
        {
          id: `INV-${period}-K02`,
          subscriberId: 'sub-k2',
          subscriber: 'Kamar 07 · Nadia',
          username: 'hs-kamar-07',
          routerId: 'kos-blok-a',
          routerName: 'KOS-BLOK-A-HAP',
          period,
          amountIdr: 165000,
          dueDate: `${period}-05`,
          status: 'OVERDUE',
        },
        {
          id: `INV-${period}-K03`,
          subscriberId: 'sub-k3',
          subscriber: 'Kamar 11 · Fajar',
          username: 'hs-kamar-11',
          routerId: 'kos-blok-a',
          routerName: 'KOS-BLOK-A-HAP',
          period,
          amountIdr: 265000,
          dueDate: `${period}-10`,
          status: 'UNPAID',
        },
        {
          id: `INV-${period}-K04`,
          subscriberId: 'sub-k4',
          subscriber: 'Kantin Depan · Mbak Yuni',
          username: 'pppoe-kantin-yuni',
          routerId: 'kos-blok-b',
          routerName: 'KOS-BLOK-B-HEX',
          period,
          amountIdr: 450000,
          dueDate: `${period}-05`,
          status: 'OVERDUE',
        },
        {
          id: `INV-${period}-K05`,
          subscriberId: 'sub-k5',
          subscriber: 'Kamar 19 · Bagas',
          username: 'dhcp-kamar-19',
          routerId: 'kos-blok-b',
          routerName: 'KOS-BLOK-B-HEX',
          period,
          amountIdr: 165000,
          dueDate: `${period}-05`,
          status: 'PAID',
          paidAt: ts,
        },
      ],
      qrisSessions: [],
      jobs: [],
    }
  }

  const overdueMode = preset === 'tanggal-20'
  return {
    preset,
    period,
    merchant: 'AVATAR NET 06S',
    seq: 10,
    plans,
    routers: [
      {
        id: 'pop-utara',
        name: 'POP-UTARA-RB4011',
        host: '10.60.1.1',
        mode: 'pppoe',
        discovered: 4,
        mapped: 3,
        lastSyncAt: ts,
        online: true,
        pendingDiscovered: [
          {
            username: 'pppoe-bu-sari',
            routerId: 'pop-utara',
            routerName: 'POP-UTARA-RB4011',
            accessType: 'pppoe',
            ip: '10.60.1.44',
            mac: '48:A9:8A:21:09:AA',
            profile: 'pppoe-20m',
          },
        ],
      },
      {
        id: 'pop-selatan',
        name: 'POP-SELATAN-HAP',
        host: '10.60.2.1',
        mode: 'hybrid',
        discovered: 3,
        mapped: 2,
        lastSyncAt: ts,
        online: true,
        pendingDiscovered: [
          {
            username: 'hs-kopi-teras',
            routerId: 'pop-selatan',
            routerName: 'POP-SELATAN-HAP',
            accessType: 'hotspot',
            ip: '10.60.2.88',
            mac: 'D4:CA:6D:91:33:1B',
            profile: 'pppoe-50m',
          },
        ],
      },
      {
        id: 'pop-barat',
        name: 'POP-BARAT-CCR2004',
        host: '10.60.3.1',
        mode: 'pppoe',
        discovered: 2,
        mapped: 1,
        lastSyncAt: ts,
        online: true,
        pendingDiscovered: [
          {
            username: 'pppoe-klinik-sehat',
            routerId: 'pop-barat',
            routerName: 'POP-BARAT-CCR2004',
            accessType: 'pppoe',
            ip: '10.60.3.14',
            mac: 'E4:8D:8C:30:14:9F',
            profile: 'pppoe-100m',
          },
        ],
      },
    ],
    subscribers: [
      {
        id: 'sub-01',
        name: 'Warung Kopi Pojok',
        username: 'pppoe-kopi-pojok',
        accessType: 'pppoe',
        routerId: 'pop-utara',
        routerName: 'POP-UTARA-RB4011',
        ip: '10.60.1.12',
        mac: 'A8:51:AB:10:11:12',
        planId: 'plan-warung-100',
        planName: 'Usaha & Warung 100M',
        priceIdr: 450000,
        dueDay: 20,
        phone: '6281234001001',
        status: 'ACTIVE',
      },
      {
        id: 'sub-02',
        name: 'Pak Hendra RT 04',
        username: 'pppoe-hendra-04',
        accessType: 'pppoe',
        routerId: 'pop-utara',
        routerName: 'POP-UTARA-RB4011',
        ip: '10.60.1.18',
        mac: 'B0:6E:BF:22:33:18',
        planId: 'plan-home-20',
        planName: 'Rumahan 20M',
        priceIdr: 165000,
        dueDay: 20,
        phone: '6281234001002',
        status: 'ISOLATED',
      },
      {
        id: 'sub-03',
        name: 'Studio Sablon Mas Dimas',
        username: 'pppoe-dimas-sablon',
        accessType: 'pppoe',
        routerId: 'pop-utara',
        routerName: 'POP-UTARA-RB4011',
        ip: '10.60.1.23',
        mac: 'D4:3D:7E:44:55:23',
        planId: 'plan-home-50',
        planName: 'Keluarga 50M',
        priceIdr: 265000,
        dueDay: 20,
        phone: '6281234001003',
        status: 'ACTIVE',
      },
      {
        id: 'sub-04',
        name: 'Kos Putri Melati',
        username: 'hs-kos-melati',
        accessType: 'hotspot',
        routerId: 'pop-selatan',
        routerName: 'POP-SELATAN-HAP',
        ip: '10.60.2.15',
        mac: '7C:2E:BD:66:77:15',
        planId: 'plan-warung-100',
        planName: 'Usaha & Warung 100M',
        priceIdr: 450000,
        dueDay: 20,
        phone: '6281234001004',
        status: 'ACTIVE',
      },
      {
        id: 'sub-05',
        name: 'Bengkel Kang Asep',
        username: 'pppoe-asep-motor',
        accessType: 'pppoe',
        routerId: 'pop-selatan',
        routerName: 'POP-SELATAN-HAP',
        ip: '10.60.2.29',
        mac: 'BC:A6:32:88:99:29',
        planId: 'plan-home-20',
        planName: 'Rumahan 20M',
        priceIdr: 165000,
        dueDay: 20,
        phone: '6281234001005',
        status: 'ACTIVE',
      },
      {
        id: 'sub-06',
        name: 'Apotek Berkah Barat',
        username: 'pppoe-apotek-berkah',
        accessType: 'pppoe',
        routerId: 'pop-barat',
        routerName: 'POP-BARAT-CCR2004',
        ip: '10.60.3.10',
        mac: 'CC:2D:E0:10:03:10',
        planId: 'plan-home-50',
        planName: 'Keluarga 50M',
        priceIdr: 265000,
        dueDay: 20,
        phone: '6281234001006',
        status: 'ACTIVE',
      },
    ],
    invoices: [
      {
        id: `INV-${period}-001`,
        subscriberId: 'sub-01',
        subscriber: 'Warung Kopi Pojok',
        username: 'pppoe-kopi-pojok',
        routerId: 'pop-utara',
        routerName: 'POP-UTARA-RB4011',
        period,
        amountIdr: 450000,
        dueDate: `${period}-20`,
        status: 'PAID',
        paidAt: ts,
      },
      {
        id: `INV-${period}-002`,
        subscriberId: 'sub-02',
        subscriber: 'Pak Hendra RT 04',
        username: 'pppoe-hendra-04',
        routerId: 'pop-utara',
        routerName: 'POP-UTARA-RB4011',
        period,
        amountIdr: 165000,
        dueDate: `${period}-10`,
        status: 'OVERDUE',
      },
      {
        id: `INV-${period}-003`,
        subscriberId: 'sub-03',
        subscriber: 'Studio Sablon Mas Dimas',
        username: 'pppoe-dimas-sablon',
        routerId: 'pop-utara',
        routerName: 'POP-UTARA-RB4011',
        period,
        amountIdr: 265000,
        dueDate: `${period}-20`,
        status: overdueMode ? 'OVERDUE' : 'UNPAID',
      },
      {
        id: `INV-${period}-004`,
        subscriberId: 'sub-04',
        subscriber: 'Kos Putri Melati',
        username: 'hs-kos-melati',
        routerId: 'pop-selatan',
        routerName: 'POP-SELATAN-HAP',
        period,
        amountIdr: 450000,
        dueDate: `${period}-10`,
        status: 'OVERDUE',
      },
      {
        id: `INV-${period}-005`,
        subscriberId: 'sub-05',
        subscriber: 'Bengkel Kang Asep',
        username: 'pppoe-asep-motor',
        routerId: 'pop-selatan',
        routerName: 'POP-SELATAN-HAP',
        period,
        amountIdr: 165000,
        dueDate: `${period}-20`,
        status: overdueMode ? 'OVERDUE' : 'PAID',
        paidAt: overdueMode ? undefined : ts,
      },
      {
        id: `INV-${period}-006`,
        subscriberId: 'sub-06',
        subscriber: 'Apotek Berkah Barat',
        username: 'pppoe-apotek-berkah',
        routerId: 'pop-barat',
        routerName: 'POP-BARAT-CCR2004',
        period,
        amountIdr: 265000,
        dueDate: `${period}-20`,
        status: 'PAID',
        paidAt: ts,
      },
    ],
    qrisSessions: [],
    jobs: [
      {
        id: 'JOB-0001',
        routerId: 'pop-utara',
        routerName: 'POP-UTARA-RB4011',
        subscriberId: 'sub-02',
        username: 'pppoe-hendra-04',
        accessType: 'pppoe',
        action: 'ISOLATE',
        trigger: 'BATCH_OVERDUE',
        command: buildRouterOsCommand(
          'pppoe-hendra-04',
          'pppoe',
          'ISOLATE',
          'pppoe-20m',
          'ISOLIR-HALUS',
        ),
        status: 'EXECUTED',
        createdAt: ts,
        executedAt: ts,
      },
    ],
  }
}

export function buildEispSnapshot(state: EispState, now: Date = new Date()): EispSnapshot {
  const pendingDiscovery = state.routers.reduce((acc, r) => acc + r.pendingDiscovered.length, 0)
  const activeCount = state.subscribers.filter((s) => s.status === 'ACTIVE').length
  const isolatedCount = state.subscribers.filter((s) => s.status === 'ISOLATED').length

  let collectedIdr = 0
  let outstandingIdr = 0
  let overdueCount = 0
  let qrisCollectedIdr = 0
  let cashCollectedIdr = 0
  let cashUnsettledIdr = 0
  let totalMdrFeeIdr = 0
  let netCollectedIdr = 0

  for (const inv of state.invoices) {
    if (inv.status === 'PAID') {
      collectedIdr += inv.amountIdr
      const mdr = inv.mdrFeeIdr ?? 0
      totalMdrFeeIdr += mdr
      netCollectedIdr += inv.netAmountIdr ?? Math.max(0, inv.amountIdr - mdr)
      if (inv.paymentMethod === 'CASH') {
        cashCollectedIdr += inv.amountIdr
        if (!inv.cashSettledAt) {
          cashUnsettledIdr += inv.amountIdr
        }
      } else {
        qrisCollectedIdr += inv.amountIdr
      }
    } else {
      outstandingIdr += inv.amountIdr
      if (inv.status === 'OVERDUE') overdueCount++
    }
  }

  const queuedJobsCount = state.jobs.filter((j) => j.status === 'QUEUED').length
  const executedJobsCount = state.jobs.filter((j) => j.status === 'EXECUTED').length

  return {
    preset: state.preset,
    period: state.period,
    merchant: state.merchant,
    updatedAt: now.toISOString(),
    summary: {
      routerCount: state.routers.length,
      subscriberCount: state.subscribers.length,
      activeCount,
      isolatedCount,
      pendingDiscovery,
      collectedIdr,
      outstandingIdr,
      overdueCount,
      queuedJobsCount,
      executedJobsCount,
      qrisCollectedIdr,
      cashCollectedIdr,
      cashUnsettledIdr,
      totalMdrFeeIdr,
      netCollectedIdr,
    },
    routers: state.routers,
    plans: state.plans,
    subscribers: state.subscribers,
    invoices: state.invoices,
    qrisSessions: state.qrisSessions,
    jobs: state.jobs,
  }
}

function humanizeUsername(raw: string): string {
  const cleaned = raw.replace(/^(pppoe-|hs-|dhcp-)/i, '')
  return cleaned
    .split(/[-_.]+/)
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1).toLowerCase())
    .join(' ')
}

export function syncRoutersFromRadar(
  state: EispState,
  routerId?: string,
  now: Date = new Date(),
): { addedCount: number; snapshot: EispSnapshot } {
  const ts = now.toISOString()
  const existingUsernames = new Set(state.subscribers.map((s) => s.username.toLowerCase()))
  let addedCount = 0

  for (const router of state.routers) {
    if (routerId && router.id !== routerId) continue
    router.lastSyncAt = ts
    if (router.pendingDiscovered.length === 0) continue

    for (const disc of router.pendingDiscovered) {
      if (existingUsernames.has(disc.username.toLowerCase())) continue
      const plan =
        state.plans.find((p) => p.profile.toLowerCase() === disc.profile.toLowerCase()) ??
        state.plans[0]
      state.seq += 1
      const subId = `sub-sync-${String(state.seq).padStart(3, '0')}`
      state.subscribers.push({
        id: subId,
        name: humanizeUsername(disc.username),
        username: sanitizeRouterToken(disc.username, subId),
        accessType: disc.accessType,
        routerId: router.id,
        routerName: router.name,
        ip: disc.ip,
        mac: disc.mac,
        planId: plan.id,
        planName: plan.name,
        priceIdr: plan.priceIdr,
        dueDay: 20,
        phone: `62812340${String(10000 + state.seq).slice(-5)}`,
        status: 'ACTIVE',
      })
      existingUsernames.add(disc.username.toLowerCase())
      router.mapped += 1
      addedCount += 1
    }
    router.pendingDiscovered = []
  }

  return { addedCount, snapshot: buildEispSnapshot(state, now) }
}

export function generateMonthlyInvoices(
  state: EispState,
  now: Date = new Date(),
): { createdCount: number; snapshot: EispSnapshot } {
  const existingForPeriod = new Set(
    state.invoices.filter((i) => i.period === state.period).map((i) => i.subscriberId),
  )
  let createdCount = 0

  for (const sub of state.subscribers) {
    if (existingForPeriod.has(sub.id)) continue
    state.seq += 1
    const dueDay = Math.min(28, Math.max(1, sub.dueDay || 20))
    state.invoices.push({
      id: `INV-${state.period}-${String(state.seq).padStart(3, '0')}`,
      subscriberId: sub.id,
      subscriber: sub.name,
      username: sub.username,
      routerId: sub.routerId,
      routerName: sub.routerName,
      period: state.period,
      amountIdr: sub.priceIdr,
      dueDate: `${state.period}-${String(dueDay).padStart(2, '0')}`,
      status: 'UNPAID',
    })
    createdCount += 1
  }

  return { createdCount, snapshot: buildEispSnapshot(state, now) }
}

export function createQrisCheckout(
  state: EispState,
  invoiceId: string,
  now: Date = new Date(),
): { session: EispQrisSession; snapshot: EispSnapshot } {
  const inv = state.invoices.find((i) => i.id === invoiceId)
  if (!inv) throw new Error('Invoice not found.')
  if (inv.status === 'PAID') throw new Error('Invoice is already paid.')

  state.seq += 1
  const refId = `QRIS-${String(now.getUTCMonth() + 1).padStart(2, '0')}${String(
    now.getUTCDate(),
  ).padStart(2, '0')}-${String(state.seq).padStart(3, '0')}`
  const payload = buildQrisPayload(state.merchant, 'JAKARTA', inv.amountIdr, refId)
  const expiresAt = new Date(now.getTime() + 15 * 60 * 1000).toISOString()

  const session: EispQrisSession = {
    refId,
    invoiceId: inv.id,
    subscriberId: inv.subscriberId,
    merchantName: state.merchant,
    amountIdr: inv.amountIdr,
    payload,
    status: 'PENDING',
    createdAt: now.toISOString(),
    expiresAt,
  }

  state.qrisSessions.unshift(session)
  inv.qrisRef = refId
  return { session, snapshot: buildEispSnapshot(state, now) }
}

function pushJob(
  state: EispState,
  sub: EispSubscriber,
  action: EispJobAction,
  trigger: EispJobTrigger,
  executeNow: boolean,
  now: Date,
): EispExecutionJob {
  const plan = state.plans.find((p) => p.id === sub.planId) ?? state.plans[0]
  state.seq += 1
  const ts = now.toISOString()
  const job: EispExecutionJob = {
    id: `JOB-${String(state.seq).padStart(4, '0')}`,
    routerId: sub.routerId,
    routerName: sub.routerName,
    subscriberId: sub.id,
    username: sub.username,
    accessType: sub.accessType,
    action,
    trigger,
    command: buildRouterOsCommand(
      sub.username,
      sub.accessType,
      action,
      plan.profile,
      plan.isolateProfile,
    ),
    status: executeNow ? 'EXECUTED' : 'QUEUED',
    createdAt: ts,
    executedAt: executeNow ? ts : undefined,
  }

  if (executeNow) {
    if (action === 'ISOLATE') sub.status = 'ISOLATED'
    if (action === 'RESTORE') sub.status = 'ACTIVE'
  }
  state.jobs.unshift(job)
  if (state.jobs.length > 80) state.jobs = state.jobs.slice(0, 80)
  return job
}

export const DEFAULT_QRIS_MDR_BPS = 70 // 0.70% standard Indonesian QRIS merchant discount rate

export function calculateMdrFee(
  amountIdr: number,
  mdrRateBps = DEFAULT_QRIS_MDR_BPS,
): { mdrFeeIdr: number; netAmountIdr: number } {
  const safeAmount = Math.max(0, Math.round(amountIdr))
  const safeBps = Math.max(0, Math.min(1000, Math.round(mdrRateBps)))
  const mdrFeeIdr = Math.round((safeAmount * safeBps) / 10_000)
  return {
    mdrFeeIdr,
    netAmountIdr: Math.max(0, safeAmount - mdrFeeIdr),
  }
}

export function resolveQrisCheckout(
  state: EispState,
  refId: string,
  outcome: 'PAID' | 'FAILED' | 'EXPIRED',
  now: Date = new Date(),
  mdrRateBps = DEFAULT_QRIS_MDR_BPS,
): {
  session: EispQrisSession
  autoRestoreJob: EispExecutionJob | null
  snapshot: EispSnapshot
} {
  const session = state.qrisSessions.find((q) => q.refId === refId)
  if (!session) throw new EispDomainError('NOT_FOUND', 'QRIS session not found.')

  const inv = state.invoices.find((i) => i.id === session.invoiceId)
  if (outcome === 'PAID' && inv && inv.status === 'PAID') {
    if (inv.qrisRef === refId && session.status === 'PAID') {
      return { session, autoRestoreJob: null, snapshot: buildEispSnapshot(state, now) }
    }
    throw new EispDomainError(
      'DUPLICATE_PAYMENT_CONFLICT',
      `Invoice ${inv.id} is already settled via ${inv.paymentMethod || 'QRIS'}. Duplicate payment rejected.`,
    )
  }

  const ts = now.toISOString()
  session.status = outcome
  session.resolvedAt = ts

  let autoRestoreJob: EispExecutionJob | null = null
  if (outcome === 'PAID') {
    if (inv) {
      const { mdrFeeIdr, netAmountIdr } = calculateMdrFee(inv.amountIdr, mdrRateBps)
      inv.status = 'PAID'
      inv.paidAt = ts
      inv.paymentMethod = 'QRIS'
      inv.mdrFeeIdr = mdrFeeIdr
      inv.netAmountIdr = netAmountIdr
    }
    const sub = state.subscribers.find((s) => s.id === session.subscriberId)
    if (sub && sub.status === 'ISOLATED') {
      autoRestoreJob = pushJob(state, sub, 'RESTORE', 'AUTO_QRIS', true, now)
    }
  }

  return { session, autoRestoreJob, snapshot: buildEispSnapshot(state, now) }
}

/**
 * Records an offline technician cash collection ("Bayar Tunai") with terminal PAID guard
 * (`DUPLICATE_PAYMENT_CONFLICT`) and automatic line restoration if subscriber is isolated.
 */
export function recordCashPayment(
  state: EispState,
  invoiceId: string,
  collectedBy: string,
  now: Date = new Date(),
): {
  invoice: EispInvoice
  autoRestoreJob: EispExecutionJob | null
  snapshot: EispSnapshot
} {
  const tech = collectedBy.trim().slice(0, 80)
  if (tech.length < 2) {
    throw new EispDomainError('INVALID_INPUT', 'Technician collector name must be at least 2 characters.')
  }
  const inv = state.invoices.find((i) => i.id === invoiceId)
  if (!inv) {
    throw new EispDomainError('NOT_FOUND', `Invoice ${invoiceId} not found.`)
  }
  if (inv.status === 'PAID') {
    throw new EispDomainError(
      'DUPLICATE_PAYMENT_CONFLICT',
      `Invoice ${inv.id} is already paid (${inv.paymentMethod || 'QRIS'}). Cannot record duplicate cash payment.`,
    )
  }

  const ts = now.toISOString()
  inv.status = 'PAID'
  inv.paidAt = ts
  inv.paymentMethod = 'CASH'
  inv.mdrFeeIdr = 0
  inv.netAmountIdr = inv.amountIdr
  inv.collectedBy = tech
  inv.cashSettledAt = undefined

  let autoRestoreJob: EispExecutionJob | null = null
  const sub = state.subscribers.find((s) => s.id === inv.subscriberId)
  if (sub && sub.status === 'ISOLATED') {
    autoRestoreJob = pushJob(state, sub, 'RESTORE', 'AUTO_CASH', true, now)
  }

  return { invoice: { ...inv }, autoRestoreJob, snapshot: buildEispSnapshot(state, now) }
}

/**
 * Settles ("Setor Tunai") all unsettled cash invoices held by a field technician.
 * Strictly idempotent: calling twice produces settledCount === 0 on the second pass.
 */
export function settleTechnicianCash(
  state: EispState,
  technicianName: string,
  now: Date = new Date(),
): {
  technicianName: string
  settledCount: number
  settledAmountIdr: number
  settlementBatchId: string | null
  snapshot: EispSnapshot
} {
  const tech = technicianName.trim()
  if (tech.length < 2) {
    throw new EispDomainError('INVALID_INPUT', 'Technician name is required to settle cash.')
  }
  const normalizedTech = tech.toLowerCase()
  const targets = state.invoices.filter(
    (inv) =>
      inv.status === 'PAID' &&
      inv.paymentMethod === 'CASH' &&
      !inv.cashSettledAt &&
      (inv.collectedBy || '').trim().toLowerCase() === normalizedTech,
  )

  if (targets.length === 0) {
    return {
      technicianName: tech,
      settledCount: 0,
      settledAmountIdr: 0,
      settlementBatchId: null,
      snapshot: buildEispSnapshot(state, now),
    }
  }

  state.seq += 1
  const ts = now.toISOString()
  const dayStamp = ts.slice(0, 10).replace(/-/g, '')
  const batchId = `SET-${dayStamp}-${String(state.seq).padStart(3, '0')}`
  let settledAmountIdr = 0
  for (const inv of targets) {
    inv.cashSettledAt = ts
    inv.settlementBatchId = batchId
    settledAmountIdr += inv.amountIdr
  }

  return {
    technicianName: tech,
    settledCount: targets.length,
    settledAmountIdr,
    settlementBatchId: batchId,
    snapshot: buildEispSnapshot(state, now),
  }
}

export function queueSubscriberAction(
  state: EispState,
  subscriberId: string,
  action: EispJobAction,
  executeNow: boolean,
  now: Date = new Date(),
): { job: EispExecutionJob; snapshot: EispSnapshot } {
  const sub = state.subscribers.find((s) => s.id === subscriberId)
  if (!sub) throw new EispDomainError('NOT_FOUND', 'Subscriber not found.')
  const job = pushJob(state, sub, action, 'MANUAL', executeNow, now)
  return { job, snapshot: buildEispSnapshot(state, now) }
}

function getEligibleOverdueTargets(state: EispState): Array<{
  sub: EispSubscriber
  plan: EispBillingPlan
  overdueAmountIdr: number
}> {
  const overdueTotals = new Map<string, number>()
  for (const inv of state.invoices) {
    if (inv.status === 'OVERDUE') {
      overdueTotals.set(inv.subscriberId, (overdueTotals.get(inv.subscriberId) ?? 0) + inv.amountIdr)
    }
  }
  const targets: Array<{ sub: EispSubscriber; plan: EispBillingPlan; overdueAmountIdr: number }> = []
  for (const sub of state.subscribers) {
    const overdueAmountIdr = overdueTotals.get(sub.id)
    if (!overdueAmountIdr || sub.status === 'ISOLATED') continue
    const plan = state.plans.find((p) => p.id === sub.planId) ?? state.plans[0]
    targets.push({ sub, plan, overdueAmountIdr })
  }
  targets.sort((a, b) => a.sub.id.localeCompare(b.sub.id))
  return targets
}

export function computeOverdueBatchToken(state: EispState): string {
  const targets = getEligibleOverdueTargets(state)
  const canonical = targets
    .map((t) => `${t.sub.id}:${t.sub.username}:${t.overdueAmountIdr}`)
    .join('|')
  let hash = 2166136261
  for (let i = 0; i < canonical.length; i++) {
    hash ^= canonical.charCodeAt(i)
    hash = Math.imul(hash, 16777619) >>> 0
  }
  return `batch_${targets.length}_${hash.toString(16).padStart(8, '0')}`
}

/**
 * Phase 1 (Dry-Run) of Safe Batch Isolir: computes affected subscribers, exact forward
 * RouterOS commands, inverse `rollback-restore.rsc`, and an immutable snapshot token
 * without modifying any subscriber or job state.
 */
export function previewIsolateOverdue(
  state: EispState,
  now: Date = new Date(),
): EispBatchIsolirPreview {
  const targets = getEligibleOverdueTargets(state)
  const batchSnapshotToken = computeOverdueBatchToken(state)
  const ts = now.toISOString()

  const forwardLines = [
    `# AVATAR E-ISP — Batch Isolir DRY-RUN Forward Script`,
    `# Snapshot Token: ${batchSnapshotToken} | Generated: ${ts}`,
    `# Affected Subscribers: ${targets.length}`,
    '',
  ]
  const rollbackLines = [
    `# AVATAR E-ISP — rollback-restore.rsc (Inverse Safety Restore Pack)`,
    `# Snapshot Token: ${batchSnapshotToken} | Generated: ${ts}`,
    `# Run this script to immediately restore all ${targets.length} accounts from this batch.`,
    '',
  ]

  for (const { sub, plan } of targets) {
    forwardLines.push(`# ISOLATE ${sub.name} (${sub.username}) @ ${sub.routerName}`)
    forwardLines.push(
      buildRouterOsCommand(sub.username, sub.accessType, 'ISOLATE', plan.profile, plan.isolateProfile),
    )
    forwardLines.push('')

    rollbackLines.push(`# ROLLBACK RESTORE ${sub.name} (${sub.username}) @ ${sub.routerName}`)
    rollbackLines.push(
      buildRouterOsCommand(sub.username, sub.accessType, 'RESTORE', plan.profile, plan.isolateProfile),
    )
    rollbackLines.push('')
  }

  return {
    batchSnapshotToken,
    affectedCount: targets.length,
    affectedSubscribers: targets.map(({ sub, overdueAmountIdr }) => ({
      subscriberId: sub.id,
      name: sub.name,
      username: sub.username,
      routerName: sub.routerName,
      accessType: sub.accessType,
      overdueAmountIdr,
    })),
    forwardScript: forwardLines.join('\n'),
    rollbackScript: rollbackLines.join('\n'),
    generatedAt: ts,
  }
}

export function isolateAllOverdue(
  state: EispState,
  executeNow: boolean,
  now: Date = new Date(),
  confirmBatchToken?: string,
): { count: number; batchSnapshotToken: string; rollbackScript: string; snapshot: EispSnapshot } {
  const preview = previewIsolateOverdue(state, now)
  if (confirmBatchToken && confirmBatchToken !== preview.batchSnapshotToken) {
    throw new EispDomainError(
      'STALE_BATCH_SNAPSHOT',
      `Overdue billing state changed since dry-run preview (expected ${preview.batchSnapshotToken}, received ${confirmBatchToken}). Batch aborted to protect recently-paid subscribers.`,
    )
  }

  const overdueSubIds = new Set(
    state.invoices.filter((i) => i.status === 'OVERDUE').map((i) => i.subscriberId),
  )
  let count = 0
  for (const sub of state.subscribers) {
    if (!overdueSubIds.has(sub.id) || sub.status === 'ISOLATED') continue
    pushJob(state, sub, 'ISOLATE', 'BATCH_OVERDUE', executeNow, now)
    count += 1
  }
  return {
    count,
    batchSnapshotToken: preview.batchSnapshotToken,
    rollbackScript: preview.rollbackScript,
    snapshot: buildEispSnapshot(state, now),
  }
}

export function executePendingJobs(
  state: EispState,
  now: Date = new Date(),
): { executedCount: number; snapshot: EispSnapshot } {
  const ts = now.toISOString()
  let executedCount = 0
  for (const job of state.jobs) {
    if (job.status !== 'QUEUED') continue
    job.status = 'EXECUTED'
    job.executedAt = ts
    const sub = state.subscribers.find((s) => s.id === job.subscriberId)
    if (sub) {
      if (job.action === 'ISOLATE') sub.status = 'ISOLATED'
      if (job.action === 'RESTORE') sub.status = 'ACTIVE'
    }
    executedCount += 1
  }
  return { executedCount, snapshot: buildEispSnapshot(state, now) }
}

export function exportRouterOsBundle(state: EispState, now: Date = new Date()): string {
  const lines = [
    `# AVATAR E-ISP (Powered by RADAR) — Portable RouterOS v7 Execution Pack`,
    `# Generated: ${now.toISOString()} | Merchant: ${state.merchant}`,
    ``,
  ]
  if (state.jobs.length === 0) {
    lines.push(`# No jobs queued yet. Trigger ISOLATE or RESTORE from E-ISP first.`)
    return lines.join('\n')
  }
  for (const job of state.jobs) {
    lines.push(
      `# [${job.status}] ${job.action} (${job.username}) @ ${job.routerName} — Trigger: ${job.trigger}`,
    )
    lines.push(job.command)
    lines.push(``)
  }
  return lines.join('\n')
}
