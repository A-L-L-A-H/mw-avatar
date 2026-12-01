export interface RateLimitResult {
  allowed: boolean
  remaining: number
  retryAfterSeconds: number
}

interface Bucket {
  timestamps: number[]
}

export class SlidingWindowRateLimiter {
  private buckets = new Map<string, Bucket>()

  constructor(
    private readonly maxRequests: number,
    private readonly windowMs: number,
  ) {}

  check(key: string, nowMs = Date.now()): RateLimitResult {
    const cutoff = nowMs - this.windowMs
    const bucket = this.buckets.get(key) ?? { timestamps: [] }
    bucket.timestamps = bucket.timestamps.filter((ts) => ts > cutoff)

    if (bucket.timestamps.length >= this.maxRequests) {
      const oldest = bucket.timestamps[0] ?? nowMs
      const retryAfterSeconds = Math.max(1, Math.ceil((oldest + this.windowMs - nowMs) / 1000))
      this.buckets.set(key, bucket)
      return { allowed: false, remaining: 0, retryAfterSeconds }
    }

    bucket.timestamps.push(nowMs)
    this.buckets.set(key, bucket)
    if (this.buckets.size > 2000) {
      this.prune(cutoff)
    }
    return {
      allowed: true,
      remaining: Math.max(0, this.maxRequests - bucket.timestamps.length),
      retryAfterSeconds: 0,
    }
  }

  private prune(cutoff: number) {
    for (const [key, bucket] of this.buckets.entries()) {
      const active = bucket.timestamps.filter((ts) => ts > cutoff)
      if (active.length === 0) {
        this.buckets.delete(key)
      } else {
        bucket.timestamps = active
      }
    }
  }
}

export const inquiryIntakeRateLimiter = new SlidingWindowRateLimiter(6, 10 * 60 * 1000)
export const radarWriteRateLimiter = new SlidingWindowRateLimiter(30, 60 * 1000)
export const eispWriteRateLimiter = new SlidingWindowRateLimiter(45, 60 * 1000)

export function getRequestClientKey(headers: Pick<Headers, 'get'>): string {
  const forwarded = headers.get('x-forwarded-for')?.split(',')[0]?.trim()
  const realIp = headers.get('x-real-ip')?.trim()
  return forwarded || realIp || 'local-workshop'
}
