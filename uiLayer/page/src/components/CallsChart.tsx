import type { EChartsOption } from 'echarts'
import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router'
import { useAsk } from '../api/hooks'
import { failed as failedColor, main } from '../lib/colors'
import { count, formatAxisTime, formatCount, formatWhen, isAxisLabelShown } from '../lib/format'
import { useFilters } from '../state/filters'
import { Chart } from './Chart'
import { Loaded, Notice, Section } from './ui'

const text = { color: '#dccbf0', fontFamily: '"Exo 2 Variable", sans-serif', fontSize: 15 }

function lengthOf(ms: number): string {
  const hours = ms / 3_600_000
  if (hours < 1) return count(Math.round(ms / 60_000), 'minute')
  if (hours < 24) return count(hours, 'hour')
  return count(Math.round(hours / 24), 'day')
}

export function CallsChart() {
  const { filter, range, linkTo } = useFilters()
  const [isTable, setIsTable] = useState(false)
  const navigate = useNavigate()
  const buckets = Math.min(range.buckets, 60)
  const series = useAsk('series', { filter, buckets })
  const parts = useMemo(() => (series.data?.series[0]?.numbers ?? []).map((numbers, index) => ({ startsAt: series.data?.starts_at[index] ?? '', failed: numbers.failed_calls, other: numbers.calls - numbers.failed_calls, calls: numbers.calls })), [series.data])
  const open = (startsAt: string) => void navigate(linkTo('/calls', { from: startsAt, to: new Date(Date.parse(startsAt) + range.bucketMs).toISOString() }))
  const option = useMemo<EChartsOption>(() => {
    const starts = parts.map(({ startsAt }) => startsAt)
    const bar = (name: string, color: string, values: number[], isTop: boolean) => ({ type: 'bar' as const, name, stack: 'calls', data: values, barMaxWidth: 24, barCategoryGap: '20%', itemStyle: { color, borderColor: '#190d2e', borderWidth: 1, borderRadius: isTop ? [3, 3, 0, 0] : 0 }, emphasis: { disabled: true } })
    return {
      grid: { left: 0, right: 4, top: 14, bottom: 0, containLabel: true },
      xAxis: { type: 'category', data: starts, axisTick: { show: false }, axisLine: { lineStyle: { color: '#5b3b8c' } }, axisLabel: { ...text, margin: 12, hideOverlap: true, interval: range.spanMs <= 36 * 3_600_000 ? 'auto' : (index: number) => isAxisLabelShown(starts, index, range.spanMs), formatter: (value: string) => formatAxisTime(value, range.spanMs) } },
      yAxis: { type: 'value', splitNumber: 3, minInterval: 1, axisLabel: { ...text, formatter: (value: number) => formatCount(value) }, splitLine: { lineStyle: { color: '#33204f' } } },
      tooltip: {
        trigger: 'axis',
        confine: true,
        axisPointer: { type: 'shadow', shadowStyle: { color: 'rgba(255,255,255,0.06)' } },
        backgroundColor: '#27163f',
        borderColor: '#ff2e93',
        padding: 14,
        textStyle: { ...text, color: '#fff4fb', fontSize: 16 },
        formatter: (items) => {
          const part = parts[(Array.isArray(items) ? items[0] : items)?.dataIndex ?? 0]
          return part ? `<b>${formatWhen(part.startsAt)}</b><br>${part.calls === 0 ? 'No calls' : `${count(part.calls, 'call')}<br>${part.failed === 0 ? 'None failed' : `${formatCount(part.failed)} failed`}`}` : ''
        },
      },
      series: [bar('Failed', failedColor, parts.map((part) => part.failed), false), bar('Did not fail', main, parts.map((part) => part.other), true)],
    }
  }, [parts, range.spanMs])
  const isEmpty = parts.every(({ calls }) => calls === 0)
  return (
    <Section
      title="When the calls happened"
      description={`Each bar is ${lengthOf(range.bucketMs)}. Click a bar to see its calls.`}
      actions={
        <button type="button" className="link min-h-10" onClick={() => setIsTable(!isTable)}>
          {isTable ? 'Show as a chart' : 'Show as a table'}
        </button>
      }
    >
      <Loaded from={series} className="h-72">
        {() =>
          isEmpty ? (
            <Notice title="No calls in this time">Choose a longer time or clear a filter.</Notice>
          ) : isTable ? (
            <div className="max-h-96 overflow-y-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b text-left text-faint">
                    <th className="py-2 font-normal">From</th>
                    <th className="py-2 text-right font-normal">Calls</th>
                    <th className="py-2 text-right font-normal">Failed</th>
                  </tr>
                </thead>
                <tbody>
                  {parts
                    .filter(({ calls }) => calls > 0)
                    .map((part) => (
                      <tr key={part.startsAt} className="border-b last:border-0">
                        <td className="py-2">
                          <button type="button" className="link" onClick={() => open(part.startsAt)}>
                            {formatWhen(part.startsAt)}
                          </button>
                        </td>
                        <td className="py-2 text-right">{formatCount(part.calls)}</td>
                        <td className="py-2 text-right">{formatCount(part.failed)}</td>
                      </tr>
                    ))}
                </tbody>
              </table>
            </div>
          ) : (
            <>
              <ul className="mb-1 flex gap-6 text-soft">
                {(
                  [
                    ['Did not fail', main],
                    ['Failed', failedColor],
                  ] as const
                ).map(([name, color]) => (
                  <li key={name} className="flex items-center gap-2">
                    <span aria-hidden className="size-3.5 rounded-sm" style={{ background: color }} />
                    {name}
                  </li>
                ))}
              </ul>
              <Chart className="h-64" label="Calls over time. Use Show as a table to read the numbers." option={option} onPick={({ dataIndex }) => parts[dataIndex] && open(parts[dataIndex].startsAt)} />
            </>
          )
        }
      </Loaded>
    </Section>
  )
}
