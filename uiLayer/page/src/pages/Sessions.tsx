import { keepPreviousData, useInfiniteQuery } from '@tanstack/react-query'
import { useContext, useState } from 'react'
import { ask } from '../api/client'
import { RefreshContext } from '../api/hooks'
import type { SessionOrder } from '../api/types'
import { FilterBar } from '../components/FilterBar'
import { SessionItem } from '../components/sessions'
import { PageTitle } from '../components/Shell'
import { Choice, Loaded, Notice, Section } from '../components/ui'
import { count } from '../lib/format'
import { EmptyPage } from '../state/emptyPage'
import { useFilters } from '../state/filters'

const pageSize = 25
const orders = [
  ['NEWEST', 'Newest first'],
  ['MOST_FAILED', 'Most failures first'],
  ['LONGEST', 'Longest first'],
] as const

export function Sessions() {
  const { filter } = useFilters()
  const refreshMs = useContext(RefreshContext)
  const [order, setOrder] = useState<SessionOrder>('NEWEST')
  const sessions = useInfiniteQuery({
    queryKey: ['search_sessions', filter, order, 'pages'],
    queryFn: ({ pageParam, signal }) => ask('search_sessions', { filter, order, offset: pageParam, limit: pageSize }, signal),
    initialPageParam: 0,
    getNextPageParam: (last, all) => (last.sessions.length === pageSize ? all.length * pageSize : undefined),
    placeholderData: keepPreviousData,
    refetchInterval: refreshMs,
  })
  const total = sessions.data?.pages[0]?.total
  return (
    <>
      <PageTitle title="Sessions">A session is one conversation with your AI agent. It's named after the first thing the agent tried to do.</PageTitle>
      <FilterBar />
      <Section title={total === undefined ? 'Sessions' : count(total, 'session')} actions={<Choice label="Order" value={order} options={orders} onChange={setOrder} />} isFlush>
        <Loaded from={sessions} className="m-6 h-96">
          {({ pages }) => {
            const found = [...new Map(pages.flatMap((page) => page.sessions).map((session) => [session.session_id, session])).values()]
            return found.length === 0 ? (
              <div className="px-5 sm:px-6">
                <EmptyPage />
                <Notice title="No session matches">Choose a longer time or clear a filter.</Notice>
              </div>
            ) : (
              <ul className="divide-y">
                {found.map((session) => (
                  <SessionItem key={session.session_id} session={session} />
                ))}
              </ul>
            )
          }}
        </Loaded>
        {sessions.hasNextPage && (
          <div className="border-t p-5">
            <button type="button" className="button w-full" disabled={sessions.isFetchingNextPage} onClick={() => void sessions.fetchNextPage()}>
              Show more sessions
            </button>
          </div>
        )}
      </Section>
    </>
  )
}
