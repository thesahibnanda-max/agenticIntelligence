import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus, X } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useSearchParams } from 'react-router'
import { post } from '../api/client'
import { useAsk } from '../api/hooks'
import type { CallResult, FunnelResult, FunnelScope, FunnelStep, SavedFunnel } from '../api/types'
import { Examples } from '../components/examples'
import { FilterBar, Options, Picker } from '../components/FilterBar'
import { PageTitle } from '../components/Shell'
import { Table } from '../components/Table'
import { Choice, Loaded, Meter, Notice, Section } from '../components/ui'
import { count, formatCount, formatMs, formatShare } from '../lib/format'
import { modelName } from '../lib/names'
import { commonTypes, examples, maxSteps, minSteps, readSteps, stepName, stepText, type FunnelSettings } from '../lib/steps'
import { pickFilter, useFilters } from '../state/filters'

const filters = ['range', 'project_id', 'agent', 'session_id', 'model', 'effort'] as const

const scopes = [
  ['TASK', 'Within one task'],
  ['SESSION', 'Within one session'],
] as const

function useFunnel() {
  const [params, setParams] = useSearchParams()
  const stepsText = params.get('steps')
  const scope: FunnelScope = params.get('scope') === 'SESSION' ? 'SESSION' : 'TASK'
  const steps = useMemo(() => readSteps(stepsText) ?? examples[0]?.steps ?? [], [stepsText])
  const change = (next: Partial<FunnelSettings>) =>
    setParams(
      (current) => {
        const changed = new URLSearchParams(current)
        changed.set('steps', JSON.stringify(next.steps ?? steps))
        changed.set('scope', next.scope ?? scope)
        return changed
      },
      { replace: true },
    )
  return { steps, scope, change }
}

function StepPicker({ step, onChange }: { step: FunnelStep; onChange: (step: FunnelStep) => void }) {
  const { filter } = useFilters()
  const shared = pickFilter(filter)
  const commands = useAsk('facets', { filter: { ...shared, type: 'CLI_CALL' }, fields: ['target'] })
  const tools = useAsk('facets', { filter: shared, fields: ['tool'] })
  const choices: FunnelStep[] = [
    ...commonTypes.map((type) => ({ type })),
    ...(commands.data?.facets[0]?.values ?? []).filter(({ value }) => value !== '').map(({ value }) => ({ tool: 'Bash', target: value })),
    ...(tools.data?.facets[0]?.values ?? []).map(({ value }) => ({ tool: value })),
  ]
  const name = stepName(step)
  return (
    <Picker name={name}>
      {(close) => (
        <Options
          close={close}
          options={choices.map((choice) => ({
            key: [choice.type, choice.tool, choice.target].filter(Boolean).join(' '),
            name: stepName(choice),
            detail: choice.type ? 'kind of step' : choice.target ? 'command' : 'tool',
            isChosen: stepName(choice) === name,
            choose: () => onChange({ ...choice, ...(step.result && { result: step.result }) }),
          }))}
        />
      )}
    </Picker>
  )
}

function Steps() {
  const { steps, scope, change } = useFunnel()
  const set = (index: number, step: FunnelStep) => change({ steps: steps.map((old, position) => (position === index ? step : old)) })
  return (
    <Section title="The steps to look for" description="In this order. Your agent may do other things in between." actions={<Choice label="Look" value={scope} options={scopes} onChange={(next) => change({ scope: next })} />}>
      <ol className="grid gap-3">
        {steps.map((step, index) => (
          <li key={index} className="flex flex-wrap items-center gap-2.5">
            <span className="grid size-8 shrink-0 place-items-center rounded-full bg-raised font-semibold">{index + 1}</span>
            <StepPicker step={step} onChange={(next) => set(index, next)} />
            <select
              aria-label={`Result of step ${index + 1}`}
              value={step.result ?? ''}
              onChange={(event) => {
                const { result: _, ...rest } = step
                set(index, event.target.value ? { ...rest, result: event.target.value as CallResult } : rest)
              }}
              className="min-h-11 rounded-lg border border-edge bg-panel px-3 hover:bg-raised"
            >
              <option value="">works or fails</option>
              <option value="SUCCEEDED">works</option>
              <option value="FAILED">fails</option>
            </select>
            {steps.length > minSteps && (
              <button type="button" aria-label={`Remove step ${index + 1}`} onClick={() => change({ steps: steps.filter((_, position) => position !== index) })} className="grid size-11 place-items-center rounded-lg text-soft hover:bg-raised hover:text-ink">
                <X size={19} aria-hidden />
              </button>
            )}
          </li>
        ))}
      </ol>
      {steps.length < maxSteps && (
        <button type="button" className="button mt-4" onClick={() => change({ steps: [...steps, { type: 'CLI_CALL' }] })}>
          <Plus size={18} aria-hidden />
          Add a step
        </button>
      )}
    </Section>
  )
}

function Result({ result, steps, scope }: { result: FunnelResult; steps: FunnelStep[]; scope: FunnelScope }) {
  const unit = scope === 'TASK' ? 'task' : 'session'
  const first = result.steps[0]?.reached ?? 0
  const last = result.steps.at(-1)?.reached ?? 0
  if (first === 0) return <Notice title={`No ${unit} has the first step`}>Your agent never did “{stepText(steps[0] ?? {})}” in this time. Choose another first step or a longer time.</Notice>
  const drops = result.steps.slice(0, -1).map(({ stopped, reached }, index) => ({ index, stopped, reached }))
  const worst = drops.toSorted((a, b) => b.stopped - a.stopped)[0]
  return (
    <>
      <p className="mb-6 max-w-4xl text-2xl leading-snug">
        <b>
          {formatCount(last)} of {count(first, unit)}
        </b>{' '}
        ({formatShare(last / first, 0)}) made it from the first to the last step.{' '}
        {worst && worst.stopped > 0 && (
          <span className="text-soft">
            Most of the others stopped after step {worst.index + 1} ({count(worst.stopped, unit)}).
          </span>
        )}
      </p>
      <ol className="grid gap-6">
        {result.steps.map(({ reached, stopped, median_ms_from_previous, stopped_examples }, index) => (
          <li key={index}>
            <p className="mb-1.5 flex flex-wrap justify-between gap-x-4">
              <span className="font-semibold">
                {index + 1}. {stepText(steps[index] ?? {})}
              </span>
              <span>
                {count(reached, unit)} <span className="text-faint">({formatShare(reached / first, 0)})</span>
              </span>
            </p>
            <Meter share={reached / first} label={`${formatShare(reached / first, 0)} got this far`} />
            <div className="mt-1.5 text-faint">
              {median_ms_from_previous !== null && <p>Usually {formatMs(median_ms_from_previous)} after the step before.</p>}
              {index < result.steps.length - 1 && stopped > 0 && <Examples title={`${count(stopped, unit)} stopped here, see some`} examples={stopped_examples} />}
              {index === result.steps.length - 1 && <Examples title={`See some that made it`} examples={result.finished_examples} />}
            </div>
          </li>
        ))}
      </ol>
      {result.is_limited && <p className="mt-5 text-faint">There are very many calls, so only the newest 300,000 were used.</p>}
    </>
  )
}

function Models({ result, scope }: { result: FunnelResult; scope: FunnelScope }) {
  if (result.models.length < 2) return null
  return (
    <Section title="Which AI model gets furthest" isFlush>
      <Table
        keyOf={({ model }) => model}
        rows={result.models}
        columns={[
          { name: 'AI model', isText: true, show: ({ model }) => modelName(model) },
          { name: scope === 'TASK' ? 'Tasks with step 1' : 'Sessions with step 1', show: ({ reached }) => formatCount(reached[0] ?? 0) },
          { name: 'Reached the last step', show: ({ reached }) => `${formatCount(reached.at(-1) ?? 0)} (${formatShare((reached.at(-1) ?? 0) / Math.max(1, reached[0] ?? 0), 0)})` },
        ]}
      />
    </Section>
  )
}

function Saved() {
  const { steps, scope, change } = useFunnel()
  const queries = useQueryClient()
  const [name, setName] = useState('')
  const saved = useQuery({ queryKey: ['saved_funnels'], queryFn: ({ signal }) => post<{ funnels: SavedFunnel[] }>('/ui/funnels/get-all', {}, signal) })
  const refresh = () => queries.invalidateQueries({ queryKey: ['saved_funnels'] })
  const save = useMutation({
    mutationFn: () => post('/ui/funnels/save', { funnel: { id: '', name: name.trim(), scope, steps } }),
    onSuccess: () => {
      setName('')
      return refresh()
    },
  })
  const remove = useMutation({ mutationFn: (id: string) => post('/ui/funnels/remove', { id }), onSuccess: refresh })
  const own = saved.data?.funnels ?? []
  return (
    <div className="mb-6 grid gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <span className="mr-1 text-soft">Questions to start with:</span>
        {examples.map(({ question, ...funnel }) => (
          <button key={question} type="button" aria-pressed={JSON.stringify(funnel.steps) === JSON.stringify(steps)} onClick={() => change(funnel)} className="button aria-pressed:border-neon aria-pressed:bg-neon/20">
            {question}
          </button>
        ))}
      </div>
      <div className="flex flex-wrap items-center gap-2">
        {own.length > 0 && <span className="mr-1 text-soft">Your own:</span>}
        {own.map((funnel) => (
          <span key={funnel.id} className="flex">
            <button type="button" onClick={() => change({ steps: funnel.steps, scope: funnel.scope })} className="button max-w-72 rounded-r-none">
              <span className="truncate">{funnel.name}</span>
            </button>
            <button type="button" aria-label={`Delete ${funnel.name}`} onClick={() => remove.mutate(funnel.id)} className="button rounded-l-none border-l-0 px-2.5">
              <X size={17} aria-hidden />
            </button>
          </span>
        ))}
        <form
          className="flex max-w-full"
          onSubmit={(event) => {
            event.preventDefault()
            if (name.trim()) save.mutate()
          }}
        >
          <input aria-label="Name for this funnel" value={name} maxLength={80} onChange={(event) => setName(event.target.value)} placeholder="Name it to keep it" className="min-h-11 w-52 min-w-0 rounded-l-lg border border-edge bg-panel px-3.5 placeholder:text-faint" />
          <button type="submit" disabled={!name.trim() || save.isPending} className="button rounded-l-none border-l-0 disabled:text-faint">
            Save
          </button>
        </form>
        {(save.isError || remove.isError) && (
          <span role="alert" className="text-bad">
            That didn't work, try again.
          </span>
        )}
      </div>
    </div>
  )
}

export function Funnels() {
  const { filter } = useFilters()
  const { steps, scope } = useFunnel()
  const result = useAsk('funnel', { filter: pickFilter(filter), steps, scope })
  return (
    <>
      <PageTitle title="Funnels">Choose some steps, and see how many of your agent's tasks get all the way through them and where the others stop.</PageTitle>
      <FilterBar only={filters} />
      <Saved />
      <div className="grid grid-cols-1 gap-5">
        <Steps />
        <Section title="How far they get">
          <Loaded from={result} className="h-72">
            {(data) => (data.steps.length === steps.length ? <Result result={data} steps={steps} scope={scope} /> : null)}
          </Loaded>
        </Section>
        {result.data && !result.error && <Models result={result.data} scope={scope} />}
      </div>
    </>
  )
}
