'use client'

import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Check,
  Copy,
  Download,
  Pencil,
  RefreshCw,
  RotateCcw,
  Search,
  Shield,
  X,
} from 'lucide-react'
import type { Locale } from '@/lib/i18n'
import {
  formatBytes,
  SAMPLE_MIKROTIK_LOG,
  type RadarClassificationResult,
  type RadarDevice,
  type RadarIngestResult,
  type RadarOverview,
} from '@/lib/radar-engine'
import {
  generateMikrotikScript,
  RADAR_SCENARIO_PRESETS,
} from '@/lib/workshop-utils'
import { RadarKpiGrid } from './radar/RadarKpiGrid'
import { RadarTrafficBars } from './radar/RadarTrafficBars'
import { RadarCategoryList } from './radar/RadarCategoryList'
import { RadarSignalFeed } from './radar/RadarSignalFeed'
import { RadarOpsGrid } from './radar/RadarOpsGrid'

type ToolTab = 'ingest' | 'classify' | 'report' | 'diagnostics' | 'go-cli'
type ReportFormat = 'markdown' | 'csv' | 'json'

const copyByLocale = {
  en: {
    kickerLeft: 'RADAR / LIVE WORKBENCH',
    kickerRight: 'APPS/RADAR (GO) + APPS/WEB (NEXT.JS)',
    title: 'READ THE ROUTER. SKIP THE SNOOPING.',
    subtitle:
      'MikroTik-first live workbench. Talks to your local Go daemon when RADAR_API_URL is set, or runs the identical offline mirror right here — metadata only, never decrypted HTTPS.',
    sourceGo: 'ENGINE: APPS/RADAR GO DAEMON',
    sourceMirror: 'ENGINE: OFFLINE MIRROR (GO-COMPATIBLE)',
    refresh: 'Refresh',
    reset: 'Reset sample',
    kpiRx: 'OBSERVED RX',
    kpiTx: 'OBSERVED TX',
    kpiDevices: 'MAPPED DEVICES',
    kpiSignals: 'METADATA SIGNALS',
    kpiTopCat: 'TOP CATEGORY',
    kpiPeak: 'PEAK WINDOW (UTC)',
    trafficTitle: '12-HOUR TRAFFIC PATTERN',
    trafficNote: 'RX / TX volume aggregated by UTC hour from router signals',
    categoriesTitle: 'OBSERVABLE DOMAIN CATEGORIES',
    categoriesNote: 'Click a category to filter signals. HTTPS payloads stay untouched.',
    devicesTitle: 'DEVICE & USER IDENTITY MAPPING',
    devicesSearch: 'Filter by label, owner, IP, or MAC...',
    allDevices: 'All devices',
    editMapping: 'Map identity',
    saveMapping: 'Save mapping',
    cancel: 'Cancel',
    labelField: 'Device label',
    ownerField: 'Owner',
    groupField: 'Group',
    colDevice: 'DEVICE / HOSTNAME',
    colOwner: 'OWNER / GROUP',
    colAddress: 'IP / MAC',
    colTopCat: 'TOP CATEGORY',
    colSignals: 'SIGNALS',
    colVolume: 'RX / TX',
    colAction: 'ACTION',
    tabs: {
      ingest: 'MikroTik Ingest',
      classify: 'Domain Classifier',
      report: 'Usage Report',
      diagnostics: 'Router Diagnostics',
      'go-cli': 'Go CLI & RouterOS',
    },
    ingestRouter: 'Router label',
    ingestInput: 'RouterOS syslog, DNS query, DHCP lease, or CSV lines',
    presetLabel: 'Load real-world preset',
    loadSample: 'Default sample',
    ingestSubmit: 'Ingest & analyze',
    ingestSuccess: 'Signals analyzed cleanly.',
    classifyLabel: 'Observable domain or URL',
    classifyPlaceholder: 'e.g. api.github.com, rr1.googlevideo.com, nas.lan',
    classifySubmit: 'Classify domain',
    classifyRule: 'MATCHED RULE',
    classifyConfidence: 'CONFIDENCE',
    classifyCategory: 'CATEGORY',
    reportFormatLabel: 'Report format',
    copyReport: 'Copy',
    copied: 'Copied',
    downloadReport: 'Download',
    feedTitle: 'RECENT OBSERVABLE SIGNALS',
    clearFilter: 'Clear filter',
    noSignals: 'No signals match the active filter.',
    loading: 'Loading RADAR telemetry...',
    goIntro:
      'apps/radar is a zero-dependency Go 1.23+ binary built for local desktops and self-hosted VPS boxes. Generate a ready-to-paste RouterOS v7 script below or run the daemon standalone.',
    rosTitle: 'MIKROTIK ROUTEROS V7 QUICK-SETUP',
    rosHost: 'RADAR collector IP',
    rosPort: 'Syslog UDP port',
    rosCopy: 'Copy RouterOS script',
    rosCopied: 'Script copied',
  },
  id: {
    kickerLeft: 'RADAR / MEJA KERJA LANGSUNG',
    kickerRight: 'APPS/RADAR (GO) + APPS/WEB (NEXT.JS)',
    title: 'BACA JEJAK ROUTER. TANPA NGINTIP.',
    subtitle:
      'Meja kerja interaktif MikroTik-first. Nyambung ke daemon Go lokal kalau RADAR_API_URL diset, atau jalan pakai mesin cermin offline yang identik — murni metadata, tanpa bongkar HTTPS.',
    sourceGo: 'MESIN: DAEMON GO APPS/RADAR',
    sourceMirror: 'MESIN: CERMIN OFFLINE (KOMPATIBEL GO)',
    refresh: 'Muat ulang',
    reset: 'Reset contoh',
    kpiRx: 'RX TERPANTAU',
    kpiTx: 'TX TERPANTAU',
    kpiDevices: 'PERANGKAT TERPETA',
    kpiSignals: 'SINYAL METADATA',
    kpiTopCat: 'KATEGORI UTAMA',
    kpiPeak: 'JAM PUNCAK (UTC)',
    trafficTitle: 'POLA LALU LINTAS 12 JAM',
    trafficNote: 'Volume RX / TX diringkas per jam UTC dari sinyal router',
    categoriesTitle: 'KATEGORI DOMAIN TERPANTAU',
    categoriesNote: 'Klik kategori buat saring sinyal. Isi HTTPS nggak pernah disentuh.',
    devicesTitle: 'PEMETAAN IDENTITAS PERANGKAT & PENGGUNA',
    devicesSearch: 'Cari label, pemilik, IP, atau MAC...',
    allDevices: 'Semua perangkat',
    editMapping: 'Ubah identitas',
    saveMapping: 'Simpan pemetaan',
    cancel: 'Batal',
    labelField: 'Label perangkat',
    ownerField: 'Pemilik',
    groupField: 'Grup',
    colDevice: 'PERANGKAT / HOSTNAME',
    colOwner: 'PEMILIK / GRUP',
    colAddress: 'IP / MAC',
    colTopCat: 'KATEGORI UTAMA',
    colSignals: 'SINYAL',
    colVolume: 'RX / TX',
    colAction: 'AKSI',
    tabs: {
      ingest: 'Ingest MikroTik',
      classify: 'Klasifikasi Domain',
      report: 'Laporan Penggunaan',
      diagnostics: 'Diagnostik Router',
      'go-cli': 'CLI Go & RouterOS',
    },
    ingestRouter: 'Label router',
    ingestInput: 'Baris syslog RouterOS, kueri DNS, DHCP lease, atau CSV',
    presetLabel: 'Muat skenario lapangan',
    loadSample: 'Contoh standar',
    ingestSubmit: 'Ingest & analisis',
    ingestSuccess: 'Sinyal beres dianalisis.',
    classifyLabel: 'Domain atau URL yang terpantau',
    classifyPlaceholder: 'cth. api.github.com, rr1.googlevideo.com, nas.lan',
    classifySubmit: 'Klasifikasi domain',
    classifyRule: 'ATURAN COCOK',
    classifyConfidence: 'KEYAKINAN',
    classifyCategory: 'KATEGORI',
    reportFormatLabel: 'Format laporan',
    copyReport: 'Salin',
    copied: 'Tersalin',
    downloadReport: 'Unduh',
    feedTitle: 'SINYAL TERPANTAU TERBARU',
    clearFilter: 'Hapus filter',
    noSignals: 'Belum ada sinyal yang cocok dengan filter aktif.',
    loading: 'Memuat telemetri RADAR...',
    goIntro:
      'apps/radar adalah biner Go 1.23+ tanpa dependency eksternal buat desktop lokal maupun VPS sendiri. Bikin skrip RouterOS v7 siap tempel di bawah atau jalanin daemon Go langsung.',
    rosTitle: 'GENERATOR SKRIP MIKROTIK ROUTEROS V7',
    rosHost: 'IP kolektor RADAR',
    rosPort: 'Port UDP Syslog',
    rosCopy: 'Salin skrip RouterOS',
    rosCopied: 'Skrip tersalin',
  },
} as const

export function RadarWorkbench({ locale }: { locale: Locale }) {
  const t = copyByLocale[locale]
  const [overview, setOverview] = useState<RadarOverview | null>(null)
  const [source, setSource] = useState<'go-daemon' | 'local-mirror'>('local-mirror')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  // Filters
  const [deviceQuery, setDeviceQuery] = useState('')
  const [selectedDeviceId, setSelectedDeviceId] = useState<string | null>(null)
  const [selectedCategory, setSelectedCategory] = useState<string | null>(null)

  // Device identity editor
  const [editingDevice, setEditingDevice] = useState<RadarDevice | null>(null)
  const [editLabel, setEditLabel] = useState('')
  const [editOwner, setEditOwner] = useState('')
  const [editGroup, setEditGroup] = useState('')
  const [mappingBusy, setMappingBusy] = useState(false)
  const [mappingError, setMappingError] = useState<string | null>(null)

  // Tool tabs
  const [activeTab, setActiveTab] = useState<ToolTab>('ingest')

  // Ingest state
  const [routerName, setRouterName] = useState('rb5009-workshop')
  const [rawLog, setRawLog] = useState('')
  const [ingestBusy, setIngestBusy] = useState(false)
  const [ingestError, setIngestError] = useState<string | null>(null)
  const [ingestNotice, setIngestNotice] = useState<string | null>(null)

  // Classify state
  const [domainInput, setDomainInput] = useState('api.github.com')
  const [classifyBusy, setClassifyBusy] = useState(false)
  const [classifyError, setClassifyError] = useState<string | null>(null)
  const [classifyResult, setClassifyResult] = useState<RadarClassificationResult | null>(null)

  // Diagnostics state
  const [setupStatus, setSetupStatus] = useState<Record<string, unknown> | null>(null)
  interface RadarRouter {
  id: string
  name: string
  vendor?: string
  host: string
  protocol: string
  port: number
  username?: string
  passwordEnvVar?: string
  pollIntervalSec?: number
  enabled: boolean
  lastCheckOk: boolean
}

const [routers, setRouters] = useState<RadarRouter[]>([])
  const [environment, setEnvironment] = useState<Record<string, unknown> | null>(null)
  const [routerTestResult, setRouterTestResult] = useState<Record<string, unknown> | null>(null)
  const [diagBusy, setDiagBusy] = useState(false)
  const [diagError, setDiagError] = useState<string | null>(null)
  const [liveSites, setLiveSites] = useState<Array<Record<string, unknown>>>([])
  const [liveSources, setLiveSources] = useState<Array<Record<string, unknown>>>([])

  // New router form state
  const [routerPreset, setRouterPreset] = useState<'syslog' | 'rest-http' | 'rest-https'>('rest-https')
  const [newRouterName, setNewRouterName] = useState('')
  const [newRouterHost, setNewRouterHost] = useState('')
  const [newRouterProto, setNewRouterProto] = useState<'http' | 'https'>('http')
  const [newRouterPort, setNewRouterPort] = useState(80)
  const [newRouterUser, setNewRouterUser] = useState('')
  const [newRouterPoll, setNewRouterPoll] = useState(60)
  const [newRouterEnabled, setNewRouterEnabled] = useState(true)
  const [newRouterPassEnv, setNewRouterPassEnv] = useState('RADAR_MIKROTIK_PASSWORD')

  // Report state
  const [reportFormat, setReportFormat] = useState<ReportFormat>('markdown')
  const [anonymizeReport, setAnonymizeReport] = useState(false)
  const [reportBody, setReportBody] = useState('')
  const [reportBusy, setReportBusy] = useState(false)
  const [copiedReport, setCopiedReport] = useState(false)

  // RouterOS quick-setup generator state
  const [rosHost, setRosHost] = useState('192.168.88.10')
  const [rosPort, setRosPort] = useState('5514')
  const [copiedScript, setCopiedScript] = useState(false)

  const mikrotikScript = useMemo(
    () =>
      generateMikrotikScript({
        targetHost: rosHost,
        syslogPort: Number.parseInt(rosPort, 10) || 5514,
        routerIdentity: routerName,
        includeDhcp: true,
      }),
    [rosHost, rosPort, routerName],
  )

  async function handleCopyScript() {
    try {
      await navigator.clipboard.writeText(mikrotikScript)
      setCopiedScript(true)
      setTimeout(() => setCopiedScript(false), 1800)
    } catch {
      // Ignore clipboard permission denials cleanly
    }
  }

  function getRadarSandboxHeaders(extra?: Record<string, string>): Record<string, string> {
    const headers: Record<string, string> = { ...extra }
    if (typeof window !== 'undefined') {
      try {
        let sid = window.sessionStorage.getItem('avatar_radar_sandbox_sid')
        if (!sid) {
          sid = `rdr_${Math.random().toString(36).slice(2, 12)}_${Date.now().toString(36)}`
          window.sessionStorage.setItem('avatar_radar_sandbox_sid', sid)
        }
        headers['X-Avatar-Sandbox-Session'] = sid
      } catch {
        // Ignore storage restrictions
      }
    }
    return headers
  }

  function extractErrorText(errPayload: unknown, fallback: string): string {
    if (typeof errPayload === 'string' && errPayload.trim()) return errPayload
    if (errPayload && typeof errPayload === 'object' && 'message' in errPayload) {
      const msg = (errPayload as { message?: unknown }).message
      if (typeof msg === 'string' && msg.trim()) return msg
    }
    return fallback
  }

  const fetchOverview = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await fetch('/api/radar', {
        cache: 'no-store',
        headers: getRadarSandboxHeaders(),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Failed to load RADAR telemetry.'))
      setOverview(data.overview)
      setSource(data.source === 'go-daemon' ? 'go-daemon' : 'local-mirror')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unable to reach /api/radar.')
    } finally {
      setLoading(false)
    }
  }, [])

  const fetchReport = useCallback(async (fmt: ReportFormat, anonymize: boolean) => {
    setReportBusy(true)
    try {
      const qs = new URLSearchParams({ report: fmt })
      if (anonymize) qs.set('anonymize', 'true')
      const res = await fetch(`/api/radar?${qs.toString()}`, {
        cache: 'no-store',
        headers: getRadarSandboxHeaders(),
      })
      const data = await res.json()
      if (res.ok && typeof data.body === 'string') {
        setReportBody(data.body)
      }
    } finally {
      setReportBusy(false)
    }
  }, [])

  useEffect(() => {
    void fetchOverview()
  }, [fetchOverview])

  useEffect(() => {
    if (activeTab === 'report') {
      void fetchReport(reportFormat, anonymizeReport)
    }
  }, [activeTab, reportFormat, anonymizeReport, overview?.totalSignals, fetchReport])

  async function handleReset() {
    setLoading(true)
    setError(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({ action: 'reset' }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Reset failed.'))
      setOverview(data.overview)
      setSelectedDeviceId(null)
      setSelectedCategory(null)
      setIngestNotice(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Reset failed.')
    } finally {
      setLoading(false)
    }
  }

  function startEditDevice(device: RadarDevice) {
    setEditingDevice(device)
    setEditLabel(device.label)
    setEditOwner(device.owner)
    setEditGroup(device.group)
    setMappingError(null)
  }

  async function handleSaveMapping(e: React.FormEvent) {
    e.preventDefault()
    if (!editingDevice) return
    if (!editLabel.trim() && !editOwner.trim() && !editGroup.trim()) {
      setMappingError('Provide at least one value.')
      return
    }
    setMappingBusy(true)
    setMappingError(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({
          action: 'map-device',
          deviceId: editingDevice.id,
          label: editLabel.trim(),
          owner: editOwner.trim(),
          group: editGroup.trim(),
        }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Could not save device mapping.'))
      setOverview(data.overview)
      setEditingDevice(null)
    } catch (err) {
      setMappingError(err instanceof Error ? err.message : 'Could not save device mapping.')
    } finally {
      setMappingBusy(false)
    }
  }

  async function handleIngestSubmit(e: React.FormEvent) {
    e.preventDefault()
    setIngestError(null)
    setIngestNotice(null)
    if (!rawLog.trim()) {
      setIngestError(
        locale === 'id'
          ? 'Tempelkan baris log MikroTik terlebih dahulu atau klik Muat contoh MikroTik.'
          : 'Paste MikroTik log lines first or click Load MikroTik sample.',
      )
      return
    }
    setIngestBusy(true)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({
          action: 'ingest',
          router: routerName.trim() || 'rb5009-workshop',
          rawLog,
        }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Ingest failed.'))
      const result = data.result as RadarIngestResult
      setOverview(data.overview)
      setIngestNotice(
        `${t.ingestSuccess} (${result.parsedCount} parsed, ${result.newDevices} new device${result.newDevices === 1 ? '' : 's'}, ${result.skippedCount} skipped)`,
      )
    } catch (err) {
      setIngestError(err instanceof Error ? err.message : 'Ingest failed.')
    } finally {
      setIngestBusy(false)
    }
  }

  async function handleClassifySubmit(e: React.FormEvent, explicitDomain?: string) {
    e.preventDefault()
    const target = (explicitDomain ?? domainInput).trim()
    setClassifyError(null)
    if (!target) {
      setClassifyError(
        locale === 'id' ? 'Masukkan nama domain yang ingin diperiksa.' : 'Enter a domain name to classify.',
      )
      return
    }
    if (explicitDomain) setDomainInput(explicitDomain)
    setClassifyBusy(true)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({ action: 'classify', domain: target }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Classification failed.'))
      setClassifyResult(data.result as RadarClassificationResult)
    } catch (err) {
      setClassifyError(err instanceof Error ? err.message : 'Classification failed.')
    } finally {
      setClassifyBusy(false)
    }
  }

  async function handleCopyReport() {
    if (!reportBody) return
    try {
      await navigator.clipboard.writeText(reportBody)
      setCopiedReport(true)
      setTimeout(() => setCopiedReport(false), 1800)
    } catch {
      // Ignore clipboard permission denials cleanly
    }
  }

  function handleDownloadReport() {
    if (!reportBody) return
    const ext = reportFormat === 'markdown' ? 'md' : reportFormat
    const suffix = anonymizeReport ? '-anonymized' : ''
    const blob = new Blob([reportBody], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `radar-usage-report${suffix}.${ext}`
    link.click()
    URL.revokeObjectURL(url)
  }

  // Diagnostics handlers
  async function handleFetchSetupStatus() {
    setDiagBusy(true)
    setDiagError(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({ action: 'setup-status' }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Failed to fetch setup status.'))
      setSetupStatus(data)
    } catch (err) {
      setDiagError(err instanceof Error ? err.message : 'Setup status fetch failed.')
    } finally {
      setDiagBusy(false)
    }
  }

  async function handleFetchLiveDashboard() {
    setDiagBusy(true)
    setDiagError(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({ action: 'radar-dashboard' }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Failed to fetch live RADAR dashboard.'))
      setOverview(data.overview as RadarOverview)
      setLiveSites((data.sites ?? []) as Array<Record<string, unknown>>)
      setLiveSources((data.sources ?? []) as Array<Record<string, unknown>>)
      setSource('go-daemon')
      setSelectedDeviceId(null)
      setSelectedCategory(null)
    } catch (err) {
      setDiagError(err instanceof Error ? err.message : 'Live dashboard fetch failed.')
    } finally {
      setDiagBusy(false)
    }
  }

  async function handleFetchEnvironment() {
    setDiagBusy(true)
    setDiagError(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({ action: 'environment' }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Failed to fetch environment.'))
      setEnvironment(data)
    } catch (err) {
      setDiagError(err instanceof Error ? err.message : 'Environment fetch failed.')
    } finally {
      setDiagBusy(false)
    }
  }

  async function handleFetchRouters() {
    setDiagBusy(true)
    setDiagError(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({ action: 'routers-list' }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Failed to fetch routers.'))
      setRouters((data.routers ?? []) as RadarRouter[])
    } catch (err) {
      setDiagError(err instanceof Error ? err.message : 'Router list fetch failed.')
    } finally {
      setDiagBusy(false)
    }
  }

  async function handleCreateRouter(e: React.FormEvent) {
    e.preventDefault()
    setDiagBusy(true)
    setDiagError(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({
          action: 'routers-create',
          name: newRouterName,
          host: newRouterHost,
          protocol: newRouterProto,
          port: newRouterPort,
          username: newRouterUser,
          pollIntervalSec: newRouterPoll,
          enabled: newRouterEnabled,
          passwordEnvVar: newRouterPassEnv,
        }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Failed to create router.'))
      setRouters((prev) => [...prev, (data.router ?? data) as RadarRouter])
      setNewRouterName('')
      setNewRouterHost('')
    } catch (err) {
      setDiagError(err instanceof Error ? err.message : 'Router creation failed.')
    } finally {
      setDiagBusy(false)
    }
  }

  async function handleDeleteRouter(routerId: string) {
    if (!confirm(locale === 'id' ? 'Hapus router ini?' : 'Delete this router?')) return
    setDiagBusy(true)
    setDiagError(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({ action: 'routers-delete', routerId }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Failed to delete router.'))
      setRouters((prev) => prev.filter((r) => r.id !== routerId))
    } catch (err) {
      setDiagError(err instanceof Error ? err.message : 'Router deletion failed.')
    } finally {
      setDiagBusy(false)
    }
  }

  async function handleTestRouter(profile: RadarRouter) {
    setDiagBusy(true)
    setDiagError(null)
    setRouterTestResult(null)
    try {
      const res = await fetch('/api/radar', {
        method: 'POST',
        headers: getRadarSandboxHeaders({ 'Content-Type': 'application/json' }),
        body: JSON.stringify({
          action: 'router-test',
          profile: {
            id: profile.id,
            name: profile.name,
            vendor: profile.vendor,
            host: profile.host,
            protocol: profile.protocol,
            port: profile.port,
            username: profile.username,
            passwordEnvVar: profile.passwordEnvVar,
            pollIntervalSec: profile.pollIntervalSec,
            enabled: profile.enabled,
          },
          runtimePassword: '',
        }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(extractErrorText(data.error, 'Router test failed.'))
      setRouterTestResult(data)
    } catch (err) {
      setDiagError(err instanceof Error ? err.message : 'Router test failed.')
    } finally {
      setDiagBusy(false)
    }
  }

  const filteredDevices = useMemo(() => {
    if (!overview) return []
    const q = deviceQuery.trim().toLowerCase()
    if (!q) return overview.devices
    return overview.devices.filter(
      (d) =>
        d.label.toLowerCase().includes(q) ||
        d.owner.toLowerCase().includes(q) ||
        d.ip.toLowerCase().includes(q) ||
        d.mac.toLowerCase().includes(q) ||
        d.topCategory.toLowerCase().includes(q),
    )
  }, [overview, deviceQuery])

  const filteredObservations = useMemo(() => {
    if (!overview) return []
    return overview.observations
      .filter((obs) => {
        if (selectedDeviceId && obs.deviceId !== selectedDeviceId) return false
        if (selectedCategory && obs.category !== selectedCategory) return false
        return true
      })
      .slice(0, 16)
  }, [overview, selectedDeviceId, selectedCategory])

  const maxBucketBytes = useMemo(() => {
    if (!overview) return 1
    return Math.max(
      1,
      ...overview.trafficSeries.map((b) => b.rxBytes + b.txBytes),
    )
  }, [overview])

  return (
    <section className="radar-wb section-pad" aria-label="RADAR Live Workbench">
      <div className="section-kicker">
        <span>{t.kickerLeft}</span>
        <span>{t.kickerRight}</span>
      </div>

      <div className="radar-wb-head">
        <div>
          <h2>{t.title}</h2>
          <p>{t.subtitle}</p>
        </div>
        <div className="radar-wb-head-actions">
          <span className="radar-engine-note">
            {source === 'go-daemon' ? t.sourceGo : t.sourceMirror}
          </span>
          <div className="radar-wb-btn-row">
            <button
              type="button"
              className="radar-btn"
              onClick={() => void fetchOverview()}
              disabled={loading}
            >
              <RefreshCw size={13} />
              {t.refresh}
            </button>
            <button
              type="button"
              className="radar-btn"
              onClick={() => void handleReset()}
              disabled={loading}
            >
              <RotateCcw size={13} />
              {t.reset}
            </button>
          </div>
        </div>
      </div>

      {error && (
        <div className="radar-alert radar-alert-error" role="alert">
          {error}
        </div>
      )}

      {loading && !overview ? (
        <div className="radar-loading">{t.loading}</div>
      ) : overview ? (
        <>
          <RadarKpiGrid
            overview={overview}
            labels={{
              kpiRx: t.kpiRx,
              kpiTx: t.kpiTx,
              kpiDevices: t.kpiDevices,
              kpiSignals: t.kpiSignals,
              kpiTopCat: t.kpiTopCat,
              kpiPeak: t.kpiPeak,
            }}
          />

          {/* Analytics Row: Traffic Pattern + Categories */}
          <div className="radar-two-col">
            <RadarTrafficBars
              overview={overview}
              maxBucketBytes={maxBucketBytes}
              title={t.trafficTitle}
              note={t.trafficNote}
            />
            <RadarCategoryList
              overview={overview}
              selectedCategory={selectedCategory}
              onSelect={setSelectedCategory}
              title={t.categoriesTitle}
              note={t.categoriesNote}
            />
          </div>

          {/* Device Identity Mapping Table */}
          <div className="radar-panel radar-panel-full">
            <div className="radar-panel-head radar-panel-head-wrap">
              <div>
                <span className="mono-label">03 / {t.devicesTitle}</span>
              </div>
              <div className="radar-search-box">
                <Search size={14} />
                <label className="sr-only" htmlFor="radar-device-search">
                  {t.devicesSearch}
                </label>
                <input
                  id="radar-device-search"
                  type="search"
                  value={deviceQuery}
                  onChange={(e) => setDeviceQuery(e.target.value)}
                  placeholder={t.devicesSearch}
                />
              </div>
            </div>

            {editingDevice && (
              <form className="radar-map-form" onSubmit={handleSaveMapping}>
                <div className="radar-map-form-head">
                  <span className="mono-label">
                    {t.editMapping}: {editingDevice.ip} ({editingDevice.mac})
                  </span>
                  <button
                    type="button"
                    className="radar-icon-btn"
                    onClick={() => setEditingDevice(null)}
                    aria-label={t.cancel}
                  >
                    <X size={15} />
                  </button>
                </div>
                <div className="radar-map-fields">
                  <label>
                    {t.labelField}
                    <input
                      value={editLabel}
                      onChange={(e) => setEditLabel(e.target.value)}
                      maxLength={80}
                      required
                    />
                  </label>
                  <label>
                    {t.ownerField}
                    <input
                      value={editOwner}
                      onChange={(e) => setEditOwner(e.target.value)}
                      maxLength={80}
                      required
                    />
                  </label>
                  <label>
                    {t.groupField}
                    <input
                      value={editGroup}
                      onChange={(e) => setEditGroup(e.target.value)}
                      maxLength={80}
                      required
                    />
                  </label>
                </div>
                {mappingError && <p className="radar-inline-error">{mappingError}</p>}
                <div className="radar-wb-btn-row">
                  <button type="submit" className="radar-btn radar-btn-acid" disabled={mappingBusy}>
                    {t.saveMapping}
                  </button>
                  <button
                    type="button"
                    className="radar-btn"
                    onClick={() => setEditingDevice(null)}
                  >
                    {t.cancel}
                  </button>
                </div>
              </form>
            )}

            <div className="radar-table-wrap">
              <table className="radar-table">
                <thead>
                  <tr>
                    <th>{t.colDevice}</th>
                    <th>{t.colOwner}</th>
                    <th>{t.colAddress}</th>
                    <th>{t.colTopCat}</th>
                    <th>{t.colSignals}</th>
                    <th>{t.colVolume}</th>
                    <th>{t.colAction}</th>
                  </tr>
                </thead>
                <tbody>
                  {filteredDevices.map((dev) => {
                    const isSelected = selectedDeviceId === dev.id
                    return (
                      <tr key={dev.id} className={isSelected ? 'is-selected' : ''}>
                        <td>
                          <button
                            type="button"
                            className="radar-device-pick"
                            onClick={() => setSelectedDeviceId(isSelected ? null : dev.id)}
                          >
                            <strong>{dev.label}</strong>
                            <small>{dev.hostname || dev.interface}</small>
                          </button>
                        </td>
                        <td>
                          <span>{dev.owner}</span>
                          <small>{dev.group}</small>
                        </td>
                        <td className="radar-mono-cell">
                          <span>{dev.ip}</span>
                          <small>{dev.mac}</small>
                        </td>
                        <td className="radar-cat-cell">{dev.topCategory}</td>
                        <td className="radar-mono-cell">{dev.queryCount}</td>
                        <td className="radar-mono-cell">
                          <span>{formatBytes(dev.rxBytes)}</span>
                          <small>↑ {formatBytes(dev.txBytes)}</small>
                        </td>
                        <td>
                          <button
                            type="button"
                            className="radar-btn radar-btn-sm"
                            onClick={() => startEditDevice(dev)}
                            aria-label={`${t.editMapping} ${dev.label}`}
                          >
                            <Pencil size={12} />
                            {t.editMapping}
                          </button>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </div>

          {/* Interactive Tools Deck + Recent Signals */}
          <div className="radar-two-col radar-tools-row">
            <div className="radar-panel">
              <div className="radar-tabs" role="tablist" aria-label="RADAR interactive tools">
                {(['ingest', 'classify', 'report', 'diagnostics', 'go-cli'] as ToolTab[]).map((tab) => (
                  <button
                    key={tab}
                    type="button"
                    role="tab"
                    aria-selected={activeTab === tab}
                    className={`radar-tab ${activeTab === tab ? 'is-active' : ''}`}
                    onClick={() => setActiveTab(tab)}
                  >
                    {t.tabs[tab]}
                  </button>
                ))}
              </div>

              {activeTab === 'ingest' && (
                <form className="radar-tool-body" onSubmit={handleIngestSubmit}>
                  <div className="radar-preset-bar">
                    <span className="mono-label">{t.presetLabel}</span>
                    <div className="radar-quick-domains">
                      {RADAR_SCENARIO_PRESETS.map((preset) => (
                        <button
                          key={preset.id}
                          type="button"
                          className="radar-btn radar-btn-sm"
                          onClick={() => {
                            setRouterName(preset.router)
                            setRawLog(preset.rawLog)
                            setIngestError(null)
                            setIngestNotice(null)
                          }}
                        >
                          {locale === 'id' ? preset.labelId : preset.labelEn}
                        </button>
                      ))}
                      <button
                        type="button"
                        className="radar-btn radar-btn-sm"
                        onClick={() => {
                          setRouterName('rb5009-workshop')
                          setRawLog(SAMPLE_MIKROTIK_LOG)
                          setIngestError(null)
                          setIngestNotice(null)
                        }}
                      >
                        {t.loadSample}
                      </button>
                    </div>
                  </div>
                  <div className="radar-field-row">
                    <label>
                      {t.ingestRouter}
                      <input
                        value={routerName}
                        onChange={(e) => setRouterName(e.target.value)}
                        maxLength={80}
                      />
                    </label>
                  </div>
                  <label className="radar-stack-label">
                    {t.ingestInput}
                    <textarea
                      rows={6}
                      value={rawLog}
                      onChange={(e) => setRawLog(e.target.value)}
                      placeholder="dns,packet query from 192.168.88.14: #4410 api.github.com. A"
                    />
                  </label>
                  {ingestError && (
                    <p className="radar-inline-error" role="alert">
                      {ingestError}
                    </p>
                  )}
                  {ingestNotice && (
                    <p className="radar-inline-ok" role="status">
                      {ingestNotice}
                    </p>
                  )}
                  <button type="submit" className="radar-btn radar-btn-acid" disabled={ingestBusy}>
                    {t.ingestSubmit}
                  </button>
                </form>
              )}

              {activeTab === 'classify' && (
                <div className="radar-tool-body">
                  <form className="radar-classify-form" onSubmit={handleClassifySubmit}>
                    <label className="radar-stack-label">
                      {t.classifyLabel}
                      <input
                        value={domainInput}
                        onChange={(e) => setDomainInput(e.target.value)}
                        placeholder={t.classifyPlaceholder}
                        maxLength={253}
                      />
                    </label>
                    <button type="submit" className="radar-btn radar-btn-acid" disabled={classifyBusy}>
                      {t.classifySubmit}
                    </button>
                  </form>

                  <div className="radar-quick-domains">
                    {['api.github.com', 'rr1.googlevideo.com', 'graph.instagram.com', 'nas.lan', 'doubleclick.net'].map(
                      (sample) => (
                        <button
                          key={sample}
                          type="button"
                          className="radar-btn radar-btn-sm"
                          onClick={(e) => void handleClassifySubmit(e, sample)}
                        >
                          {sample}
                        </button>
                      ),
                    )}
                  </div>

                  {classifyError && (
                    <p className="radar-inline-error" role="alert">
                      {classifyError}
                    </p>
                  )}

                  {classifyResult && (
                    <div className="radar-classify-out" data-testid="radar-classify-result">
                      <div>
                        <span className="mono-label">{t.classifyCategory}</span>
                        <strong>{classifyResult.category}</strong>
                      </div>
                      <div>
                        <span className="mono-label">{t.classifyRule}</span>
                        <code>{classifyResult.matchedRule}</code>
                      </div>
                      <div>
                        <span className="mono-label">{t.classifyConfidence}</span>
                        <code>{classifyResult.confidence.toUpperCase()}</code>
                      </div>
                      <p>{classifyResult.note}</p>
                    </div>
                  )}
                </div>
              )}

              {activeTab === 'report' && (
                <div className="radar-tool-body">
                  <div className="radar-report-bar">
                    <div className="radar-wb-btn-row" role="group" aria-label={t.reportFormatLabel}>
                      {(['markdown', 'csv', 'json'] as ReportFormat[]).map((fmt) => (
                        <button
                          key={fmt}
                          type="button"
                          className={`radar-btn radar-btn-sm ${reportFormat === fmt ? 'radar-btn-acid' : ''}`}
                          onClick={() => setReportFormat(fmt)}
                        >
                          {fmt.toUpperCase()}
                        </button>
                      ))}
                      <button
                        type="button"
                        aria-pressed={anonymizeReport}
                        className={`radar-btn radar-btn-sm ${anonymizeReport ? 'radar-btn-acid' : ''}`}
                        onClick={() => setAnonymizeReport((prev) => !prev)}
                      >
                        <Shield size={13} />
                        {locale === 'id'
                          ? anonymizeReport
                            ? 'Privasi: Anonim Aktif'
                            : 'Anonimkan Identitas'
                          : anonymizeReport
                            ? 'Privacy: Anonymized'
                            : 'Anonymize Identities'}
                      </button>
                    </div>
                    <div className="radar-wb-btn-row">
                      <button type="button" className="radar-btn radar-btn-sm" onClick={() => void handleCopyReport()}>
                        {copiedReport ? <Check size={13} /> : <Copy size={13} />}
                        {copiedReport ? t.copied : t.copyReport}
                      </button>
                      <button type="button" className="radar-btn radar-btn-sm" onClick={handleDownloadReport}>
                        <Download size={13} />
                        {t.downloadReport}
                      </button>
                    </div>
                  </div>
                  <pre className="radar-code-preview" data-testid="radar-report-preview">
                    {reportBusy ? t.loading : reportBody}
                  </pre>
                </div>
              )}

              {activeTab === 'diagnostics' && (
                <div className="radar-tool-body">
                  <div className="radar-diag-section">
                    <span className="mono-label">01 / DAEMON SETUP STATUS</span>
                    <div className="radar-wb-btn-row">
                      <button
                        type="button"
                        className="radar-btn radar-btn-sm"
                        onClick={handleFetchSetupStatus}
                        disabled={diagBusy}
                      >
                        {diagBusy ? 'Mengambil...' : locale === 'id' ? 'Muat Status' : 'Load Status'}
                      </button>
                    </div>
                    {diagError && <p className="radar-inline-error">{diagError}</p>}
                    {setupStatus && (
                      <pre className="radar-code-preview">{JSON.stringify(setupStatus, null, 2)}</pre>
                    )}
                  </div>

                  <div className="radar-diag-section">
                    <span className="mono-label">02 / ENVIRONMENT MONITORING</span>
                    <div className="radar-wb-btn-row">
                      <button
                        type="button"
                        className="radar-btn radar-btn-sm"
                        onClick={handleFetchEnvironment}
                        disabled={diagBusy}
                      >
                        {diagBusy ? 'Mengambil...' : locale === 'id' ? 'Muat Lingkungan' : 'Load Environment'}
                      </button>
                    </div>
                    {environment && (
                      <pre className="radar-code-preview">{JSON.stringify(environment, null, 2)}</pre>
                    )}
                  </div>

                  <div className="radar-diag-section">
                    <span className="mono-label">03 / MULTI-SITE & CLASSIFICATION SOURCES</span>
                    <div className="radar-wb-btn-row">
                      <button
                        type="button"
                        className="radar-btn radar-btn-sm"
                        onClick={() => void handleFetchLiveDashboard()}
                        disabled={diagBusy}
                      >
                        {diagBusy ? 'Mengambil...' : locale === 'id' ? 'Muat Dashboard Live' : 'Load Live Dashboard'}
                      </button>
                    </div>
                    <div className="radar-field-row">
                      <div>
                        <span className="mono-label">{locale === 'id' ? 'SITUS' : 'SITES'}</span>
                        <pre className="radar-code-preview">{JSON.stringify(liveSites, null, 2)}</pre>
                      </div>
                      <div>
                        <span className="mono-label">{locale === 'id' ? 'SUMBER KLASIFIKASI' : 'CLASSIFICATION SOURCES'}</span>
                        <pre className="radar-code-preview">{JSON.stringify(liveSources, null, 2)}</pre>
                      </div>
                    </div>
                  </div>

                  <div className="radar-diag-section">
                    <span className="mono-label">04 / ROUTER PROFILES & CONNECTIVITY TEST</span>
                    <div className="radar-wb-btn-row">
                      <button
                        type="button"
                        className="radar-btn radar-btn-sm"
                        onClick={handleFetchRouters}
                        disabled={diagBusy}
                      >
                        {diagBusy ? 'Memuat...' : locale === 'id' ? 'Muat Router' : 'Load Routers'}
                      </button>
                    </div>
                    {diagError && <p className="radar-inline-error">{diagError}</p>}

                    {routers.length === 0 ? (
                      <p className="radar-empty-feed">{locale === 'id' ? 'Belum ada router. Tambahkan di bawah.' : 'No routers yet. Add one below.'}</p>
                    ) : (
                      <ul className="radar-feed">
                        {routers.map((r) => (
                          <li key={r.id} className="radar-feed-item">
                            <div className="radar-feed-main">
                              <strong>{r.name}</strong>
                              <span className="radar-cat-cell">{r.host} · {r.protocol}:{r.port}</span>
                            </div>
                            <div className="radar-feed-meta">
                              <span>{r.enabled ? (locale === 'id' ? 'Aktif' : 'Enabled') : (locale === 'id' ? 'Nonaktif' : 'Disabled')}</span>
                              <span>{r.lastCheckOk ? (locale === 'id' ? 'OK' : 'OK') : (locale === 'id' ? 'Gagal' : 'Failed')}</span>
                            </div>
                            <div className="radar-feed-meta">
                              <button
                                type="button"
                                className="radar-btn radar-btn-sm"
                                onClick={() => handleTestRouter(r)}
                                disabled={diagBusy}
                              >
                                {locale === 'id' ? 'Uji Koneksi' : 'Test Connectivity'}
                              </button>
                              <button
                                type="button"
                                className="radar-btn radar-btn-sm radar-btn-ghost"
                                onClick={() => handleDeleteRouter(r.id)}
                                disabled={diagBusy}
                              >
                                {locale === 'id' ? 'Hapus' : 'Delete'}
                              </button>
                            </div>
                          </li>
                        ))}
                      </ul>
                    )}

                    <form className="radar-tool-body" onSubmit={handleCreateRouter} style={{ marginTop: '16px' }}>
                      <span className="mono-label">{locale === 'id' ? 'TAMBAH ROUTER BARU' : 'ADD NEW ROUTER'}</span>
                      <div className="radar-field-row">
                        <label>
                          {locale === 'id' ? 'Preset Koneksi' : 'Connection Preset'}
                          <select
                            value={routerPreset}
                            onChange={(e) => {
                              const preset = e.target.value as 'syslog' | 'rest-http' | 'rest-https'
                              setRouterPreset(preset)
                              setNewRouterProto(preset === 'rest-http' ? 'http' : 'https')
                              setNewRouterPort(preset === 'syslog' ? 5514 : preset === 'rest-http' ? 80 : 443)
                            }}
                          >
                            <option value="rest-https">RouterOS v7 REST · HTTPS :443</option>
                            <option value="rest-http">RouterOS v7 REST · HTTP :80</option>
                            <option value="syslog">Legacy Syslog · UDP :5514</option>
                          </select>
                        </label>
                      </div>
                      <div className="radar-field-row">
                        <label>
                          {locale === 'id' ? 'Nama Router' : 'Router Name'}
                          <input
                            value={newRouterName}
                            onChange={(e) => setNewRouterName(e.target.value)}
                            placeholder="MikroTik Utama"
                            required
                          />
                        </label>
                        <label>
                          {locale === 'id' ? 'Host / IP' : 'Host / IP'}
                          <input
                            value={newRouterHost}
                            onChange={(e) => setNewRouterHost(e.target.value)}
                            placeholder="192.168.88.1"
                            required
                          />
                        </label>
                      </div>
                      <div className="radar-field-row">
                        <label>
                          Protocol
                          <select value={newRouterProto} onChange={(e) => setNewRouterProto(e.target.value as 'http' | 'https')}>
                            <option value="http">HTTP</option>
                            <option value="https">HTTPS</option>
                          </select>
                        </label>
                        <label>
                          Port
                          <input
                            type="number"
                            value={newRouterPort}
                            onChange={(e) => setNewRouterPort(Number(e.target.value))}
                            min="1"
                            max="65535"
                          />
                        </label>
                        <label>
                          {locale === 'id' ? 'Interval Poll (s)' : 'Poll Interval (s)'}
                          <input
                            type="number"
                            value={newRouterPoll}
                            onChange={(e) => setNewRouterPoll(Number(e.target.value))}
                            min="10"
                            max="3600"
                          />
                        </label>
                      </div>
                      <div className="radar-field-row">
                        <label>
                          Username
                          <input
                            value={newRouterUser}
                            onChange={(e) => setNewRouterUser(e.target.value)}
                            placeholder="radar-readonly"
                          />
                        </label>
                        <label>
                          Password Env Var
                          <input
                            value={newRouterPassEnv}
                            onChange={(e) => setNewRouterPassEnv(e.target.value)}
                            placeholder="RADAR_MIKROTIK_PASSWORD"
                          />
                        </label>
                      </div>
                      <label style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                        <input
                          type="checkbox"
                          checked={newRouterEnabled}
                          onChange={(e) => setNewRouterEnabled(e.target.checked)}
                        />
                        {locale === 'id' ? 'Aktifkan polling otomatis' : 'Enable periodic polling'}
                      </label>
                      <button type="submit" className="radar-btn radar-btn-acid" disabled={diagBusy}>
                        {locale === 'id' ? 'Simpan Router' : 'Save Router'}
                      </button>
                    </form>
                  </div>

                  {routerTestResult && (
                    <div className="radar-diag-section" style={{ marginTop: '16px' }}>
                      <span className="mono-label">TEST RESULT</span>
                      <pre className="radar-code-preview">{JSON.stringify(routerTestResult, null, 2)}</pre>
                    </div>
                  )}
                </div>
              )}

              {activeTab === 'go-cli' && (
                <div className="radar-tool-body">
                  <p className="radar-go-intro">{t.goIntro}</p>

                  <div className="radar-ros-gen">
                    <div className="radar-report-bar">
                      <span className="mono-label">{t.rosTitle}</span>
                      <button
                        type="button"
                        className="radar-btn radar-btn-sm radar-btn-acid"
                        onClick={() => void handleCopyScript()}
                      >
                        {copiedScript ? <Check size={13} /> : <Copy size={13} />}
                        {copiedScript ? t.rosCopied : t.rosCopy}
                      </button>
                    </div>
                    <div className="radar-ros-fields">
                      <label>
                        {t.rosHost}
                        <input
                          value={rosHost}
                          onChange={(e) => setRosHost(e.target.value)}
                          maxLength={64}
                          placeholder="192.168.88.10"
                        />
                      </label>
                      <label>
                        {t.rosPort}
                        <input
                          value={rosPort}
                          onChange={(e) => setRosPort(e.target.value)}
                          maxLength={5}
                          placeholder="5514"
                        />
                      </label>
                    </div>
                    <pre className="radar-code-preview" data-testid="radar-ros-script">
                      {mikrotikScript}
                    </pre>
                  </div>

                  <pre className="radar-code-preview">{`# 1. First-run superuser + initial MikroTik router setup (locks after completion)
cd apps/radar
go run ./cmd/radar setup --data ./data/radar-state.json --username operator --router-host 192.168.88.1

# 2. Run Go unit tests & start local RADAR daemon (127.0.0.1:8787)
npm run radar:test
npm run radar:serve

# 3. Local operator recovery or offline CLI log analysis
go run ./cmd/radar reset-password --data ./data/radar-state.json --username operator
go run ./cmd/radar analyze --file ./configs/sample-mikrotik.log --format markdown`}</pre>
                </div>
              )}
            </div>

            <RadarSignalFeed
              observations={filteredObservations}
              hasFilter={Boolean(selectedDeviceId || selectedCategory)}
              onClearFilter={() => {
                setSelectedDeviceId(null)
                setSelectedCategory(null)
              }}
              title={t.feedTitle}
              clearFilter={t.clearFilter}
              noSignals={t.noSignals}
            />
          </div>

          <RadarOpsGrid locale={locale} />
        </>
      ) : null}
    </section>
  )
}
