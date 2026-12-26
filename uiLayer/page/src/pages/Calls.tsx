import { keepPreviousData, useInfiniteQuery } from '@tanstack/react-query'
import { useWindowVirtualizer } from '@tanstack/react-virtual'
import { useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react'
import { ask } from '../api/client'
import { RefreshContext, useAsk } from '../api/hooks'
import type { Call, CallOrder } from '../api/types'
import { CallDetails, CallRow } from '../components/calls'
import { FilterBar } from '../components/FilterBar'
import { PageTitle } from '../components/Shell'
import { Choice, Loading, Notice, Problem, Section, useLastError } from '../components/ui'
import { count, formatCount } from '../lib/format'
import { EmptyPage } from '../state/emptyPage'
import { useFilters } from '../state/filters'

const pageSize = 100
const rowHeight = 76
const orders = [
  ['NEWEST', 'Newest first'],
  ['OLDEST', 'Oldest first'],
  ['SLOWEST', 'Slowest first'],
] as const

function CallList({ order, chosen, onChoose }: { order: CallOrder; chosen: Call | undefined; onChoose: (call: Call) => void }) {
  const { filter } = useFilters()
  const refreshMs = useContext(RefreshContext)
  const [isAtTop, setIsAtTop] = useState(true)
  const [offsetTop, setOffsetTop] = useState(0)
  const list = useRef<HTMLDivElement>(null)
  const calls = useInfiniteQuery({
    queryKey: ['search_calls', filter, order],
    queryFn: ({ pageParam, signal }) => ask('search_calls', { filter, order, offset: pageParam, limit: pageSize }, signal),
    initialPageParam: 0,
    getNextPageParam: (last, all) => (last.calls.length === pageSize ? all.length * pageSize : undefined),
    placeholderData: keepPreviousData,
    refetchInterval: isAtTop ? refreshMs : false,
  })
  const error = useLastError(calls)
  const rows = useMemo(() => [...new Map((calls.data?.pages.flatMap((page) => page.calls) ?? []).map((call) => [call.event_id, call])).values()], [calls.data])
  useEffect(() => {
    const measure = () => setOffsetTop((list.current?.getBoundingClientRect().top ?? 0) + window.scrollY)
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(document.body)
    const scrolled = () => setIsAtTop(window.scrollY < 300)
    window.addEventListener('scroll', scrolled, { passive: true })
    return () => {
      observer.disconnect()
      window.removeEventListener('scroll', scrolled)
    }
  }, [])
  const virtual = useWindowVirtualizer({ count: rows.length, estimateSize: () => rowHeight, overscan: 10, scrollMargin: offsetTop })
  const items = virtual.getVirtualItems()
  const last = items.at(-1)?.index ?? 0
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = calls
  useEffect(() => {
    if (last >= rows.length - 30 && hasNextPage && !isFetchingNextPage) void fetchNextPage()
  }, [last, rows.length, hasNextPage, isFetchingNextPage, fetchNextPage])
  return (
    <div ref={list} data-testid="calls">
      {error ? (
        <div className="px-5 sm:px-6">
          <Problem error={error} />
        </div>
      ) : calls.data === undefined ? (
        <Loading className="m-6 h-96" />
      ) : rows.length === 0 ? (
        <div className="px-5 sm:px-6">
          <EmptyPage />
          <Notice title="No call matches">Choose a longer time or clear a filter.</Notice>
        </div>
      ) : (
        <div className="relative" style={{ height: virtual.getTotalSize() }}>
          {items.map((item) => {
            const call = rows[item.index]
            return (
              call && (
                <div key={call.event_id} className="absolute inset-x-0 top-0 border-b" style={{ height: rowHeight, transform: `translateY(${item.start - offsetTop}px)` }}>
                  <CallRow call={call} isChosen={call.event_id === chosen?.event_id} onChoose={onChoose} hasDay />
                </div>
              )
            )
          })}
        </div>
      )}
      {isFetchingNextPage && <Loading className="m-4 h-12" />}
    </div>
  )
}

export function Calls() {
  const { filter } = useFilters()
  const [order, setOrder] = useState<CallOrder>('NEWEST')
  const [chosen, setChosen] = useState<Call>()
  const close = useCallback(() => setChosen(undefined), [])
  const numbers = useAsk('summary', { filter }).data?.current.numbers
  return (
    <>
      <PageTitle title="All calls">Every time your AI agent used a tool: read a file, ran a command or searched for something.</PageTitle>
      <FilterBar />
      <Section title={numbers ? count(numbers.calls, 'call') : 'Calls'} description={numbers && numbers.calls > 0 ? (numbers.failed_calls === 0 ? 'None of them failed.' : `${formatCount(numbers.failed_calls)} of them failed.`) : undefined} actions={<Choice label="Order" value={order} options={orders} onChange={setOrder} />} isFlush>
        <CallList order={order} chosen={chosen} onChoose={setChosen} />
      </Section>
      {chosen && <CallDetails call={chosen} onClose={close} />}
    </>
  )
}
