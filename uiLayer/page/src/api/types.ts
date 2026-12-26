export type CallResult = 'SUCCEEDED' | 'FAILED' | 'UNKNOWN'
export type CallField = 'agent' | 'tool' | 'target' | 'type' | 'model' | 'effort' | 'project_id' | 'result'
export type CallOrder = 'NEWEST' | 'OLDEST' | 'SLOWEST'

export interface CallFilter {
  project_id?: string
  agent?: string
  session_id?: string
  tool?: string
  target?: string
  type?: string
  model?: string
  effort?: string
  result?: CallResult
  search?: string
  min_time_ms?: number
  max_time_ms?: number
  min_usefulness?: number
  max_usefulness?: number
  from?: string
  to?: string
}

export interface Project {
  id: string
  name: string
  description: string
  directories_of_interest: string[] | null
}

export interface Call {
  event_id: string
  session_id: string
  parent_session_id?: string
  turn_id?: string
  agent: string
  agent_id?: string
  started_agent_id?: string
  project_id: string
  project_name: string
  tool: string
  type: string
  target: string
  started_at: string
  time_taken_ms: number | null
  is_successful: boolean | null
  usefulness_percentage: number | null
  goal: string
  model?: string
  effort?: string
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
}

export interface Numbers {
  calls: number
  failed_calls: number
  scored_calls: number
  unhelpful_calls: number
  total_usefulness: number
  total_ms: number
  wasted_ms: number
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
}

export interface Summary {
  sessions: number
  numbers: Numbers
}

export interface Series {
  name: string
  is_other: boolean
  numbers: Numbers[]
}

export interface Duration {
  calls: number
  p50_ms: number
  p75_ms: number
  p95_ms: number
  p99_ms: number
  max_ms: number
}

export interface Facet {
  field: CallField
  values: { value: string; calls: number }[]
}

export interface Finding {
  finding_id: string
  rule: string
  session_id?: string
  project_id: string
  project_name: string
  subject: string
  message: string
  suggestion: string
  wasted_ms: number
  event_ids: string[]
  models: string[]
  agents: string[]
}

export type FunnelScope = 'TASK' | 'SESSION'

export interface FunnelStep {
  tool?: string
  target?: string
  type?: string
  result?: CallResult
}

export interface Example {
  session_id: string
  turn_id: string
  agent_id: string
  project_id: string
  event_id: string
  started_at: string
}

export interface FunnelResult {
  considered: number
  is_limited: boolean
  steps: { reached: number; stopped: number; median_ms_from_previous: number | null; p90_ms_from_previous: number | null; stopped_examples: Example[] }[]
  finished_examples: Example[]
  models: { model: string; reached: number[] }[]
}

export interface FlowResult {
  tasks: number
  is_limited: boolean
  nodes: { step: number; name: string; tasks: number }[]
  links: { step: number; from: string; to: string; tasks: number; examples: Example[] }[]
}

export interface SavedFunnel {
  id: string
  name: string
  scope: FunnelScope
  steps: FunnelStep[]
}

export type SessionOrder = 'NEWEST' | 'LONGEST' | 'MOST_FAILED'

export interface Session {
  session_id: string
  goal: string
  projects: { id: string; name: string }[]
  models: string[]
  agents: string[]
  started_at: string
  ended_at: string
  tasks: number
  numbers: Numbers
}

export type FeatureName = 'next_call' | 'failure' | 'waste' | 'off_track' | 'habits' | 'task_grouping' | 'similar_past_work' | 'model_advice'

export interface Predictions {
  remarks: string
  current_status: Partial<Record<FeatureName, { state: string; [key: string]: unknown }>>
  needed_for_inference_ready: Partial<Record<FeatureName, Record<string, unknown> | null>>
  prediction?: Partial<Record<FeatureName, Record<string, unknown>>>
}

export interface LatestEvent {
  event_id: string
  session_id: string
  project_id: string | null
  type: string
  name?: string
  input: Record<string, string>
  is_successful: boolean | null
  time_taken_ms: number | null
  goal: string
  model?: string
  started_at: string
  status: string
}

export interface EventDetails {
  event_id: string
  session_id: string
  type: string
  name?: string
  input: Record<string, unknown> | null
  output: unknown
  working_directory: string
  final_remarks: string
  goal: string
}

export interface Endpoints {
  projects: [Record<string, never>, { projects: Project[] }]
  latest_events: [{ project_id?: string; only_unscored?: boolean; limit?: number }, { events: LatestEvent[] }]
  event: [{ event_id: string }, EventDetails]
  search_sessions: [{ filter: CallFilter; order?: SessionOrder; offset?: number; limit?: number }, { sessions: Session[]; total: number }]
  funnel: [{ filter: CallFilter; steps: FunnelStep[]; scope: FunnelScope }, FunnelResult]
  flow: [{ filter: CallFilter; start_call?: string; depth: number }, FlowResult]
  predictions: [{ project_id: string; session_id?: string }, Predictions]
  dismiss_finding: [{ finding_id: string }, { dismissed: boolean }]
  search_findings: [{ filter: CallFilter; offset?: number; limit?: number }, { findings: Finding[] }]
  search_calls: [{ filter: CallFilter; order?: CallOrder; offset?: number; limit?: number }, { calls: Call[]; total: number }]
  facets: [{ filter: CallFilter; fields?: CallField[] }, { facets: Facet[] }]
  summary: [{ filter: CallFilter }, { current: Summary; previous: Summary | null }]
  series: [{ filter: CallFilter; group_by?: CallField; buckets: number }, { starts_at: string[]; series: Series[] }]
  durations: [{ filter: CallFilter; buckets: number }, { starts_at: string[]; durations: (Duration | null)[] }]
  tools: [{ filter: CallFilter; by_target?: boolean; without_duration?: boolean }, { tools: { tool: string; target: string; numbers: Numbers; duration: Duration | null }[] }]
}
