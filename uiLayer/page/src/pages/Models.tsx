import { useState } from 'react'
import { Link } from 'react-router'
import { useAsk } from '../api/hooks'
import type { Numbers } from '../api/types'
import { FilterBar } from '../components/FilterBar'
import { PageTitle } from '../components/Shell'
import { Table } from '../components/Table'
import { Choice, Loaded, Notice, Section } from '../components/ui'
import { formatCount, formatMs, formatShare } from '../lib/format'
import { agentName } from '../lib/agents'
import { modelName } from '../lib/names'
import { useFilters } from '../state/filters'

interface ModelRow {
  name: string
  isOther: boolean
  numbers: Numbers
}

type View = 'agent' | 'model'

const views = [
  ['model', 'By AI model'],
  ['agent', 'By AI agent'],
] as const

export function Models() {
  const [view, setView] = useState<View>('model')
  const nameOf = view === 'agent' ? agentName : modelName
  const { filter, linkTo } = useFilters()
  const series = useAsk('series', { filter, group_by: view, buckets: 1 })
  return (
    <>
      <PageTitle title="Agents and models">How each AI agent and AI model did with your work.</PageTitle>
      <FilterBar />
      <Section title="Side by side" description="They may have done different kinds of work, so a lower number doesn't always mean worse. To compare fairly, choose one project or one kind of work above." actions={<Choice label="Compare" value={view} options={views} onChange={setView} />} isFlush>
        <Loaded from={series} className="m-6 h-64">
          {({ series: found }) => {
            const rows = found.flatMap(({ name, is_other, numbers }): ModelRow[] => (numbers[0] && numbers[0].calls > 0 ? [{ name, isOther: is_other, numbers: numbers[0] }] : []))
            return rows.length === 0 ? (
              <div className="px-5 sm:px-6">
                <Notice title="Nothing to compare">Choose a longer time or clear a filter.</Notice>
              </div>
            ) : (
              <Table<ModelRow>
                keyOf={({ name, isOther }) => (isOther ? 'other' : name)}
                rows={rows}
                columns={[
                  {
                    name: view === 'agent' ? 'AI agent' : 'AI model',
                    isText: true,
                    show: ({ name, isOther }) =>
                      isOther ? (
                        'All others'
                      ) : name ? (
                        <Link className="link" to={linkTo('/calls', { [view]: name })}>
                          {nameOf(name)}
                        </Link>
                      ) : (
                        nameOf(name)
                      ),
                  },
                  { name: 'Calls', show: ({ numbers }) => formatCount(numbers.calls) },
                  { name: 'Failed', show: ({ numbers }) => `${formatCount(numbers.failed_calls)} (${formatShare(numbers.failed_calls / numbers.calls, 0)})` },
                  { name: 'Helpfulness', explanation: 'out of 100', show: ({ numbers }) => (numbers.scored_calls === 0 ? <span className="text-faint">no score</span> : Math.round(numbers.total_usefulness / numbers.scored_calls)) },
                  { name: 'Time lost', explanation: "failed or didn't help", show: ({ numbers }) => formatMs(numbers.wasted_ms) },
                  { name: 'Tokens written', explanation: 'by the model', show: ({ numbers }) => formatCount(numbers.output_tokens) },
                  { name: 'Tokens read', explanation: 'mostly from the cache', show: ({ numbers }) => formatCount(numbers.input_tokens + numbers.cache_read_tokens + numbers.cache_write_tokens) },
                ]}
              />
            )
          }}
        </Loaded>
      </Section>
    </>
  )
}
