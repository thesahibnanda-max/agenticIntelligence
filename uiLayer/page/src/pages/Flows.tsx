import { ChevronRight } from 'lucide-react'
import { useSearchParams } from 'react-router'
import { useAsk } from '../api/hooks'
import type { Example, FlowResult } from '../api/types'
import { Examples } from '../components/examples'
import { FilterBar, Options, Picker } from '../components/FilterBar'
import { PageTitle } from '../components/Shell'
import { Loaded, Meter, Notice, Section } from '../components/ui'
import { count, formatShare } from '../lib/format'
import { readCallName, typeOf } from '../lib/names'
import { pickFilter, useFilters } from '../state/filters'

const filters = ['range', 'project_id', 'agent', 'session_id', 'model', 'effort'] as const
const otherCalls = 'other calls'
const endOfTask = 'end of task'
const maxTrail = 12

interface Next {
  name: string
  tasks: number
  examples: Example[]
}

function nextSteps({ nodes, links }: FlowResult, after: string | undefined): Next[] {
  const found = after === undefined ? nodes.filter(({ step }) => step === 0).map(({ name, tasks }) => ({ name, tasks, examples: [] })) : links.filter(({ step }) => step === 1).map(({ to, tasks, examples }) => ({ name: to, tasks, examples }))
  return found.toSorted((a, b) => Number(a.name === otherCalls) - Number(b.name === otherCalls) || b.tasks - a.tasks)
}

function plainName(name: string): string {
  return name === endOfTask ? 'The task ends' : name === otherCalls ? 'Something else' : readCallName(name)
}

function StartPicker({ after, onChoose }: { after: string | undefined; onChoose: (name: string | undefined) => void }) {
  const { filter } = useFilters()
  const tools = useAsk('tools', { filter: pickFilter(filter), by_target: true, without_duration: true })
  const calls = new Map<string, number>()
  for (const { tool, target, numbers } of tools.data?.tools ?? []) {
    const hasTarget = target && ['CLI_CALL', 'SUBAGENT_CALL', 'SKILL_CALL'].includes(typeOf(tool))
    const name = hasTarget ? `${tool} ${target}` : tool
    calls.set(name, (calls.get(name) ?? 0) + numbers.calls)
  }
  const options = [...calls].toSorted((a, b) => b[1] - a[1]).map(([name, calls]) => ({ key: name, name: readCallName(name), detail: count(calls, 'call'), isChosen: name === after, choose: () => onChoose(name) }))
  return (
    <Picker name="Look at another step">
      {(close) => <Options close={close} isLoading={tools.isPending} options={[{ key: 'start', name: 'The beginning of a task', isChosen: after === undefined, choose: () => onChoose(undefined) }, ...options]} />}
    </Picker>
  )
}

export function Flows() {
  const { filter } = useFilters()
  const [params, setParams] = useSearchParams()
  const trail = params.getAll('after').slice(-maxTrail)
  const after = trail.at(-1)
  const flow = useAsk('flow', { filter: pickFilter(filter), start_call: after, depth: 2 })
  const go = (next: string[]) =>
    setParams((current) => {
      const changed = new URLSearchParams(current)
      changed.delete('after')
      for (const name of next.slice(-maxTrail)) changed.append('after', name)
      return changed
    })
  return (
    <>
      <PageTitle title="Flows">See what your agent usually does next. Click a step to follow it further.</PageTitle>
      <FilterBar only={filters} />
      <Section
        title={after === undefined ? 'How tasks begin' : `What comes after “${plainName(after)}”`}
        description={after === undefined ? 'The first thing your agent does in a task.' : 'Looks at the first time it happens in a task. The same step several times in a row counts once.'}
        actions={<StartPicker after={after} onChoose={(name) => go(name === undefined ? [] : [name])} />}
        isFlush
      >
        {trail.length > 0 && (
          <nav aria-label="Steps so far" className="border-b px-5 py-3 sm:px-6">
            <ol className="flex flex-wrap items-center gap-x-1.5 gap-y-1">
              {['', ...trail].map((name, index) => (
                <li key={index} className="flex items-center gap-1.5">
                  {index > 0 && <ChevronRight size={17} aria-hidden className="text-faint" />}
                  {index === trail.length ? (
                    <span className="font-semibold">{plainName(name)}</span>
                  ) : (
                    <button type="button" className="link min-h-9" onClick={() => go(trail.slice(0, index))}>
                      {index === 0 ? 'Beginning' : plainName(name)}
                    </button>
                  )}
                </li>
              ))}
            </ol>
          </nav>
        )}
        <Loaded from={flow} className="m-6 h-96">
          {(data) => {
            const next = nextSteps(data, after)
            const best = next.find(({ name }) => name !== otherCalls)
            if (data.tasks === 0 || !best) {
              return (
                <div className="px-5 sm:px-6">
                  <Notice title={after === undefined ? 'No tasks in this time' : 'Your agent never did this in this time'}>Choose a longer time or clear a filter.</Notice>
                </div>
              )
            }
            return (
              <>
                <p className="border-b px-5 py-5 text-xl sm:px-6">
                  {after === undefined ? 'Most often, a task begins with ' : 'Most often: '}
                  <b>“{plainName(best.name)}”</b>, in {formatShare(best.tasks / data.tasks, 0)} of {count(data.tasks, 'task')}.
                </p>
                <ul className="divide-y">
                  {next.map(({ name, tasks, examples }) => {
                    const share = tasks / data.tasks
                    const content = (
                      <>
                        <span className="mb-1.5 flex items-center justify-between gap-4">
                          <span className="flex min-w-0 items-center gap-1 group-hover:underline">
                            <span className="truncate">{plainName(name)}</span>
                            {name !== otherCalls && name !== endOfTask && <ChevronRight size={18} aria-hidden className="shrink-0 text-link" />}
                          </span>
                          <span className="shrink-0">
                            {formatShare(share, 0)} <span className="text-faint">({count(tasks, 'task')})</span>
                          </span>
                        </span>
                        <Meter share={share} label={formatShare(share, 0)} />
                      </>
                    )
                    return (
                      <li key={name} className="px-5 py-3.5 sm:px-6">
                        {name === otherCalls || name === endOfTask ? (
                          <div>{content}</div>
                        ) : (
                          <button type="button" onClick={() => go([...trail, name])} className="group block w-full text-left">
                            {content}
                          </button>
                        )}
                        <Examples title="See some sessions" examples={examples} />
                      </li>
                    )
                  })}
                </ul>
                {data.is_limited && <p className="border-t px-6 py-4 text-faint">There are very many calls, so only the newest 300,000 were used.</p>}
              </>
            )
          }}
        </Loaded>
      </Section>
    </>
  )
}
