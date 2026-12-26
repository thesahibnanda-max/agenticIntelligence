import type { ReactNode } from 'react'
import { Link } from 'react-router'
import type { FeatureName, Predictions } from '../api/types'
import { FilterBar } from '../components/FilterBar'
import { features, isReady, reasonOf, stateOf, stepsOf, usePredictions } from '../components/learning'
import { PageTitle } from '../components/Shell'
import { Loading, Meter, Problem } from '../components/ui'
import { count, formatCount, formatShare, formatWhen } from '../lib/format'
import { readCallName, withModelNames } from '../lib/names'
import { useFilters } from '../state/filters'

type Values = Record<string, unknown>

function listOf(source: Values | undefined, field: string): Values[] {
  const value = source?.[field]
  return Array.isArray(value) ? value.filter((item): item is Values => typeof item === 'object' && item !== null) : []
}

function textOf(source: Values | undefined, field: string): string {
  const value = source?.[field]
  return typeof value === 'string' ? value : ''
}

function numberOf(source: Values | undefined, field: string): number {
  const value = source?.[field]
  return typeof value === 'number' ? value : 0
}

function firstGoal(goals: string): string {
  return goals.split(/\. (?=[A-Z])/)[0] ?? goals
}

function plainModel(name: string): string {
  return withModelNames(name).replace(/, (\w+) effort$/, ' ($1 effort)')
}

function exampleOf(group: Values | undefined): string | undefined {
  const goals = group?.['latest_goals']
  return Array.isArray(goals) ? goals.find((goal) => typeof goal === 'string') : undefined
}

function Line({ children, detail }: { children: ReactNode; detail?: ReactNode }) {
  return (
    <li className="flex flex-wrap items-baseline justify-between gap-x-6 py-2.5">
      <span className="min-w-0 break-words">{children}</span>
      {detail && <span className="text-soft">{detail}</span>}
    </li>
  )
}

function Lines({ children }: { children: ReactNode }) {
  return <ul className="divide-y border-t">{children}</ul>
}

const nothingYet = <p className="text-soft">It's ready, but has nothing to tell for this project yet.</p>

function Commands({ data, bad }: { data: Values; bad: 'failed' | 'wasted' }) {
  const commands = listOf(data, 'commands')
  const warnings = listOf(data, 'warnings')
  if (commands.length === 0 && warnings.length === 0) return nothingYet
  return (
    <Lines>
      {warnings.slice(0, 3).map((warning) => (
        <Line key={textOf(warning, 'call')} detail={`${formatShare(numberOf(warning, 'probability'), 0)} sure`}>
          Next time: <b>{readCallName(textOf(warning, 'call'))}</b> will probably {bad === 'failed' ? 'fail' : 'not help'}
        </Line>
      ))}
      {commands.slice(0, 5).map((command) => (
        <Line key={textOf(command, 'call')} detail={`${formatCount(numberOf(command, bad))} of ${count(numberOf(command, 'calls'), 'time')}`}>
          <b>{readCallName(textOf(command, 'call'))}</b> {bad === 'failed' ? 'failed' : 'didn’t help'} {formatShare(numberOf(command, 'share'), 0)} of the time
        </Line>
      ))}
    </Lines>
  )
}

function Learned({ name, data, groups }: { name: FeatureName; data: Values; groups: Values[] }) {
  const { linkTo } = useFilters()
  switch (name) {
    case 'failure':
      return <Commands data={data} bad="failed" />
    case 'waste':
      return <Commands data={data} bad="wasted" />
    case 'next_call': {
      const calls = listOf(data, 'calls')
      if (calls.length === 0) return nothingYet
      return (
        <>
          {textOf(data, 'after') && <p className="mb-3">After “{readCallName(textOf(data, 'after'))}”, these are the most likely next steps:</p>}
          <Lines>
            {calls.slice(0, 3).map((call) => (
              <Line key={textOf(call, 'call')} detail={`${formatShare(numberOf(call, 'probability'), 0)} likely`}>
                <b>{readCallName(textOf(call, 'call'))}</b>
              </Line>
            ))}
          </Lines>
        </>
      )
    }
    case 'off_track':
      return data['is_off_track'] === true ? (
        <p>
          <b className="text-warn">The latest session looks off track.</b> {withModelNames(textOf(data, 'explanation'))}
        </p>
      ) : (
        <p>The latest session looks fine. {withModelNames(textOf(data, 'explanation'))}</p>
      )
    case 'habits': {
      const habits = listOf(data, 'habits')
      if (habits.length === 0) return nothingYet
      return (
        <Lines>
          {habits.slice(0, 5).map((habit, index) => (
            <Line key={index} detail={count(numberOf(habit, 'sessions'), 'session')}>
              {textOf(habit, 'explanation')}
            </Line>
          ))}
        </Lines>
      )
    }
    case 'task_grouping': {
      if (groups.length === 0) return nothingYet
      return (
        <Lines>
          {groups.slice(0, 6).map((group) => {
            return (
              <Line key={numberOf(group, 'id')} detail={`${count(numberOf(group, 'tasks'), 'task')}, ${formatShare(numberOf(group, 'failed') / Math.max(1, numberOf(group, 'calls')), 0)} of calls failed`}>
                Tasks like <b>“{exampleOf(group) ?? textOf(group, 'name')}”</b>
              </Line>
            )
          })}
        </Lines>
      )
    }
    case 'similar_past_work': {
      const tasks = listOf(data, 'tasks')
      if (tasks.length === 0) return nothingYet
      return (
        <>
          <p className="mb-3">
            Your latest task was “{firstGoal(textOf(data, 'goal'))}”. These earlier tasks were like it:
          </p>
          <Lines>
            {tasks.slice(0, 3).map((task, index) => (
              <Line key={index} detail={`${count(numberOf(task, 'calls'), 'call')}, ${numberOf(task, 'failed') === 0 ? 'none' : formatCount(numberOf(task, 'failed'))} failed`}>
                <Link className="link" to={linkTo(`/sessions/${encodeURIComponent(textOf(task, 'session_id'))}`)}>
                  {firstGoal(textOf(task, 'goal'))}
                </Link>{' '}
                <span className="text-faint">{textOf(task, 'started_at') && formatWhen(textOf(task, 'started_at'))}</span>
              </Line>
            ))}
          </Lines>
        </>
      )
    }
    case 'model_advice': {
      const kinds = listOf(data, 'kinds')
      if (kinds.length === 0) return nothingYet
      return (
        <Lines>
          {kinds.slice(0, 6).map((kind) => {
            const best = textOf(kind, 'best_model')
            const example = exampleOf(groups.find((group) => textOf(group, 'name') === textOf(kind, 'kind')))
            const share = listOf(kind, 'models').find((model) => textOf(model, 'model') === best)
            return (
              <Line key={textOf(kind, 'kind')} detail={share && `${formatShare(numberOf(share, 'problem_share'), 0)} of its calls went wrong`}>
                {example ? <>For tasks like “{example}”</> : <>For tasks with the words “{textOf(kind, 'kind')}”</>}: {best ? <b>{plainModel(best)}</b> : 'no clear winner'}
              </Line>
            )
          })}
        </Lines>
      )
    }
  }
}

function Feature({ name, title, promise, predictions, isStopped }: { name: FeatureName; title: string; promise: string; predictions: Predictions | undefined; isStopped: boolean }) {
  const ready = isReady(name, predictions)
  const data = predictions?.prediction?.[name]
  const steps = stepsOf(name, predictions)
  return (
    <section className="card p-5 sm:p-6">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4">
        <h2 className="text-xl">{title}</h2>
        <span className={`font-semibold ${ready ? 'text-good' : isStopped ? 'text-warn' : 'text-soft'}`}>{isStopped ? 'Paused' : stateOf(name, predictions)}</span>
      </div>
      <p className="mb-4 text-soft">{promise}</p>
      {ready ? (
        data ? <Learned name={name} data={data} groups={listOf(predictions?.prediction?.task_grouping, 'groups')} /> : nothingYet
      ) : (
        <div className="grid gap-4 rounded-lg bg-ground/60 p-4">
          {steps.map((step) => (
            <div key={step.name}>
              <p className="flex justify-between gap-4">
                {step.name}
                <span className={step.have >= step.need ? 'text-good' : 'text-soft'}>{step.have >= step.need ? `${formatCount(step.have)}, enough` : `${formatCount(step.have)} of ${formatCount(step.need)}`}</span>
              </p>
              {step.have < step.need && (
                <span className="mt-1.5 block">
                  <Meter share={step.have / step.need} label={`${formatCount(step.have)} of ${formatCount(step.need)}`} />
                </span>
              )}
            </div>
          ))}
          <p>
            <b>What's missing: </b>
            {isStopped ? 'Learning is paused right now. It continues by itself.' : reasonOf(name, predictions)}
          </p>
        </div>
      )}
    </section>
  )
}

export function Intelligence() {
  const { predictions, projectName, error } = usePredictions()
  const found = error ? undefined : predictions.data
  const isPending = !found && !error
  const sorted = features.toSorted((a, b) => Number(isReady(b.name, found)) - Number(isReady(a.name, found)))
  const ready = features.filter(({ name }) => isReady(name, found)).length
  return (
    <>
      <PageTitle title="Intelligence">It learns from your own calls, only on this computer. A prediction appears once it has proved to be right often enough.</PageTitle>
      <FilterBar only={['project_id', 'session_id']} />
      {error ? <div className="card mb-5 px-5"><Problem error={error} /></div> : null}
      {found && (
        <p className="mb-5 text-xl">
          {ready} of {features.length} predictions are ready{projectName ? <>. You see what it learned about <b>{projectName}</b></> : null}.
        </p>
      )}
      <div className="grid grid-cols-1 gap-5">
        {isPending ? <Loading className="h-96" /> : sorted.map((feature) => <Feature key={feature.name} {...feature} predictions={found} isStopped={Boolean(error)} />)}
      </div>
    </>
  )
}
