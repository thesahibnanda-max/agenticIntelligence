import { useCallback, useEffect, useMemo, useState, useContext } from 'react'
import { useSearchParams } from 'react-router'
import { RefreshContext, useAsk } from '../api/hooks'
import type { CallFilter } from '../api/types'
import { isRangeName, rangeOf, splitRange, type RangeName } from '../lib/range'

const textFields = ['project_id', 'agent', 'session_id', 'tool', 'target', 'type', 'model', 'effort', 'result', 'search'] as const
const numberFields = ['min_time_ms', 'max_time_ms', 'min_usefulness', 'max_usefulness'] as const

export type FilterField = (typeof textFields)[number] | (typeof numberFields)[number]
export const overviewFields = ['project_id', 'agent', 'session_id', 'model', 'effort', 'from', 'to'] as const

export function pickFilter(filter: CallFilter): CallFilter {
  return Object.fromEntries(overviewFields.map((field) => [field, filter[field]]).filter(([, value]) => value !== undefined))
}

export type FilterChange = Partial<Record<FilterField | 'range' | 'from' | 'to', string | number | undefined>>

export function readFilter(params: URLSearchParams): CallFilter {
  const filter: Record<string, string | number> = {}
  for (const field of textFields) {
    const value = params.get(field)
    if (value) filter[field] = value
  }
  for (const field of numberFields) {
    const value = params.get(field)
    if (value && Number.isInteger(Number(value)) && Number(value) >= 0) filter[field] = Number(value)
  }
  return filter
}

export function changeParams(params: URLSearchParams, change: FilterChange): URLSearchParams {
  const next = new URLSearchParams(params)
  for (const [field, value] of Object.entries(change)) {
    if (value === undefined || value === '') next.delete(field)
    else next.set(field, String(value))
  }
  if (change.range !== undefined) {
    next.delete('from')
    next.delete('to')
  }
  return next
}

function useNow() {
  const refreshMs = useContext(RefreshContext)
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const timer = setInterval(() => {
      if (!document.hidden) setNow(Date.now())
    }, refreshMs)
    return () => clearInterval(timer)
  }, [refreshMs])
  return now
}

export function useFilters() {
  const [params, setParams] = useSearchParams()
  const now = useNow()
  const isEverything = params.get('range') === 'all' && !params.get('from')
  const first = useAsk('search_calls', { filter: {}, order: 'OLDEST', limit: 1 }, { isEnabled: isEverything, isLive: false })
  const firstAt = first.data?.calls[0]?.started_at
  const from = params.get('from')
  const to = params.get('to')
  const chosen = params.get('range')
  const rangeName: RangeName | 'custom' = from && to && Date.parse(from) < Date.parse(to) ? 'custom' : isRangeName(chosen) ? chosen : '7d'

  const range = rangeName === 'custom' && from && to ? splitRange(Date.parse(from), Date.parse(to)) : rangeOf(rangeName === 'custom' ? '7d' : rangeName, now, firstAt)
  const text = params.toString()
  const filter = useMemo<CallFilter>(() => ({ ...readFilter(new URLSearchParams(text)), from: range.from, to: range.to }), [text, range.from, range.to])
  const change = useCallback((next: FilterChange) => setParams((current) => changeParams(current, next), { replace: true }), [setParams])
  const shared = useMemo(() => {
    const kept = new URLSearchParams()
    const all = new URLSearchParams(text)
    for (const field of ['range', 'from', 'to', ...textFields, ...numberFields]) {
      const value = all.get(field)
      if (value) kept.set(field, value)
    }
    return kept
  }, [text])
  const clear = useCallback(() => setParams({}, { replace: true }), [setParams])
  const linkTo = useCallback((path: string, next: FilterChange = {}) => {
    const search = changeParams(shared, next).toString()
    return search ? `${path}?${search}` : path
  }, [shared])
  return { filter, range, rangeName, change, clear, linkTo }
}
