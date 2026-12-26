import { useInfiniteQuery } from '@tanstack/react-query'
import { ArrowLeft, ChevronDown, ChevronRight } from 'lucide-react'
import { useCallback, useContext, useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router'
import { ask } from '../api/client'
import { RefreshContext, useAsk } from '../api/hooks'
import type { Call } from '../api/types'
import { CallDetails, CallRow } from '../components/calls'
import { ProblemGroupItem } from '../components/problems'
import { PageTitle } from '../components/Shell'
import { Choice, Loaded, Notice, Section } from '../components/ui'
import { count, formatMs, formatTime, formatWhen } from '../lib/format'
import { groupProblems } from '../lib/problems'
import { agentName } from '../lib/agents'
import { modelName } from '../lib/names'
import { useFilters } from '../state/filters'

const pageSize = 100
const maxPages = 20
const views = [
  ['all', 'All steps'],
  ['failed', 'Only failures'],
] as const

interface TaskSteps {
  id: string
  isHelper: boolean
  calls: Call[]
}

function groupByTask(calls: Call[]): TaskSteps[] {
  const tasks = new Map<string, TaskSteps>()
  for (const call of calls) {
    const id = `${call.turn_id ?? ''}/${call.agent_id ?? ''}`
    const task = tasks.get(id) ?? { id, isHelper: Boolean(call.agent_id), calls: [] }
    task.calls.push(call)
    tasks.set(id, task)
  }
  return [...tasks.values()]
}

export function SessionPage() {
  const { sessionId = '' } = useParams()
  const { linkTo } = useFilters()
  const refreshMs = useContext(RefreshContext)
  const [view, setView] = useState<'all' | 'failed'>('all')
  const [chosen, setChosen] = useState<Call>()
  const close = useCallback(() => setChosen(undefined), [])
  const session = useAsk('search_sessions', { filter: { session_id: sessionId }, limit: 1 })
  const findings = useAsk('search_findings', { filter: { session_id: sessionId }, limit: 100 })
  const filter = useMemo(() => ({ session_id: sessionId, result: view === 'failed' ? ('FAILED' as const) : undefined }), [sessionId, view])
  const calls = useInfiniteQuery({
    queryKey: ['search_calls', filter, 'OLDEST'],
    queryFn: ({ pageParam, signal }) => ask('search_calls', { filter, order: 'OLDEST', offset: pageParam, limit: pageSize }, signal),
    initialPageParam: 0,
    getNextPageParam: (last, all) => (last.calls.length === pageSize ? all.length * pageSize : undefined),
    refetchInterval: refreshMs,
  })
  const { data, hasNextPage, isFetchingNextPage, fetchNextPage } = calls
  const canLoadMore = hasNextPage && (data?.pages.length ?? 0) < maxPages
  useEffect(() => {
    if (canLoadMore && !isFetchingNextPage) void fetchNextPage()
  }, [canLoadMore, isFetchingNextPage, fetchNextPage])
  const [opened, setOpened] = useState<ReadonlySet<string>>(new Set())
  const toggle = (id: string) => setOpened((current) => new Set(current.has(id) ? [...current].filter((other) => other !== id) : [...current, id]))
  const found = session.data?.sessions[0]
  return (
    <>
      <Link to={linkTo('/sessions')} className="link mb-4 inline-flex min-h-10 items-center gap-2">
        <ArrowLeft size={19} aria-hidden />
        All sessions
      </Link>
      <Loaded from={session} className="h-32">
        {() =>
          found ? (
            <PageTitle isName={false} title={found.goal || 'Session without a goal'}>
              {found.agents.map(agentName).join(' and ')} worked with {found.models.map(modelName).join(' and ') || 'an unknown model'} on {found.projects.map(({ name }) => name || 'an unknown project').join(' and ')}, {formatWhen(found.started_at)}. It took {count(found.numbers.calls, 'step')} in {count(found.tasks, 'task')} over {formatMs(Date.parse(found.ended_at) - Date.parse(found.started_at))}.{' '}
              {found.numbers.failed_calls === 0 ? 'Nothing failed.' : `${count(found.numbers.failed_calls, 'step')} failed.`}
            </PageTitle>
          ) : (
            <PageTitle isName={false} title="This session isn't here">It may still be running. Its steps appear when your agent finishes a task.</PageTitle>
          )
        }
      </Loaded>
      <div className="grid gap-5">
        {findings.data && findings.data.findings.length > 0 && (
          <Section title="Problems in this session" isFlush>
            <ul className="divide-y">
              {groupProblems(findings.data.findings).map((group) => (
                <ProblemGroupItem key={group.key} group={group} hasLinks={false} />
              ))}
            </ul>
          </Section>
        )}
        <Section title="Step by step" description="Open a task to see its steps. Click a step for the details." actions={<Choice label="Steps to show" value={view} options={views} onChange={setView} />} isFlush>
          <Loaded from={calls} className="m-6 h-96">
            {({ pages }) => {
              const tasks = groupByTask([...new Map(pages.flatMap((page) => page.calls).map((call) => [call.event_id, call])).values()])
              if (tasks.length === 0) {
                return (
                  <div className="px-5 sm:px-6">
                    <Notice title={view === 'failed' ? 'Nothing failed in this session' : 'No steps yet'} />
                  </div>
                )
              }
              return tasks.map((task, index) => {
                const failures = task.calls.filter((call) => call.is_successful === false).length
                const isOpen = view === 'failed' || tasks.length === 1 || opened.has(task.id)
                return (
                  <section key={task.id} className="border-b last:border-0">
                    <h3>
                      <button type="button" aria-expanded={isOpen} onClick={() => toggle(task.id)} className="flex w-full items-center gap-3 px-5 py-4 text-left hover:bg-raised sm:px-6">
                        {isOpen ? <ChevronDown size={20} aria-hidden className="shrink-0 text-faint" /> : <ChevronRight size={20} aria-hidden className="shrink-0 text-faint" />}
                        <span className="min-w-0 flex-1">
                          <span className="block break-words">
                            {task.isHelper ? 'Helper agent' : view === 'failed' ? 'Task' : `Task ${index + 1}`}: {task.calls.find((call) => call.goal)?.goal ?? 'no goal written down'}
                          </span>
                          <span className="block font-normal text-faint">
                            Started {formatTime(task.calls[0]?.started_at ?? '')}, {count(task.calls.length, 'step')}
                          </span>
                        </span>
                        {view === 'all' && <span className={`shrink-0 font-normal ${failures > 0 ? 'text-bad' : 'text-good'}`}>{failures > 0 ? `${failures} failed` : 'none failed'}</span>}
                      </button>
                    </h3>
                    {isOpen && (<ol className="divide-y border-t bg-ground/40">
                      {task.calls.map((call) => (
                        <li key={call.event_id}>
                          <CallRow call={call} isChosen={call.event_id === chosen?.event_id} onChoose={setChosen} />
                        </li>
                      ))}
                    </ol>)}
                  </section>
                )
              })
            }}
          </Loaded>
          {hasNextPage && !canLoadMore && <p className="border-t px-6 py-4 text-faint">Only the first {pageSize * maxPages} steps are shown. Use All calls to find the others.</p>}
        </Section>
      </div>
      {chosen && <CallDetails call={chosen} onClose={close} />}
    </>
  )
}
