import { useState } from 'react'
import { Link } from 'react-router'
import { useAsk } from '../api/hooks'
import type { Duration, Numbers } from '../api/types'
import { FilterBar } from '../components/FilterBar'
import { PageTitle } from '../components/Shell'
import { Table } from '../components/Table'
import { Choice, Loaded, Notice, Section } from '../components/ui'
import { formatCount, formatMs, formatShare } from '../lib/format'
import { describeThing, toolName, typeOf } from '../lib/names'
import { useFilters } from '../state/filters'

type View = 'tools' | 'targets'
type Order = 'calls' | 'failed' | 'slow'

const views = [
  ['tools', 'By tool'],
  ['targets', 'By command or file'],
] as const

const orders = [
  ['calls', 'Most used first'],
  ['failed', 'Most failures first'],
  ['slow', 'Slowest first'],
] as const

interface ToolRow {
  tool: string
  target: string
  numbers: Numbers
  duration: Duration | null
}

const compare: Record<Order, (a: ToolRow, b: ToolRow) => number> = {
  calls: (a, b) => b.numbers.calls - a.numbers.calls,
  failed: (a, b) => b.numbers.failed_calls - a.numbers.failed_calls,
  slow: (a, b) => (b.duration?.p50_ms ?? -1) - (a.duration?.p50_ms ?? -1),
}

const step = 25

export function Tools() {
  const { filter, linkTo } = useFilters()
  const [view, setView] = useState<View>('tools')
  const [order, setOrder] = useState<Order>('calls')
  const [shown, setShown] = useState(step)
  const tools = useAsk('tools', { filter, by_target: view === 'targets' })
  return (
    <>
      <PageTitle title="Tools">Which tools and commands your AI agent uses, how often they fail and how long they take.</PageTitle>
      <FilterBar />
      <Section
        title={view === 'tools' ? 'Every tool' : 'Every command and file'}
        actions={
          <div className="flex flex-wrap gap-x-6 gap-y-2">
            <Choice label="Show" value={view} options={views} onChange={setView} />
            <Choice label="Order" value={order} options={orders} onChange={setOrder} />
          </div>
        }
        isFlush
      >
        <Loaded from={tools} className="m-6 h-96">
          {({ tools: all }) =>
            all.length === 0 ? (
              <div className="px-5 sm:px-6">
                <Notice title="No tool was used">Choose a longer time or clear a filter.</Notice>
              </div>
            ) : (
              <>
                <Table<ToolRow>
                  keyOf={({ tool, target }) => `${tool} ${target}`}
                  rows={all.toSorted(compare[order]).slice(0, shown)}
                  columns={[
                    {
                      name: view === 'tools' ? 'Tool' : 'What it did',
                      isText: true,
                      show: ({ tool, target }) => (
                        <Link className="link break-words" to={linkTo('/calls', { tool, target: target || undefined })}>
                          {view === 'tools' ? toolName(tool) : describeThing({ tool, target, type: typeOf(tool) })}
                        </Link>
                      ),
                    },
                    { name: 'Calls', show: ({ numbers }) => formatCount(numbers.calls) },
                    { name: 'Failed', show: ({ numbers }) => (numbers.failed_calls === 0 ? <span className="text-faint">none</span> : `${formatCount(numbers.failed_calls)} (${formatShare(numbers.failed_calls / numbers.calls, 0)})`) },
                    { name: 'Usual time', explanation: 'half are faster', show: ({ duration }) => formatMs(duration?.p50_ms) },
                    { name: 'Slow time', explanation: '1 in 20 is slower', show: ({ duration }) => formatMs(duration?.p95_ms) },
                    { name: 'Helpfulness', explanation: 'out of 100', show: ({ numbers }) => (numbers.scored_calls === 0 ? <span className="text-faint">no score</span> : Math.round(numbers.total_usefulness / numbers.scored_calls)) },
                  ]}
                />
                {all.length > shown && (
                  <div className="border-t p-5">
                    <button type="button" className="button w-full" onClick={() => setShown(shown + step)}>
                      Show more
                    </button>
                  </div>
                )}
              </>
            )
          }
        </Loaded>
      </Section>
    </>
  )
}
