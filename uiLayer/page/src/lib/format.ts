const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 })
const whole = new Intl.NumberFormat('en', { maximumFractionDigits: 0 })

export function formatCount(value: number): string {
  return Math.abs(value) < 10000 ? whole.format(value) : compact.format(value)
}

export function formatShare(share: number, digits = 1): string {
  if (!Number.isFinite(share)) return '–'
  const percent = share * 100
  if (percent > 0 && percent < 0.1) return '<0.1%'
  return `${Number.isInteger(percent) ? percent : percent.toFixed(digits)}%`
}

export function formatMs(ms: number | null | undefined): string {
  if (ms === null || ms === undefined) return '–'
  if (ms < 1000) return `${Math.round(ms)} ms`
  if (ms < 10_000) return `${(ms / 1000).toFixed(1)} s`
  if (ms < 60_000) return `${Math.round(ms / 1000)} s`
  const minutes = Math.floor(ms / 60_000)
  if (minutes < 60) {
    const seconds = Math.round((ms % 60_000) / 1000)
    return seconds > 0 && seconds < 60 && minutes < 10 ? `${minutes} min ${seconds} s` : `${minutes} min`
  }
  const hours = Math.floor(minutes / 60)
  if (hours < 48) return minutes % 60 > 0 ? `${hours} h ${minutes % 60} min` : `${hours} h`
  return `${Math.floor(hours / 24)} d ${hours % 24} h`
}

export function formatBytes(bytes: number): string {
  if (bytes < 1000) return `${bytes} B`
  if (bytes < 1_000_000) return `${(bytes / 1000).toFixed(0)} KB`
  if (bytes < 1_000_000_000) return `${(bytes / 1_000_000).toFixed(1)} MB`
  return `${(bytes / 1_000_000_000).toFixed(2)} GB`
}

export function formatAgo(timestamp: string, now = Date.now()): string {
  const seconds = Math.max(0, Math.round((now - Date.parse(timestamp)) / 1000))
  if (seconds < 5) return 'just now'
  if (seconds < 60) return `${seconds} seconds ago`
  if (seconds < 3600) return `${Math.floor(seconds / 60)} min ago`
  if (seconds < 86_400) return `${Math.floor(seconds / 3600)} h ago`
  return `${Math.floor(seconds / 86_400)} d ago`
}

const time = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
const shortTime = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit' })
const day = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short' })

export function formatTime(timestamp: string): string {
  return time.format(new Date(timestamp))
}

export function formatWhen(timestamp: string, now = new Date()): string {
  const date = new Date(timestamp)
  const daysAgo = Math.round((new Date(now).setHours(0, 0, 0, 0) - new Date(date).setHours(0, 0, 0, 0)) / 86_400_000)
  return `${daysAgo === 0 ? 'Today' : daysAgo === 1 ? 'Yesterday' : day.format(date)}, ${shortTime.format(date)}`
}

export function count(value: number, one: string, many = `${one}s`): string {
  return `${formatCount(value)} ${value === 1 ? one : many}`
}

export function formatDayTime(timestamp: string): string {
  const date = new Date(timestamp)
  return `${day.format(date)}, ${shortTime.format(date)}`
}

export function formatAxisTime(timestamp: string, spanMs: number): string {
  const date = new Date(timestamp)
  return spanMs <= 36 * 3_600_000 ? shortTime.format(date) : day.format(date)
}

export function isAxisLabelShown(startsAt: string[], index: number, spanMs: number): boolean {
  if (spanMs <= 36 * 3_600_000) return true
  const [current, previous] = [startsAt[index], startsAt[index - 1]]
  return current !== undefined && previous !== undefined && new Date(current).toDateString() !== new Date(previous).toDateString()
}

export function changeOf(current: number, previous: number): number | null {
  return previous > 0 ? (current - previous) / previous : null
}
