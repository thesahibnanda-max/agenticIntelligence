import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { useAsk } from '../api/hooks'
import type { Numbers, Summary } from '../api/types'
import { CallsChart } from '../components/CallsChart'
import { FilterBar } from '../components/FilterBar'
import { LearningSummary } from '../components/learning'
import { ProblemGroupItem } from '../components/problems'
import { SessionItem } from '../components/sessions'
import { PageTitle } from '../components/Shell'
import { Loaded, Meter, Notice, Section } from '../components/ui'
import { failed } from '../lib/colors'
import { count, formatCount, formatMs, formatShare, formatWhen } from '../lib/format'
import { agentName } from '../lib/agents'
import { describeThing, typeOf } from '../lib/names'
import { groupProblems } from '../lib/problems'
import { ranges } from '../lib/range'
import { EmptyPage } from '../state/emptyPage'
import { useFilters } from '../state/filters'

function helpful({ scored_calls, total_usefulness }: Numbers): number | undefined {
  return scored_calls > 0 ? total_usefulness / scored_calls : undefined
}

function Compare({ now, before, isMoreBetter }: { now: number | undefined; before: number | undefined; isMoreBetter: boolean }) {
  if (now === undefined || before === undefined) return null
  const change = now - before
  if (Math.abs(change) < 0.05) return <span className="text-soft">Same as the time before.</span>
  const isBetter = change > 0 === isMoreBetter
  return <span className={isBetter ? 'text-good' : 'text-bad'}>{isBetter ? 'Better' : 'Worse'} than the time before.</span>
}

function Figure({ name, value, unit, explanation, children }: { name: string; value: string; unit?: string; explanation: string; children?: ReactNode }) {
  return (
    <div className="card p-5 sm:p-6">
      <h2 className="text-base">{name}</h2>
      <p className="my-1 font-head text-[2.6rem] leading-tight">
        {value}
        {unit && <span className="ml-1.5 font-sans text-lg text-soft">{unit}</span>}
      </p>
      <p className="text-faint">{explanation}</p>
      {children && <p className="mt-1">{children}</p>}
    </div>
  )
}

function Answer({ current, previous }: { current: Summary; previous: Summary | null }) {
  const { filter, rangeName, range, linkTo } = useFilters()
  const facets = useAsk('facets', { filter, fields: ['agent'] })
  const agents = facets.data?.facets.find(({ field }) => field === 'agent')?.values.filter(({ value }) => value !== '') ?? []
  const only = filter.agent ?? (agents.length === 1 ? agents[0]?.value : undefined)
  const who = only ? agentName(only) : agents.length > 1 ? 'Your AI agents' : 'Your AI agent'
  const { numbers, sessions } = current
  const when = rangeName === 'custom' ? `between ${formatWhen(range.from)} and ${formatWhen(range.to)}` : rangeName === 'all' ? 'so far' : `in the ${ranges[rangeName].name.toLowerCase()}`
  if (numbers.calls === 0) {
    return (
      <div className="card p-6">
        <EmptyPage />
        <Notice title={`${who} did nothing that matches ${when}`}>Choose a longer time, clear a filter, or use your AI agent and come back.</Notice>
      </div>
    )
  }
  const before = previous && previous.numbers.calls > 0 ? previous.numbers : undefined
  const failedShare = (numbers.failed_calls / numbers.calls) * 100
  const failedBefore = before && (before.failed_calls / before.calls) * 100
  const lost = numbers.total_ms > 0 ? (numbers.wasted_ms / numbers.total_ms) * 100 : undefined
  const lostBefore = before && before.total_ms > 0 ? (before.wasted_ms / before.total_ms) * 100 : undefined
  const score = helpful(numbers)
  return (
    <>
      <p className="mb-6 max-w-4xl text-2xl leading-snug">
        {who} used {agents.length > 1 && !only ? 'their' : 'its'} tools{' '}
        <Link className="link font-semibold" to={linkTo('/calls')}>
          {count(numbers.calls, 'time')}
        </Link>{' '}
        in{' '}
        <Link className="link font-semibold" to={linkTo('/sessions')}>
          {count(sessions, 'session')}
        </Link>{' '}
        {when}.{' '}
        {numbers.failed_calls === 0 ? (
          'Nothing failed.'
        ) : (
          <>
            <Link className="link font-semibold" to={linkTo('/calls', { result: 'FAILED' })}>
              {formatCount(numbers.failed_calls)}
            </Link>{' '}
            of these calls failed.
          </>
        )}
      </p>
      <div className="grid gap-4 md:grid-cols-3">
        <Figure name="Failed calls" value={formatShare(failedShare / 100)} explanation={failedShare > 0 ? `About 1 in every ${Math.max(1, Math.round(100 / failedShare))} calls.` : 'Every call worked.'}>
          <Compare now={failedShare} before={failedBefore} isMoreBetter={false} />
        </Figure>
        <Figure name="Time lost" value={formatMs(numbers.wasted_ms)} explanation={`Spent on calls that failed or didn't help${lost === undefined ? '' : `, ${formatShare(lost / 100, 0)} of all tool time`}.`}>
          <Compare now={lost} before={lostBefore} isMoreBetter={false} />
        </Figure>
        <Figure name="Helpfulness" value={score === undefined ? 'No scores' : `${Math.round(score)}`} unit={score === undefined ? undefined : 'out of 100'} explanation="How much the calls helped, scored by your agent itself.">
          <Compare now={score} before={before && helpful(before)} isMoreBetter />
        </Figure>
      </div>
    </>
  )
}

function FailsMost() {
  const { filter, linkTo } = useFilters()
  const tools = useAsk('tools', { filter, by_target: true, without_duration: true })
  return (
    <Section title="What fails most" description="Click a line to see these failed calls." isFlush>
      <Loaded from={tools} className="m-6 h-64">
        {({ tools: all }) => {
          const worst = all
            .filter(({ numbers }) => numbers.failed_calls > 0)
            .toSorted((a, b) => b.numbers.failed_calls - a.numbers.failed_calls)
            .slice(0, 5)
          if (worst.length === 0) return <div className="px-5 sm:px-6"><Notice title="Nothing failed in this time" /></div>
          return (
            <ul className="divide-y">
              {worst.map(({ tool, target, numbers }) => (
                <li key={`${tool} ${target}`}>
                  <Link to={linkTo('/calls', { tool, target: target || undefined, result: 'FAILED' })} className="grid gap-1.5 px-5 py-3.5 hover:bg-raised sm:px-6">
                    <span className="flex justify-between gap-4">
                      <span className="min-w-0 truncate">
                        {describeThing({ tool, target, type: typeOf(tool) })}
                      </span>
                      <span className="shrink-0 text-soft">
                        failed {formatCount(numbers.failed_calls)} of {count(numbers.calls, 'time')}
                      </span>
                    </span>
                    <Meter color={failed} share={numbers.failed_calls / numbers.calls} label={`${formatShare(numbers.failed_calls / numbers.calls, 0)} failed`} />
                  </Link>
                </li>
              ))}
            </ul>
          )
        }}
      </Loaded>
    </Section>
  )
}

function WhatToImprove() {
  const { filter, linkTo } = useFilters()
  const findings = useAsk('search_findings', { filter, limit: 100 })
  return (
    <Section
      title="What you can improve"
      description="The problems that cost the most time."
      actions={
        <Link className="link min-h-10" to={linkTo('/problems')}>
          See all problems
        </Link>
      }
      isFlush
    >
      <Loaded from={findings} className="m-6 h-64">
        {({ findings: found }) =>
          found.length === 0 ? (
            <div className="px-5 sm:px-6">
              <Notice title="No problems found">When your agent repeats mistakes, you'll see it here with a tip.</Notice>
            </div>
          ) : (
            <ul className="divide-y">
              {groupProblems(found).slice(0, 3).map((group) => (
                <ProblemGroupItem key={group.key} group={group} />
              ))}
            </ul>
          )
        }
      </Loaded>
    </Section>
  )
}

function LatestSessions() {
  const { filter, linkTo } = useFilters()
  const sessions = useAsk('search_sessions', { filter, limit: 5 })
  return (
    <Section
      title="Latest sessions"
      description="What your agent worked on. Click one to follow it step by step."
      actions={
        <Link className="link min-h-10" to={linkTo('/sessions')}>
          See all sessions
        </Link>
      }
      isFlush
    >
      <Loaded from={sessions} className="m-6 h-64">
        {({ sessions: latest }) =>
          latest.length === 0 ? (
            <div className="px-5 sm:px-6">
              <Notice title="No sessions in this time" />
            </div>
          ) : (
            <ul className="divide-y">
              {latest.map((session) => (
                <SessionItem key={session.session_id} session={session} />
              ))}
            </ul>
          )
        }
      </Loaded>
    </Section>
  )
}

export function Home() {
  const { filter } = useFilters()
  const summary = useAsk('summary', { filter })
  return (
    <>
      <PageTitle title="What your agents did" />
      <FilterBar />
      <div className="grid grid-cols-1 gap-5">
        <div>
          <Loaded from={summary} className="h-72">
            {({ current, previous }) => <Answer current={current} previous={previous} />}
          </Loaded>
        </div>
        <CallsChart />
        <div className="grid grid-cols-1 items-start gap-5 xl:grid-cols-2">
          <FailsMost />
          <WhatToImprove />
        </div>
        <LatestSessions />
        <LearningSummary />
      </div>
    </>
  )
}
