import { useAsk } from '../api/hooks'
import { useLastError } from '../components/ui'

export interface HealthPart {
  name: string
  job: string
  effect: string
  state: 'checking' | 'working' | 'broken'
}

export function useHealth() {
  const recording = useAsk('projects', {})
  const numbers = useAsk('search_calls', { filter: {}, limit: 1 })
  const learning = useAsk('predictions', { project_id: 'health' })
  const stateOf = (hasError: boolean, hasData: boolean) => (hasError ? 'broken' : hasData ? 'working' : 'checking')
  const parts: HealthPart[] = [
    { name: 'Recording', job: 'Saves what your AI agent does.', effect: 'New calls may be missing until this works again.', state: stateOf(Boolean(useLastError(recording)), recording.data !== undefined) },
    { name: 'Numbers and problems', job: 'Counts your calls and finds problems.', effect: 'Most pages stay empty until this works again.', state: stateOf(Boolean(useLastError(numbers)), numbers.data !== undefined) },
    { name: 'Learning', job: 'Learns from your calls and makes predictions.', effect: 'No new predictions until this works again.', state: stateOf(Boolean(useLastError(learning)), learning.data !== undefined) },
  ]
  const broken = parts.filter(({ state }) => state === 'broken').length
  const overall: HealthPart['state'] = broken > 0 ? 'broken' : parts.some(({ state }) => state === 'checking') ? 'checking' : 'working'
  return { parts, broken, overall }
}
