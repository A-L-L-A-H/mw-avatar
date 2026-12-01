import { validateRadarDaemonUrl } from './workshop-utils'

export interface EispDaemonEnv {
  apiUrl?: string
  apiToken?: string
}

export interface ForwardedDaemonPayload {
  status: number
  body: Record<string, unknown>
}

export async function tryEispGoDaemon(
  path: string,
  init?: RequestInit,
  env?: EispDaemonEnv,
): Promise<Response | null> {
  const rawUrl = env?.apiUrl !== undefined ? env.apiUrl : process.env.EISP_API_URL
  const baseUrl = validateRadarDaemonUrl(rawUrl)
  if (!baseUrl) return null

  const rawToken = env?.apiToken !== undefined ? env.apiToken : process.env.EISP_API_TOKEN
  const token = (rawToken || '').trim()

  try {
    return await fetch(`${baseUrl}${path}`, {
      ...init,
      signal: AbortSignal.timeout(2500),
      headers: {
        Accept: 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(init?.headers ?? {}),
      },
    })
  } catch {
    return null
  }
}

export async function forwardEispDaemonJson(
  daemonRes: Response,
  fallbackError: string,
): Promise<ForwardedDaemonPayload> {
  const data = (await daemonRes.json().catch(() => null)) as Record<string, unknown> | null
  if (!daemonRes.ok) {
    const errMsg =
      typeof data?.error === 'string' && data.error.trim() ? data.error : fallbackError
    const code = typeof data?.code === 'string' && data.code.trim() ? data.code : undefined
    return {
      status: daemonRes.status,
      body: code ? { error: errMsg, code } : { error: errMsg },
    }
  }
  return {
    status: 200,
    body: { source: 'go-daemon', ...(data ?? {}) },
  }
}

export async function proxyEispDaemonAction(
  path: string,
  body: Record<string, unknown>,
  fallbackError: string,
  env?: EispDaemonEnv,
): Promise<ForwardedDaemonPayload | null> {
  const daemonRes = await tryEispGoDaemon(
    path,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    },
    env,
  )
  if (!daemonRes) return null
  return forwardEispDaemonJson(daemonRes, fallbackError)
}
