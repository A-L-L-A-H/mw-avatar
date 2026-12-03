import { validateRadarDaemonUrl } from './workshop-utils'

export interface CaloDaemonEnv {
  apiUrl?: string
  apiToken?: string
}

export interface ForwardedCaloPayload {
  status: number
  body: Record<string, unknown>
}

export function isCaloDaemonConfigured(env?: CaloDaemonEnv): boolean {
  const rawUrl = env?.apiUrl !== undefined ? env.apiUrl : process.env.CALO_API_URL
  return Boolean(validateRadarDaemonUrl(rawUrl))
}

export async function tryCaloGoDaemon(
  path: string,
  init?: RequestInit,
  env?: CaloDaemonEnv,
  timeoutMs = 2500,
): Promise<Response | null> {
  const rawUrl = env?.apiUrl !== undefined ? env.apiUrl : process.env.CALO_API_URL
  const baseUrl = validateRadarDaemonUrl(rawUrl)
  if (!baseUrl) return null

  const rawToken = env?.apiToken !== undefined ? env.apiToken : process.env.CALO_API_TOKEN
  const token = (rawToken || '').trim()

  const mergedHeaders = new Headers(init?.headers)
  if (!mergedHeaders.has('Accept')) {
    mergedHeaders.set('Accept', 'application/json')
  }
  if (token && !mergedHeaders.has('Authorization')) {
    mergedHeaders.set('Authorization', `Bearer ${token}`)
  }

  try {
    return await fetch(`${baseUrl}${path}`, {
      ...init,
      signal: AbortSignal.timeout(timeoutMs),
      headers: mergedHeaders,
    })
  } catch {
    return null
  }
}

export async function forwardCaloDaemonJson(
  daemonRes: Response,
  fallbackError: string,
): Promise<ForwardedCaloPayload> {
  const data = (await daemonRes.json().catch(() => null)) as Record<string, unknown> | null
  if (!daemonRes.ok) {
    const nestedErr =
      data?.error && typeof data.error === 'object'
        ? (data.error as Record<string, unknown>)
        : null
    const errMsg =
      (typeof nestedErr?.message === 'string' && nestedErr.message.trim()) ||
      (typeof data?.error === 'string' && data.error.trim()) ||
      fallbackError
    const code =
      (typeof nestedErr?.code === 'string' && nestedErr.code.trim()) ||
      (typeof data?.code === 'string' && data.code.trim()) ||
      undefined
    return {
      status: daemonRes.status,
      body: {
        error: errMsg,
        ...(code ? { code } : {}),
        ...(data?.quota ? { quota: data.quota } : {}),
      },
    }
  }
  return {
    status: daemonRes.status,
    body: { source: 'go-daemon', ...(data ?? {}) },
  }
}
