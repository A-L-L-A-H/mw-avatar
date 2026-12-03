import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  AvatarButton,
  AvatarDivider,
  AvatarEmptyState,
  AvatarInstrumentBay,
  AvatarMarkGlyph,
  AvatarMetricCell,
  AvatarNotice,
  AvatarSectionKicker,
  AvatarSpecimenPlate,
  AvatarStatusLabel,
} from '@avatar/ui'

type Screen = 'onboarding' | 'login' | 'dashboard'

interface SetupStatus {
  needsSetup: boolean
  setupCompleted: boolean
  dataMode: 'live' | 'demo-seeded'
  legacyDetected: boolean
  routersConfigured: number
  superuserConfigured: boolean
}

interface Overview {
  engine: string
  version: string
  generatedAt: string
  totalRxBytes: number
  totalTxBytes: number
  activeDevices: number
  totalSignals: number
  topCategory: string
  peakHour: string
  categories: Array<{
    category: string
    queries: number
    totalBytes: number
    sharePct: number
    topDomains: string[]
  }>
  devices: Array<{
    id: string
    ip: string
    label?: string
    hostname?: string
    topCategory: string
    rxBytes: number
    txBytes: number
  }>
}

interface Environment {
  enabled: boolean
  dataMode: 'live' | 'demo-seeded'
  storage: {
    mode: string
    filePath?: string
    exists: boolean
  }
}

interface Router {
  id: string
  name: string
  host: string
  protocol: string
  port: number
  enabled: boolean
  lastCheckOK: boolean
}

interface AuditLogEntry {
  id: string
  timestamp: string
  actorUsername: string
  action: string
  targetType: string
  targetId?: string
  details?: string
}

interface PrivacyNotice {
  notice: Record<string, unknown>
  retentionPolicy: Record<string, unknown>
}

interface BackupVerifyResult {
  status: string
  sha256: string
  devices: number
  observations: number
  routers: number
  users: number
}

const tokenKey = 'radar_token'

function fmtBytes(n: number): string {
  if (n < 1024) return `${n} B`
  const units = ['KB', 'MB', 'GB', 'TB']
  let i = -1
  do {
    n /= 1024
    i++
  } while (n >= 1024 && i < units.length - 1)
  return `${n.toFixed(1)} ${units[i]}`
}

export default function App() {
  const [screen, setScreen] = useState<Screen>('onboarding')
  const [token, setToken] = useState<string>(() => localStorage.getItem(tokenKey) || '')
  const [setupStatus, setSetupStatus] = useState<SetupStatus | null>(null)
  const [overview, setOverview] = useState<Overview | null>(null)
  const [environment, setEnvironment] = useState<Environment | null>(null)
  const [routers, setRouters] = useState<Router[]>([])
  const [error, setError] = useState('')
  const [step, setStep] = useState(1)

  // Onboarding form state
  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [routerName, setRouterName] = useState('')
  const [routerHost, setRouterHost] = useState('')
  const [routerProtocol, setRouterProtocol] = useState('http')
  const [routerPort, setRouterPort] = useState('80')
  const [routerUser, setRouterUser] = useState('')
  const [routerPass, setRouterPass] = useState('')

  // Login state
  const [loginUser, setLoginUser] = useState('')
  const [loginPass, setLoginPass] = useState('')

  // Report export state. Empty from/to mean "no limit"; the server interprets bare dates in tz.
  const [reportFrom, setReportFrom] = useState('')
  const [reportTo, setReportTo] = useState('')
  const [reportTz, setReportTz] = useState(
    () => Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC',
  )
  const [exporting, setExporting] = useState('')

  // AV-030 governance state
  const [governanceTab, setGovernanceTab] = useState(false)
  const [retention, setRetention] = useState<Record<string, number>>({
    observationDays: 0,
    trafficBucketDays: 0,
    deviceSessionDays: 0,
    auditLogDays: 0,
    edgeSyncHistoryDays: 0,
    edgeSpoolSentDays: 0,
  })
  const [auditEntries, setAuditEntries] = useState<AuditLogEntry[]>([])
  const [privacy, setPrivacy] = useState<PrivacyNotice | null>(null)
  const [backupResult, setBackupResult] = useState<string>('')
  const [governanceBusy, setGovernanceBusy] = useState(false)

  const api = useCallback(
    async (path: string, init: RequestInit = {}) => {
      const headers = new Headers(init.headers || {})
      headers.set('Accept', 'application/json')
      if (init.body && !(init.body instanceof FormData)) headers.set('Content-Type', 'application/json')
      if (token) headers.set('Authorization', `Bearer ${token}`)
      const res = await fetch(path, { ...init, headers })
      const data = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error((data as { error?: string }).error || 'Request gagal')
      return data
    },
    [token],
  )

  const loadDashboard = useCallback(async () => {
    try {
      const [o, e, r] = await Promise.all([
        api('/api/v1/overview'),
        api('/api/v1/environment'),
        api('/api/v1/routers'),
      ])
      setOverview(o as Overview)
      setEnvironment(e as Environment)
      setRouters(((r as { routers: Router[] }).routers) || [])
      setError('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal memuat data')
    }
  }, [api])

  useEffect(() => {
    let cancelled = false
    const bootstrap = async () => {
      try {
        const st = (await api('/api/v1/setup/status')) as SetupStatus
        if (cancelled) return
        setSetupStatus(st)
        if (st.needsSetup) {
          setScreen('onboarding')
          return
        }
        if (!token) {
          setScreen('login')
          return
        }
        await api('/api/v1/auth/me')
        setScreen('dashboard')
        await loadDashboard()
      } catch {
        if (!cancelled) {
          localStorage.removeItem(tokenKey)
          setToken('')
          setScreen('login')
        }
      }
    }
    void bootstrap()
    return () => {
      cancelled = true
    }
  }, [api, loadDashboard, token])

  const handleNext1 = () => {
    if (username.trim().length < 3) {
      setError('Username minimal 3 karakter.')
      return
    }
    if (password.length < 10) {
      setError('Password minimal 10 karakter.')
      return
    }
    setError('')
    setStep(2)
  }

  const handleFinish = async () => {
    setError('')
    try {
      const payload: Record<string, unknown> = {
        username: username.trim(),
        email: email.trim(),
        password,
      }
      if (routerHost.trim()) {
        payload.initialRouter = {
          name: routerName.trim() || 'MikroTik Utama',
          vendor: 'mikrotik',
          host: routerHost.trim(),
          protocol: routerProtocol,
          port: Number(routerPort) || 80,
          username: routerUser.trim(),
          pollIntervalSec: 60,
          enabled: true,
        }
      }
      const res = (await api('/api/v1/setup/complete', {
        method: 'POST',
        body: JSON.stringify(payload),
      })) as { token?: string }
      if (res.token) {
        localStorage.setItem(tokenKey, res.token)
        setToken(res.token)
      }
      setStep(3)
      setScreen('dashboard')
      await loadDashboard()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Setup gagal')
    }
  }

  const handleLogin = async () => {
    setError('')
    try {
      const res = (await api('/api/v1/auth/login', {
        method: 'POST',
        body: JSON.stringify({ username: loginUser.trim(), password: loginPass }),
      })) as { token?: string }
      if (res.token) {
        localStorage.setItem(tokenKey, res.token)
        setToken(res.token)
      }
      setScreen('dashboard')
      await loadDashboard()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Login gagal')
    }
  }

  const handleLogout = async () => {
    try {
      await api('/api/v1/auth/logout', { method: 'POST' })
    } catch {
      // ignore
    }
    localStorage.removeItem(tokenKey)
    setToken('')
    setScreen('login')
  }

  const loadGovernance = useCallback(async () => {
    setGovernanceBusy(true)
    try {
      const [retRes, auditRes, privacyRes] = await Promise.all([
        api('/api/v1/retention'),
        api('/api/v1/audit?limit=50'),
        api('/api/v1/privacy'),
      ])
      const p = ((retRes as { policy?: Record<string, unknown> }).policy || {}) as Record<string, number>
      setRetention({
        observationDays: Number(p.observationDays || 0),
        trafficBucketDays: Number(p.trafficBucketDays || 0),
        deviceSessionDays: Number(p.deviceSessionDays || 0),
        auditLogDays: Number(p.auditLogDays || 0),
        edgeSyncHistoryDays: Number(p.edgeSyncHistoryDays || 0),
        edgeSpoolSentDays: Number(p.edgeSpoolSentDays || 0),
      })
      setAuditEntries(((auditRes as { entries?: AuditLogEntry[] }).entries) || [])
      setPrivacy(privacyRes as PrivacyNotice)
      setError('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal memuat governance')
    } finally {
      setGovernanceBusy(false)
    }
  }, [api])

  const saveRetention = async () => {
    setGovernanceBusy(true)
    setError('')
    try {
      await api('/api/v1/retention', {
        method: 'PUT',
        body: JSON.stringify(retention),
      })
      await loadGovernance()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan retention')
    } finally {
      setGovernanceBusy(false)
    }
  }

  const purgeRetention = async () => {
    setGovernanceBusy(true)
    setError('')
    try {
      const res = (await api('/api/v1/retention/purge', { method: 'POST' })) as { result?: Record<string, number> }
      const total = Object.values(res.result || {}).reduce((sum, n) => sum + Number(n || 0), 0)
      setBackupResult(`Purge selesai: ${total} baris dihapus.`)
      await loadGovernance()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menjalankan purge')
    } finally {
      setGovernanceBusy(false)
    }
  }

  const verifyBackup = async (file: File) => {
    setGovernanceBusy(true)
    setError('')
    setBackupResult('')
    try {
      const form = new FormData()
      form.append('backup', file)
      const res = (await api('/api/v1/backup/verify', { method: 'POST', body: form })) as BackupVerifyResult
      setBackupResult(`${res.status} · SHA256 ${res.sha256.slice(0, 16)}… · ${res.devices} device · ${res.observations} observasi · ${res.routers} router`)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Verifikasi backup gagal')
    } finally {
      setGovernanceBusy(false)
    }
  }

  // Downloads the server-side report as a file. The report API applies the member's identity
  // scope first and the requested range second, so the export can never widen visibility.
  const handleExport = async (format: 'csv' | 'md' | 'json') => {
    setError('')
    setExporting(format)
    try {
      const q = new URLSearchParams({ format })
      if (reportFrom) q.set('from', reportFrom)
      if (reportTo) q.set('to', reportTo)
      if (reportTz.trim()) q.set('tz', reportTz.trim())
      const headers = new Headers()
      headers.set('Accept', '*/*')
      if (token) headers.set('Authorization', `Bearer ${token}`)
      const res = await fetch(`/api/v1/report?${q.toString()}`, { headers })
      if (!res.ok) {
        const data = (await res.json().catch(() => ({}))) as { error?: string }
        throw new Error(data.error || 'Export gagal')
      }
      const blob = await res.blob()
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `radar-report-${new Date().toISOString().slice(0, 10)}.${format}`
      document.body.appendChild(link)
      link.click()
      link.remove()
      URL.revokeObjectURL(url)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Export gagal')
    } finally {
      setExporting('')
    }
  }

  const stats = useMemo(() => {
    if (!overview) return []
    return [
      { label: 'RX', value: fmtBytes(overview.totalRxBytes), note: 'OBSERVED RX' },
      { label: 'TX', value: fmtBytes(overview.totalTxBytes), note: 'OBSERVED TX' },
      { label: 'DEVICES', value: overview.activeDevices, note: 'MAPPED' },
      { label: 'SIGNALS', value: overview.totalSignals, note: 'METADATA' },
      { label: 'TOP CATEGORY', value: overview.topCategory, note: 'DOMAIN' },
      { label: 'PEAK HOUR', value: overview.peakHour, note: 'UTC' },
      { label: 'ROUTERS', value: routers.length, note: 'CONFIGURED' },
      { label: 'STORAGE', value: environment?.storage?.exists ? 'FILE' : 'MEMORY', note: environment?.storage?.exists ? environment.storage.filePath || '' : 'NO PERSIST' },
    ]
  }, [overview, routers.length, environment])

  return (
    <div className="app-shell">
      <header className="app-header">
        <AvatarMarkGlyph size={34} variant="reversed" />
        <span className="app-title">RADAR<span>.</span></span>
        <span className="app-header-meta">
          <span>{setupStatus?.dataMode === 'demo-seeded' ? 'DEMO SEEDED' : 'LIVE'}</span>
          <i className="split-bar" aria-hidden="true" />
          <span>
            {screen === 'onboarding' ? 'SETUP PERTAMA' : screen === 'login' ? 'BELUM MASUK' : 'MASUK'}
          </span>
          {screen === 'dashboard' && (
            <AvatarButton tone="ghost" onClick={handleLogout}>
              KELUAR
            </AvatarButton>
          )}
        </span>
      </header>

      <main>
        {screen === 'onboarding' && (
          <AvatarSpecimenPlate
            serial="SERIAL 001 · FIRST RUN"
            meta="SETUP"
            footerLeft="RADIUS 0PX · TOUCH 44PX"
            footerRight="OFFLINE-FIRST"
          >
            <AvatarSectionKicker
              left="RADAR / ONBOARDING"
              right="SEMUA DATA DI KOMPUTER INI"
            />
            <h2 style={{ font: '900 42px/1 var(--font-barlow)', margin: 0 }}>
              Selamat datang di RADAR.
            </h2>
            <p className="muted">Tiga langkah singkat. Tidak perlu browser, tidak perlu cloud.</p>
            <div className="steps">
              <i className={`step ${step >= 1 ? 'on' : ''}`} />
              <i className={`step ${step >= 2 ? 'on' : ''}`} />
              <i className={`step ${step >= 3 ? 'on' : ''}`} />
            </div>

            {step === 1 && (
              <div>
                <span className="mono-label">01 · AKUN ADMIN LOKAL</span>
                <form>
                  <label htmlFor="username">Username admin</label>
                  <input id="username" value={username} onChange={(e) => setUsername(e.target.value)} placeholder="operator" />
                  <label htmlFor="email">Email (opsional)</label>
                  <input id="email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="ops@example.com" />
                  <label htmlFor="password">Password (minimal 10 karakter)</label>
                  <input id="password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
                  <div className="actions">
                    <AvatarButton tone="merah" onClick={handleNext1}>
                      LANJUT
                    </AvatarButton>
                  </div>
                </form>
              </div>
            )}

            {step === 2 && (
              <div>
                <span className="mono-label">02 · ROUTER MIKROTIK (OPSIONAL)</span>
                <p className="muted">Isi kalau sudah punya router. Bisa dilewati dan diisi nanti.</p>
                <div className="form-grid">
                  <div>
                    <label htmlFor="routerName">Nama router</label>
                    <input id="routerName" value={routerName} onChange={(e) => setRouterName(e.target.value)} placeholder="MikroTik Utama" />
                  </div>
                  <div>
                    <label htmlFor="routerHost">IP / host router</label>
                    <input id="routerHost" value={routerHost} onChange={(e) => setRouterHost(e.target.value)} placeholder="192.168.88.1" />
                  </div>
                  <div>
                    <label htmlFor="routerProtocol">Protocol</label>
                    <select id="routerProtocol" value={routerProtocol} onChange={(e) => setRouterProtocol(e.target.value)}>
                      <option value="http">HTTP</option>
                      <option value="https">HTTPS</option>
                    </select>
                  </div>
                  <div>
                    <label htmlFor="routerPort">Port REST</label>
                    <input id="routerPort" type="number" value={routerPort} onChange={(e) => setRouterPort(e.target.value)} />
                  </div>
                  <div>
                    <label htmlFor="routerUser">Username router</label>
                    <input id="routerUser" value={routerUser} onChange={(e) => setRouterUser(e.target.value)} placeholder="radar-readonly" />
                  </div>
                  <div>
                    <label htmlFor="routerPass">Password router (opsional)</label>
                    <input id="routerPass" type="password" value={routerPass} onChange={(e) => setRouterPass(e.target.value)} placeholder="••••••••" />
                  </div>
                </div>
                <div className="actions">
                  <AvatarButton tone="ghost" onClick={() => setStep(1)}>
                    KEMBALI
                  </AvatarButton>
                  <AvatarButton tone="merah" onClick={handleFinish}>
                    SELESAIKAN SETUP
                  </AvatarButton>
                </div>
              </div>
            )}

            {step === 3 && (
              <AvatarNotice tone="ok" title="OK · SETUP TERVERIFIKASI">
                <p>Akun admin dan preferensi router tersimpan di perangkat ini.</p>
              </AvatarNotice>
            )}

            {error && <div className="error">{error}</div>}
          </AvatarSpecimenPlate>
        )}

        {screen === 'login' && (
          <AvatarSpecimenPlate
            serial="SERIAL 002 · ACCESS GATE"
            meta="AUTH"
            footerLeft="PBKDF2 · 120K ITERATION"
            footerRight="HMAC SESSION"
          >
            <AvatarSectionKicker left="RADAR / ACCESS GATE" right="BEARER SESSION" />
            <h2 style={{ font: '900 42px/1 var(--font-barlow)', margin: 0 }}>Masuk.</h2>
            <p className="muted">Gunakan akun admin yang dibuat saat onboarding pertama.</p>
            <form>
              <label htmlFor="loginUser">Username</label>
              <input id="loginUser" value={loginUser} onChange={(e) => setLoginUser(e.target.value)} />
              <label htmlFor="loginPass">Password</label>
              <input id="loginPass" type="password" value={loginPass} onChange={(e) => setLoginPass(e.target.value)} />
              <div className="actions">
                <AvatarButton tone="merah" onClick={handleLogin}>
                  MASUK
                </AvatarButton>
              </div>
            </form>
            {error && (
              <AvatarNotice tone="alert" title="ALERT · LOGIN GAGAL">
                <p>{error}</p>
              </AvatarNotice>
            )}
          </AvatarSpecimenPlate>
        )}

        {screen === 'dashboard' && (
          <>
            <AvatarSectionKicker
              left="RADAR / TELEMETRY BENCH"
              right={setupStatus?.dataMode === 'demo-seeded' ? 'DEMO VIEW' : 'LIVE VIEW'}
            />
            <AvatarInstrumentBay
              kicker="INSTRUMENT BAY · OBSIDIAN CHASSIS"
              status={environment?.dataMode === 'demo-seeded' ? 'DEMO SEEDED' : 'NOMINAL · LIVE'}
              tone="ok"
            >
              <div className="metrics-grid">
                {stats.map((s) => (
                  <AvatarMetricCell key={s.label} label={s.label} value={s.value} note={s.note} />
                ))}
              </div>
              <AvatarDivider label="CATEGORY / ROUTER / DEVICE" />
              <div className="panel-grid">
                <div>
                  <span className="mono-label">RINGKASAN KATEGORI</span>
                  {overview?.categories?.length ? (
                    overview.categories.map((c) => (
                      <div key={c.category} style={{ marginBottom: 12 }}>
                        <div className="category-row">
                          <span>{c.category}</span>
                          <span>
                            {c.sharePct}% · {fmtBytes(c.totalBytes)}
                          </span>
                        </div>
                        <div className="category-bar">
                          <i style={{ width: `${Math.max(2, Math.min(100, c.sharePct))}%` }} />
                        </div>
                        <div className="muted">{c.topDomains.join(' · ')}</div>
                      </div>
                    ))
                  ) : (
                    <AvatarEmptyState
                      kicker="EMPTY"
                      title="Belum ada data."
                      description="Ingest log MikroTik atau hubungkan router untuk mengisi bench ini."
                    />
                  )}
                </div>
                <div>
                  <span className="mono-label">ROUTER</span>
                  {routers.length ? (
                    routers.map((r) => (
                      <div
                        key={r.id}
                        style={{
                          display: 'flex',
                          justifyContent: 'space-between',
                          gap: 12,
                          padding: '10px 0',
                          borderBottom: '1px solid var(--line-on-dark)',
                        }}
                      >
                        <div>
                          <b>{r.name}</b>
                          <div className="muted">
                            {r.host} · {r.protocol}:{r.port}
                          </div>
                        </div>
                        <AvatarStatusLabel
                          label={r.enabled ? (r.lastCheckOK ? 'SEHAT' : 'GAGAL') : 'NONAKTIF'}
                          tone={r.enabled && r.lastCheckOK ? 'ok' : 'alert'}
                        />
                      </div>
                    ))
                  ) : (
                    <AvatarEmptyState
                      kicker="EMPTY"
                      title="Belum ada router."
                      description="Isi router saat onboarding atau tambahkan melalui API daemon."
                    />
                  )}
                </div>
                <div>
                  <span className="mono-label">PERANGKAT</span>
                  {overview?.devices?.length ? (
                    <table>
                      <thead>
                        <tr>
                          <th>Perangkat</th>
                          <th>IP</th>
                          <th>Kategori</th>
                          <th>Total</th>
                        </tr>
                      </thead>
                      <tbody>
                        {overview.devices.slice(0, 10).map((d) => (
                          <tr key={d.id}>
                            <td>{d.label || d.hostname || d.ip}</td>
                            <td>{d.ip}</td>
                            <td>{d.topCategory}</td>
                            <td>{fmtBytes(d.rxBytes + d.txBytes)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  ) : (
                    <AvatarEmptyState
                      kicker="EMPTY"
                      title="Belum ada perangkat."
                      description="Telemetry akan muncul setelah log dibaca."
                    />
                  )}
                </div>
              </div>
              <AvatarDivider label="GOVERNANCE / RETENTION / AUDIT" />
              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 12 }}>
                  <span className="mono-label">TATA KELOLA DATA</span>
                  <AvatarButton
                    tone="ghost"
                    onClick={() => {
                      const next = !governanceTab
                      setGovernanceTab(next)
                      if (next) void loadGovernance()
                    }}
                  >
                    {governanceTab ? 'TUTUP' : 'BUKA'}
                  </AvatarButton>
                </div>
                {governanceTab && (
                  <>
                    <p className="muted">
                      Retensi 0 hari berarti disimpan selamanya. Perubahan dan purge hanya dapat
                      dilakukan oleh Super Admin dan tercatat di audit log.
                    </p>
                    <div className="form-grid">
                      {[
                        ['observationDays', 'Observasi (hari)'],
                        ['trafficBucketDays', 'Traffic bucket (hari)'],
                        ['deviceSessionDays', 'Sesi perangkat (hari)'],
                        ['auditLogDays', 'Audit log (hari)'],
                        ['edgeSyncHistoryDays', 'Riwayat edge sync (hari)'],
                        ['edgeSpoolSentDays', 'Edge spool terkirim (hari)'],
                      ].map(([key, label]) => (
                        <div key={key}>
                          <label htmlFor={`ret-${key}`}>{label}</label>
                          <input
                            id={`ret-${key}`}
                            type="number"
                            min={0}
                            value={retention[key]}
                            onChange={(e) =>
                              setRetention((prev) => ({
                                ...prev,
                                [key]: Math.max(0, Number(e.target.value) || 0),
                              }))
                            }
                          />
                        </div>
                      ))}
                    </div>
                    <div className="actions" style={{ marginTop: 12 }}>
                      <AvatarButton tone="merah" onClick={() => void saveRetention()} disabled={governanceBusy}>
                        SIMPAN RETENSI
                      </AvatarButton>
                      <AvatarButton tone="ghost" onClick={() => void purgeRetention()} disabled={governanceBusy}>
                        JALANKAN PURGE
                      </AvatarButton>
                    </div>
                    <AvatarDivider label="AUDIT LOG" />
                    {auditEntries.length ? (
                      <table>
                        <thead>
                          <tr>
                            <th>Waktu</th>
                            <th>Aktor</th>
                            <th>Aksi</th>
                            <th>Detail</th>
                          </tr>
                        </thead>
                        <tbody>
                          {auditEntries.slice(0, 25).map((entry) => (
                            <tr key={entry.id}>
                              <td>{new Date(entry.timestamp).toLocaleString()}</td>
                              <td>{entry.actorUsername}</td>
                              <td>{entry.action}</td>
                              <td>{entry.details || entry.targetType}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    ) : (
                      <AvatarEmptyState kicker="EMPTY" title="Belum ada audit log." description="Aktivitas akan muncul di sini." />
                    )}
                    <AvatarDivider label="PRIVACY NOTICE" />
                    <p className="muted">{String(privacy?.notice?.summary || 'Memuat…')}</p>
                    <AvatarDivider label="BACKUP VERIFY DRILL" />
                    <input
                      type="file"
                      accept="application/json,.json"
                      onChange={(e) => {
                        const file = e.target.files?.[0]
                        if (file) void verifyBackup(file)
                      }}
                    />
                    {backupResult && <p className="muted">{backupResult}</p>}
                  </>
                )}
              </div>
              <AvatarDivider label="EXPORT / REPORT WINDOW" />
              <div>
                <span className="mono-label">UNDUH LAPORAN</span>
                <p className="muted">
                  Rentang diterapkan setelah scoping akun. Tanggal kosong berarti tanpa batas.
                  Zona waktu memakai nama IANA (contoh: Asia/Jakarta).
                </p>
                <div className="form-grid">
                  <div>
                    <label htmlFor="reportFrom">Dari (opsional)</label>
                    <input
                      id="reportFrom"
                      type="date"
                      value={reportFrom}
                      onChange={(e) => setReportFrom(e.target.value)}
                    />
                  </div>
                  <div>
                    <label htmlFor="reportTo">Sampai (opsional)</label>
                    <input
                      id="reportTo"
                      type="date"
                      value={reportTo}
                      onChange={(e) => setReportTo(e.target.value)}
                    />
                  </div>
                  <div>
                    <label htmlFor="reportTz">Zona waktu (IANA)</label>
                    <input
                      id="reportTz"
                      value={reportTz}
                      onChange={(e) => setReportTz(e.target.value)}
                      placeholder="Asia/Jakarta"
                    />
                  </div>
                </div>
                <div className="actions" style={{ marginTop: 12 }}>
                  <AvatarButton
                    tone="merah"
                    onClick={() => void handleExport('csv')}
                    disabled={exporting !== ''}
                  >
                    {exporting === 'csv' ? 'MENYIAPKAN…' : 'EXPORT CSV'}
                  </AvatarButton>
                  <AvatarButton
                    tone="ghost"
                    onClick={() => void handleExport('md')}
                    disabled={exporting !== ''}
                  >
                    {exporting === 'md' ? 'MENYIAPKAN…' : 'EXPORT MARKDOWN'}
                  </AvatarButton>
                  <AvatarButton
                    tone="ghost"
                    onClick={() => void handleExport('json')}
                    disabled={exporting !== ''}
                  >
                    {exporting === 'json' ? 'MENYIAPKAN…' : 'EXPORT JSON'}
                  </AvatarButton>
                </div>
                {error && (
                  <AvatarNotice tone="alert" title="ALERT · EXPORT GAGAL">
                    <p>{error}</p>
                  </AvatarNotice>
                )}
              </div>
            </AvatarInstrumentBay>
          </>
        )}
      </main>

      <footer className="app-footer">
        <span>RADAR DESKTOP · FILE 001</span>
        <span>06°S · OFFLINE-FIRST</span>
      </footer>
    </div>
  )
}
