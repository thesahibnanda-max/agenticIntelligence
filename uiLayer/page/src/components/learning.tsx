import { Link } from 'react-router'
import { useAsk } from '../api/hooks'
import type { FeatureName, Predictions } from '../api/types'
import { count, formatShare } from '../lib/format'
import { useFilters } from '../state/filters'
import { Loaded, Meter, Section, useLastError } from './ui'

export const features: readonly { name: FeatureName; title: string; promise: string }[] = [
  { name: 'habits', title: 'Habits', promise: 'Finds steps your agent repeats in many sessions, like forgetting to run the tests.' },
  { name: 'failure', title: 'Risky commands', promise: 'Warns you which commands will probably fail.' },
  { name: 'waste', title: 'Wasted work', promise: 'Tells you which calls probably won’t help.' },
  { name: 'off_track', title: 'Going off track', promise: 'Notices when a session starts going in circles.' },
  { name: 'next_call', title: 'Next step', promise: 'Guesses what your agent will do next.' },
  { name: 'similar_past_work', title: 'Similar past work', promise: 'Finds earlier tasks that are like the current one.' },
  { name: 'task_grouping', title: 'Kinds of tasks', promise: 'Sorts your tasks into groups that belong together.' },
  { name: 'model_advice', title: 'Best AI model', promise: 'Tells you which AI model works best for which kind of task.' },
]

export interface Step {
  name: string
  have: number
  need: number
}

function numberIn(source: Record<string, unknown> | null | undefined, field: string): number | undefined {
  const value = source?.[field]
  return typeof value === 'number' ? value : undefined
}

export function stepsOf(name: FeatureName, predictions: Predictions | undefined): Step[] {
  const status = predictions?.current_status[name]
  const needed = predictions?.needed_for_inference_ready[name]
  if (!needed) return []
  const steps: Step[] = []
  const counted = (title: string, have: number | undefined, missing: number | undefined) => {
    if (have !== undefined && missing !== undefined) steps.push({ name: title, have, need: have + missing })
  }
  const known = (title: string, have: number | undefined, need: number | undefined) => {
    if (have !== undefined && need !== undefined) steps.push({ name: title, have: Math.min(have, need), need })
  }
  switch (name) {
    case 'next_call':
      counted('Calls recorded', numberIn(status, 'calls'), numberIn(needed, 'calls_missing'))
      break
    case 'failure':
    case 'waste':
      known('Times your most used command ran', numberIn(needed, 'most_so_far'), numberIn(needed, 'calls_of_one_command'))
      break
    case 'off_track':
      counted('Long sessions', numberIn(status, 'long_sessions'), numberIn(needed, 'long_sessions_missing'))
      counted('Sessions that looked off track', numberIn(status, 'flagged_before'), numberIn(needed, 'flagged_sessions_missing'))
      break
    case 'habits':
      counted('Sessions in one project', numberIn(status, 'most_sessions_in_one_project'), numberIn(needed, 'sessions_in_one_project_missing'))
      break
    case 'similar_past_work':
    case 'task_grouping':
      counted('Tasks with a goal', numberIn(status, 'tasks'), numberIn(needed, 'tasks_missing'))
      break
    case 'model_advice':
      known('AI models with enough tasks', numberIn(needed, 'models_with_enough_tasks'), numberIn(needed, 'models_needed'))
  }
  return steps
}

export function isReady(name: FeatureName, predictions: Predictions | undefined): boolean {
  return predictions?.current_status[name]?.state === 'ready'
}

function shareOfData(name: FeatureName, predictions: Predictions | undefined): number {
  const steps = stepsOf(name, predictions)
  return steps.length === 0 ? 0 : steps.reduce((sum, { have, need }) => sum + (need > 0 ? have / need : 1), 0) / steps.length
}

export function hasEnoughData(name: FeatureName, predictions: Predictions | undefined): boolean {
  const steps = stepsOf(name, predictions)
  return steps.length > 0 && steps.every(({ have, need }) => have >= need)
}

export function stateOf(name: FeatureName, predictions: Predictions | undefined): string {
  if (isReady(name, predictions)) return 'Ready'
  if (predictions?.current_status[name]?.state === 'paused') return 'Paused, it was wrong too often'
  return hasEnoughData(name, predictions) ? 'Has enough data, still testing' : 'Learning'
}

export function reasonOf(name: FeatureName, predictions: Predictions | undefined): string {
  const status = predictions?.current_status[name]
  const needed = predictions?.needed_for_inference_ready[name]
  const hasEnough = stepsOf(name, predictions).every(({ have, need }) => have >= need)
  if (name === 'next_call' && !numberIn(needed, 'calls_missing')) {
    const [right, toBeat] = [numberIn(status, 'accuracy'), numberIn(needed, 'accuracy_to_beat')]
    if (right !== undefined && toBeat !== undefined) return `It guesses right ${formatShare(right, 0)} of the time. It must do better than ${formatShare(toBeat, 0)}, which is what you get by always guessing the most common call, in 3 tests in a row.`
  }
  if (name === 'off_track' && hasEnough) {
    const [after, otherwise] = [numberIn(status, 'problems_after_flag'), numberIn(status, 'problems_otherwise')]
    if (after !== undefined && otherwise !== undefined) return `When it raised the alarm, ${formatShare(after, 0)} of the next calls went wrong. Otherwise it was ${formatShare(otherwise, 0)}. That difference is still too small to trust.`
  }
  if (name === 'habits' && hasEnough) return 'It has enough sessions, but no habit is clear enough yet. Everything it saw could still be chance.'
  const [first] = stepsOf(name, predictions).filter(({ have, need }) => have < need)
  const missing = first && first.need - first.have
  switch (missing === undefined ? undefined : name) {
    case 'next_call':
      return `${count(missing ?? 0, 'more call')}. Just keep using your AI agent.`
    case 'failure':
    case 'waste':
      return `One command must be used ${count(missing ?? 0, 'more time')}. Just keep using your AI agent.`
    case 'off_track':
      return `${count(missing ?? 0, 'more session')} with at least 15 calls.`
    case 'habits':
      return `${count(missing ?? 0, 'more session')} in the same project.`
    case 'similar_past_work':
    case 'task_grouping':
      return `${count(missing ?? 0, 'more task')} with a goal. Your agent writes the goal down by itself.`
    case 'model_advice':
      return 'At least two AI models must each have done 20 tasks. With only one model there is nothing to compare.'
  }
  const remarks = needed?.['remarks']
  return typeof remarks === 'string' ? `${remarks.replace(/^./, (letter) => letter.toUpperCase())}.` : 'More calls to learn from.'
}

export function usePredictions() {
  const { filter } = useFilters()
  const { data } = useAsk('projects', {})
  const latest = useAsk('search_sessions', { filter: { project_id: filter.project_id }, limit: 1 })
  const projectId = filter.project_id ?? latest.data?.sessions[0]?.projects[0]?.id ?? data?.projects[0]?.id
  const canAsk = projectId !== undefined || data !== undefined
  const predictions = useAsk('predictions', { project_id: projectId ?? 'none', session_id: filter.session_id }, { isEnabled: canAsk })
  return { predictions, projectName: data?.projects.find(({ id }) => id === projectId)?.name, error: useLastError(predictions) }
}

export function LearningSummary() {
  const { linkTo } = useFilters()
  const { predictions, error } = usePredictions()
  const ready = features.filter(({ name }) => isReady(name, predictions.data)).length
  return (
    <Section
      title="What it has learned about you"
      description={error ? 'Learning is paused right now.' : predictions.data ? `${ready} of ${count(features.length, 'prediction')} ${ready === 1 ? 'is' : 'are'} ready. The others are still learning.` : undefined}
      actions={
        <Link className="link min-h-10" to={linkTo('/intelligence')}>
          See everything it learned
        </Link>
      }
    >
      <Loaded from={{ data: predictions.data ?? (error ? null : undefined), error: null }} className="h-48">
        {(data) => (
          <ul className="grid gap-x-12 sm:grid-cols-2">
            {features.map(({ name, title }) => {
              const share = shareOfData(name, data ?? undefined)
              const ready = isReady(name, data ?? undefined)
              return (
                <li key={name} className="border-t py-3">
                  <span className="flex flex-wrap justify-between gap-x-4">
                    {title}
                    <span className={ready ? 'text-good' : 'text-faint'}>{error ? 'Paused' : stateOf(name, data ?? undefined)}</span>
                  </span>
                  {data && !ready && share < 1 && (
                    <span className="mt-2 block">
                      <Meter share={share} label={`${formatShare(share, 0)} of the data it needs`} />
                    </span>
                  )}
                </li>
              )
            })}
          </ul>
        )}
      </Loaded>
    </Section>
  )
}
