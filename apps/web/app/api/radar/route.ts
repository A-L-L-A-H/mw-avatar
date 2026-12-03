import { NextRequest, NextResponse } from 'next/server'
import { extractSandboxSessionKey } from '@/lib/api-kit'
import {
  anonymizeRadarOverview,
  buildRadarOverview,
  classifyDomain,
  createSeedDataset,
  formatUsageReport,
  parseMikrotikLines,
  type RadarDevice,
  type RadarObservation,
  type RadarOverview,
} from '@/lib/radar-engine'
import { validateRadarDaemonUrl } from '@/lib/workshop-utils'
import { getRequestClientKey, radarWriteRateLimiter } from '@/lib/security/rate-limit'

export const dynamic = 'force-dynamic'

const MAX_INGEST_LINES = 500
const MAX_LABEL_LENGTH = 80
const MAX_DOMAIN_LENGTH = 253
const MAX_STORED_OBSERVATIONS = 2000
const MAX_SANDBOX_SESSIONS = 200
const SANDBOX_TTL_MS = 30 * 60 * 1000 // 30 minutes

const NO_STORE_HEADERS = {
  'Cache-Control': 'no-store, max-age=0',
} as const

function jsonNoStore(body: unknown, status = 200) {
  return NextResponse.json(body, { status, headers: NO_STORE_HEADERS })
}

interface LocalRadarState {
  devices: Map<string, RadarDevice>
  observations: RadarObservation[]
  lastAccessedAt: number
}

const globalForRadar = globalThis as typeof globalThis & {
  __avatarRadarSessions?: Map<string, LocalRadarState>
}

function getSessionMap(): Map<string, LocalRadarState> {
  if (!globalForRadar.__avatarRadarSessions) {
    globalForRadar.__avatarRadarSessions = new Map()
  }
  return globalForRadar.__avatarRadarSessions
}

function pruneSessions(map: Map<string, LocalRadarState>, nowMs: number): void {
  for (const [key, entry] of map.entries()) {
    if (nowMs - entry.lastAccessedAt > SANDBOX_TTL_MS) {
      map.delete(key)
    }
  }
  while (map.size > MAX_SANDBOX_SESSIONS) {
    const oldest = map.keys().next().value
    if (!oldest) break
    map.delete(oldest)
  }
}

function createFreshLocalState(nowMs = Date.now()): LocalRadarState {
  const seed = createSeedDataset(new Date(nowMs))
  return {
    devices: new Map(seed.devices.map((d) => [d.id, d])),
    observations: seed.observations,
    lastAccessedAt: nowMs,
  }
}

function getLocalState(sessionKey: string): LocalRadarState {
  const nowMs = Date.now()
  const map = getSessionMap()
  pruneSessions(map, nowMs)
  const existing = map.get(sessionKey)
  if (existing) {
    // Refresh LRU order
    map.delete(sessionKey)
    existing.lastAccessedAt = nowMs
    map.set(sessionKey, existing)
    return existing
  }
  const fresh = createFreshLocalState(nowMs)
  map.set(sessionKey, fresh)
  return fresh
}

function resetLocalState(sessionKey: string): LocalRadarState {
  const nowMs = Date.now()
  const map = getSessionMap()
  const fresh = createFreshLocalState(nowMs)
  map.delete(sessionKey)
  map.set(sessionKey, fresh)
  return fresh
}

async function tryGoDaemon(path: string, init?: RequestInit): Promise<Response | null> {
  const baseUrl = validateRadarDaemonUrl(process.env.RADAR_API_URL)
  if (!baseUrl) return null
  const apiToken = process.env.RADAR_API_TOKEN?.trim()
  try {
    const res = await fetch(`${baseUrl}${path}`, {
      ...init,
      signal: AbortSignal.timeout(2500),
      headers: {
        Accept: 'application/json',
        ...(apiToken ? { Authorization: `Bearer ${apiToken}` } : {}),
        ...(init?.headers ?? {}),
      },
    })
    return res
  } catch {
    return null
  }
}

export async function GET(request: NextRequest) {
  const sessionKey = extractSandboxSessionKey(request)
  const reportFormat = request.nextUrl.searchParams.get('report')?.trim().toLowerCase()
  const anonymize = request.nextUrl.searchParams.get('anonymize') === 'true'

  if (reportFormat) {
    if (reportFormat !== 'json' && reportFormat !== 'csv' && reportFormat !== 'markdown') {
      return jsonNoStore(
        { error: 'Invalid report format. Expected json, csv, or markdown.' },
        400,
      )
    }

    if (anonymize) {
      const daemonOverview = await tryGoDaemon('/api/v1/overview')
      if (daemonOverview && daemonOverview.ok) {
        const overview = (await daemonOverview.json()) as RadarOverview
        const report = formatUsageReport(overview, reportFormat, { anonymize: true })
        return jsonNoStore({
          source: 'go-daemon',
          format: reportFormat,
          anonymized: true,
          body: report.body,
        })
      }
    } else {
      const daemonRes = await tryGoDaemon(`/api/v1/report?format=${encodeURIComponent(reportFormat)}`)
      if (daemonRes && daemonRes.ok) {
        const body = await daemonRes.text()
        return jsonNoStore({
          source: 'go-daemon',
          format: reportFormat,
          anonymized: false,
          body,
        })
      }
    }

    const state = getLocalState(sessionKey)
    const overview = buildRadarOverview(
      Array.from(state.devices.values()),
      state.observations,
      new Date(),
      'radar-go-mirror',
    )
    const report = formatUsageReport(overview, reportFormat, { anonymize })
    return jsonNoStore({
      source: 'local-mirror',
      format: reportFormat,
      anonymized: anonymize,
      body: report.body,
    })
  }

  const daemonRes = await tryGoDaemon('/api/v1/overview')
  if (daemonRes && daemonRes.ok) {
    const rawOverview = (await daemonRes.json()) as RadarOverview
    const overview = anonymize ? anonymizeRadarOverview(rawOverview) : rawOverview
    return jsonNoStore({ source: 'go-daemon', anonymized: anonymize, overview })
  }

  const state = getLocalState(sessionKey)
  const rawOverview = buildRadarOverview(
    Array.from(state.devices.values()),
    state.observations,
    new Date(),
    'radar-go-mirror',
  )
  const overview = anonymize ? anonymizeRadarOverview(rawOverview) : rawOverview
  return jsonNoStore({ source: 'local-mirror', anonymized: anonymize, overview })
}

export async function POST(request: NextRequest) {
  const sessionKey = extractSandboxSessionKey(request)
  const rate = radarWriteRateLimiter.check(getRequestClientKey(request.headers))
  if (!rate.allowed) {
    return NextResponse.json(
      { error: 'Too many RADAR workbench mutations. Pause a moment before retrying.' },
      {
        status: 429,
        headers: {
          ...NO_STORE_HEADERS,
          'Retry-After': String(rate.retryAfterSeconds),
        },
      },
    )
  }

  let payload: Record<string, unknown>
  try {
    const parsed = await request.json()
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return jsonNoStore({ error: 'Invalid JSON request body.' }, 400)
    }
    payload = parsed as Record<string, unknown>
  } catch {
    return jsonNoStore({ error: 'Invalid JSON request body.' }, 400)
  }

  const action = typeof payload.action === 'string' ? payload.action.trim() : ''

  if (action === 'classify') {
    const domain = typeof payload.domain === 'string' ? payload.domain.trim() : ''
    if (!domain || domain.length > MAX_DOMAIN_LENGTH) {
      return jsonNoStore({ error: 'Domain must be between 1 and 253 characters.' }, 400)
    }

    const daemonRes = await tryGoDaemon('/api/v1/classify', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ domain }),
    })
    if (daemonRes && daemonRes.ok) {
      const result = await daemonRes.json()
      return jsonNoStore({ source: 'go-daemon', result })
    }

    return jsonNoStore({
      source: 'local-mirror',
      result: classifyDomain(domain),
    })
  }

  if (action === 'ingest') {
    const rawLog = typeof payload.rawLog === 'string' ? payload.rawLog : ''
    const router =
      typeof payload.router === 'string' && payload.router.trim()
        ? payload.router.trim().slice(0, MAX_LABEL_LENGTH)
        : 'rb5009-workshop'

    if (!rawLog.trim()) {
      return jsonNoStore({ error: 'Log input cannot be empty.' }, 400)
    }
    if (rawLog.split(/\r?\n/).length > MAX_INGEST_LINES) {
      return jsonNoStore(
        { error: `Maximum ${MAX_INGEST_LINES} lines per ingest batch.` },
        400,
      )
    }

    const daemonRes = await tryGoDaemon('/api/v1/ingest', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ router, rawLog }),
    })
    if (daemonRes) {
      const data = await daemonRes.json()
      if (!daemonRes.ok) {
        return jsonNoStore(
          { error: data.error || 'Failed to ingest MikroTik log lines.' },
          daemonRes.status,
        )
      }
      return jsonNoStore({ source: 'go-daemon', ...data })
    }

    const batch = parseMikrotikLines(rawLog, router, new Date())
    if (batch.devices.length === 0 && batch.observations.length === 0) {
      return jsonNoStore(
        {
          error:
            'No valid MikroTik DNS, DHCP, firewall, or CSV lines found. Load a scenario preset to inspect syntax.',
        },
        400,
      )
    }

    const state = getLocalState(sessionKey)
    let newDevices = 0

    for (const dev of batch.devices) {
      const existing = state.devices.get(dev.id)
      if (!existing) {
        state.devices.set(dev.id, dev)
        newDevices++
      } else {
        state.devices.set(dev.id, {
          ...existing,
          mac: dev.mac || existing.mac,
          hostname: dev.hostname || existing.hostname,
          lastSeen: dev.lastSeen,
        })
      }
    }

    for (const obs of batch.observations) {
      let dev = state.devices.get(obs.deviceId)
      if (!dev) {
        dev = {
          id: obs.deviceId,
          ip: obs.sourceIp,
          mac: 'OBSERVED-L3',
          hostname: obs.sourceIp,
          label: `Host ${obs.sourceIp}`,
          owner: 'Unassigned',
          group: 'LAN',
          interface: 'bridge-local',
          rxBytes: 0,
          txBytes: 0,
          queryCount: 0,
          topCategory: obs.category,
          lastSeen: obs.timestamp,
          routerSource: obs.router,
        }
        state.devices.set(dev.id, dev)
        newDevices++
      }
      state.observations.unshift({ ...obs, deviceLabel: dev.label })
    }

    if (state.observations.length > MAX_STORED_OBSERVATIONS) {
      state.observations = state.observations.slice(0, MAX_STORED_OBSERVATIONS)
    }

    const overview = buildRadarOverview(
      Array.from(state.devices.values()),
      state.observations,
      new Date(),
      'radar-go-mirror',
    )

    return jsonNoStore({
      source: 'local-mirror',
      result: {
        parsedCount: batch.observations.length + batch.devices.length,
        skippedCount: batch.skipped,
        newDevices,
        observations: batch.observations,
        warnings: batch.warnings,
      },
      overview,
    })
  }

  if (action === 'map-device') {
    const deviceId = typeof payload.deviceId === 'string' ? payload.deviceId.trim() : ''
    const label = typeof payload.label === 'string' ? payload.label.trim() : ''
    const owner = typeof payload.owner === 'string' ? payload.owner.trim() : ''
    const group = typeof payload.group === 'string' ? payload.group.trim() : ''

    if (!deviceId) {
      return jsonNoStore({ error: 'deviceId is required.' }, 400)
    }
    if (
      label.length > MAX_LABEL_LENGTH ||
      owner.length > MAX_LABEL_LENGTH ||
      group.length > MAX_LABEL_LENGTH
    ) {
      return jsonNoStore(
        { error: `Label, owner, and group must be ${MAX_LABEL_LENGTH} characters or fewer.` },
        400,
      )
    }
    if (!label && !owner && !group) {
      return jsonNoStore(
        { error: 'Provide at least a device label, owner, or group.' },
        400,
      )
    }

    const daemonRes = await tryGoDaemon('/api/v1/devices/map', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ deviceId, label, owner, group }),
    })
    if (daemonRes) {
      const data = await daemonRes.json()
      if (!daemonRes.ok) {
        return jsonNoStore(
          { error: data.error || 'Failed to update device mapping.' },
          daemonRes.status,
        )
      }
      return jsonNoStore({ source: 'go-daemon', ...data })
    }

    const state = getLocalState(sessionKey)
    const existing = state.devices.get(deviceId)
    if (!existing) {
      return jsonNoStore({ error: 'Device not found.' }, 404)
    }

    const updated: RadarDevice = {
      ...existing,
      label: label || existing.label,
      owner: owner || existing.owner,
      group: group || existing.group,
    }
    state.devices.set(deviceId, updated)
    state.observations = state.observations.map((obs) =>
      obs.deviceId === deviceId ? { ...obs, deviceLabel: updated.label } : obs,
    )

    const overview = buildRadarOverview(
      Array.from(state.devices.values()),
      state.observations,
      new Date(),
      'radar-go-mirror',
    )
    return jsonNoStore({ source: 'local-mirror', device: updated, overview })
  }

  if (action === 'reset') {
    const state = resetLocalState(sessionKey)
    const overview = buildRadarOverview(
      Array.from(state.devices.values()),
      state.observations,
      new Date(),
      'radar-go-mirror',
    )
    return jsonNoStore({ source: 'local-mirror', overview })
  }

  if (action === 'router-test') {
    const profile = payload.profile
    if (!profile || typeof profile !== 'object' || Array.isArray(profile)) {
      return jsonNoStore({ error: 'profile is required.' }, 400)
    }
    const runtimePassword = typeof payload.runtimePassword === 'string' ? payload.runtimePassword : ''

    const daemonRes = await tryGoDaemon('/api/v1/routers/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ profile, runtimePassword }),
    })
    if (daemonRes) {
      const data = await daemonRes.json()
      if (!daemonRes.ok) {
        return jsonNoStore(
          { error: data.error || 'Router connectivity test failed.' },
          daemonRes.status,
        )
      }
      return jsonNoStore({ source: 'go-daemon', ...data })
    }

    return jsonNoStore(
      { error: 'Router test requires live RADAR_API_URL with authenticated daemon.' },
      503,
    )
  }

  if (action === 'radar-dashboard') {
    const daemonRes = await tryGoDaemon('/api/v1/overview')
    if (!daemonRes || !daemonRes.ok) {
      return jsonNoStore(
        { error: 'Live RADAR overview requires RADAR_API_URL with an authenticated daemon.' },
        503,
      )
    }
    const overview = (await daemonRes.json()) as RadarOverview
    const [sitesRes, sourcesRes] = await Promise.all([
      tryGoDaemon('/api/v1/sites'),
      tryGoDaemon('/api/v1/classification/sources'),
    ])
    const sites = sitesRes && sitesRes.ok ? (await sitesRes.json()) : { sites: [] }
    const sources = sourcesRes && sourcesRes.ok ? (await sourcesRes.json()) : { sources: [] }
    return jsonNoStore({ source: 'go-daemon', overview, ...sites, ...sources })
  }

  if (action === 'environment') {
    const daemonRes = await tryGoDaemon('/api/v1/environment')
    if (daemonRes && daemonRes.ok) {
      const data = await daemonRes.json()
      return jsonNoStore({ source: 'go-daemon', ...data })
    }

    return jsonNoStore(
      { error: 'Environment monitoring requires live RADAR_API_URL with authenticated daemon.' },
      503,
    )
  }

  if (action === 'routers-list') {
    const daemonRes = await tryGoDaemon('/api/v1/routers')
    if (daemonRes && daemonRes.ok) {
      const data = await daemonRes.json()
      return jsonNoStore({ source: 'go-daemon', ...data })
    }

    return jsonNoStore(
      { error: 'Router list requires live RADAR_API_URL with authenticated daemon.' },
      503,
    )
  }

  if (action === 'routers-create') {
    const name = typeof payload.name === 'string' ? payload.name.trim() : ''
    const host = typeof payload.host === 'string' ? payload.host.trim() : ''
    const protocol = typeof payload.protocol === 'string' ? payload.protocol.trim() : 'http'
    const port = typeof payload.port === 'number' ? payload.port : 80
    const username = typeof payload.username === 'string' ? payload.username.trim() : ''
    const pollIntervalSec = typeof payload.pollIntervalSec === 'number' ? payload.pollIntervalSec : 60
    const enabled = typeof payload.enabled === 'boolean' ? payload.enabled : true
    const passwordEnvVar = typeof payload.passwordEnvVar === 'string' ? payload.passwordEnvVar.trim() : 'RADAR_MIKROTIK_PASSWORD'

    if (!name || !host) {
      return jsonNoStore({ error: 'name and host are required.' }, 400)
    }

    const daemonRes = await tryGoDaemon('/api/v1/routers', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name, host, protocol, port, username, pollIntervalSec, enabled, passwordEnvVar }),
    })
    if (daemonRes) {
      const data = await daemonRes.json()
      if (!daemonRes.ok) {
        return jsonNoStore(
          { error: data.error || 'Failed to create router profile.' },
          daemonRes.status,
        )
      }
      return jsonNoStore({ source: 'go-daemon', ...data })
    }

    return jsonNoStore(
      { error: 'Router create requires live RADAR_API_URL with authenticated daemon.' },
      503,
    )
  }

  if (action === 'routers-delete') {
    const routerId = typeof payload.routerId === 'string' ? payload.routerId.trim() : ''
    if (!routerId) {
      return jsonNoStore({ error: 'routerId is required.' }, 400)
    }

    const daemonRes = await tryGoDaemon(`/api/v1/routers?id=${encodeURIComponent(routerId)}`, {
      method: 'DELETE',
    })
    if (daemonRes) {
      const data = await daemonRes.json()
      if (!daemonRes.ok) {
        return jsonNoStore(
          { error: data.error || 'Failed to delete router profile.' },
          daemonRes.status,
        )
      }
      return jsonNoStore({ source: 'go-daemon', ...data })
    }

    return jsonNoStore(
      { error: 'Router delete requires live RADAR_API_URL with authenticated daemon.' },
      503,
    )
  }

  if (action === 'setup-status') {
    const daemonRes = await tryGoDaemon('/api/v1/setup/status')
    if (daemonRes && daemonRes.ok) {
      const data = await daemonRes.json()
      return jsonNoStore({ source: 'go-daemon', ...data })
    }

    return jsonNoStore(
      { error: 'Setup status requires live RADAR_API_URL with authenticated daemon.' },
      503,
    )
  }

  return jsonNoStore({ error: 'Unsupported action.' }, 400)
}
