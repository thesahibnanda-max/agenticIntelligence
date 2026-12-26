const minute = 60_000
const hour = 60 * minute
const day = 24 * hour

export const ranges = {
  '1h': { name: 'Last hour', ms: hour },
  '6h': { name: 'Last 6 hours', ms: 6 * hour },
  '24h': { name: 'Last 24 hours', ms: day },
  '7d': { name: 'Last 7 days', ms: 7 * day },
  '30d': { name: 'Last 30 days', ms: 30 * day },
  all: { name: 'Everything', ms: 0 },
} as const

export type RangeName = keyof typeof ranges

export function isRangeName(value: string | null): value is RangeName {
  return value !== null && value in ranges
}

const steps = [minute, 2 * minute, 5 * minute, 10 * minute, 15 * minute, 30 * minute, hour, 2 * hour, 3 * hour, 6 * hour, 12 * hour, day, 2 * day, 7 * day, 14 * day, 30 * day, 90 * day, 365 * day]
const maxBuckets = 60

export interface Range {
  from: string
  to: string
  buckets: number
  bucketMs: number
  spanMs: number
}

export function splitRange(fromMs: number, toMs: number, offsetMinutes = new Date(toMs).getTimezoneOffset()): Range {
  const span = Math.max(toMs - fromMs, minute)
  const bucketMs = steps.find((step) => span / step <= maxBuckets) ?? Math.ceil(span / maxBuckets)
  const shift = offsetMinutes * minute
  const start = Math.floor((fromMs - shift) / bucketMs) * bucketMs + shift
  const end = Math.ceil((toMs - shift) / bucketMs) * bucketMs + shift
  const buckets = Math.max(1, Math.round((end - start) / bucketMs))
  return { from: new Date(start).toISOString(), to: new Date(start + buckets * bucketMs).toISOString(), buckets, bucketMs, spanMs: buckets * bucketMs }
}

export function rangeOf(name: RangeName, now: number, firstAt?: string): Range {
  const from = name === 'all' ? (firstAt ? Date.parse(firstAt) : now - ranges['30d'].ms) : now - ranges[name].ms
  return splitRange(Math.min(from, now - minute), now + 1)
}
