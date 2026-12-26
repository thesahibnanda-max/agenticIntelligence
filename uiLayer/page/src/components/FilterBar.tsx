import { ChevronDown, Search, X } from 'lucide-react'
import { useEffect, useId, useRef, useState, type ReactNode } from 'react'
import { useAsk, useProjectNames } from '../api/hooks'
import type { CallField, CallFilter } from '../api/types'
import { count, formatCount, formatMs, formatWhen } from '../lib/format'
import { valueName } from '../lib/names'
import { isRangeName, ranges, type RangeName } from '../lib/range'
import { useFilters, type FilterChange } from '../state/filters'

export type FilterName = 'range' | 'session_id' | 'search' | 'length' | 'usefulness' | CallField

const allFilters: readonly FilterName[] = ['range', 'project_id', 'agent', 'session_id', 'model', 'result', 'tool', 'target', 'type', 'effort', 'length', 'usefulness', 'search']
const alwaysShown: readonly FilterName[] = ['range', 'project_id', 'agent', 'session_id', 'model', 'result', 'tool', 'target']

const names: Record<Exclude<FilterName, 'search'>, string> = {
  range: 'Time',
  project_id: 'Project',
  agent: 'AI agent',
  session_id: 'Session',
  model: 'AI model',
  result: 'Result',
  tool: 'Tool',
  target: 'Command or file',
  type: 'Kind of work',
  effort: 'Effort',
  length: 'How long',
  usefulness: 'How helpful',
}

const lengths = [
  ['Under 1 second', undefined, 999],
  ['1 to 10 seconds', 1000, 10_000],
  ['Over 10 seconds', 10_001, undefined],
  ['Over 1 minute', 60_001, undefined],
] as const

const scores = [
  ['Not helpful (0 to 25%)', undefined, 25],
  ['Somewhat helpful (26 to 75%)', 26, 75],
  ['Very helpful (over 75%)', 76, undefined],
] as const

export function Picker({ name, value, isDefault = false, onClear, children }: { name: string; value?: string; isDefault?: boolean; onClear?: () => void; children: (close: () => void) => ReactNode }) {
  const [isOpen, setIsOpen] = useState(false)
  const box = useRef<HTMLDivElement>(null)
  const opener = useRef<HTMLButtonElement>(null)
  const id = useId()
  useEffect(() => {
    if (!isOpen) return
    const outside = (event: PointerEvent) => {
      if (event.target instanceof Node && !box.current?.contains(event.target)) setIsOpen(false)
    }
    const pressed = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setIsOpen(false)
        opener.current?.focus()
      }
      if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        const options = [...(box.current?.querySelectorAll<HTMLElement>('[data-option]') ?? [])]
        const next = options.indexOf(document.activeElement as HTMLElement) + (event.key === 'ArrowDown' ? 1 : -1)
        event.preventDefault()
        options[Math.min(options.length - 1, Math.max(0, next))]?.focus()
      }
    }
    document.addEventListener('pointerdown', outside)
    document.addEventListener('keydown', pressed)
    return () => {
      document.removeEventListener('pointerdown', outside)
      document.removeEventListener('keydown', pressed)
    }
  }, [isOpen])
  const close = () => {
    setIsOpen(false)
    opener.current?.focus()
  }
  return (
    <div ref={box} className="relative max-w-full">
      <div className={`flex min-h-11 max-w-full items-stretch rounded-lg border ${value && !isDefault ? 'border-neon bg-neon/20' : 'border-edge bg-panel hover:bg-raised'}`}>
        <button ref={opener} type="button" aria-expanded={isOpen} aria-controls={id} onClick={() => setIsOpen(!isOpen)} className="flex min-w-0 items-center gap-2 px-3.5">
          <span className={value ? 'shrink-0 text-soft' : 'shrink-0'}>
            {name}
            {value && ':'}
          </span>
          {value && <span className="max-w-52 truncate font-semibold">{value}</span>}
          {!onClear && <ChevronDown size={17} aria-hidden className="shrink-0 text-faint" />}
        </button>
        {onClear && (
          <button type="button" aria-label={`Remove the filter ${name}`} onClick={onClear} className="grid w-9 shrink-0 place-items-center rounded-r-lg text-soft hover:bg-white/10 hover:text-ink">
            <X size={17} aria-hidden />
          </button>
        )}
      </div>
      {isOpen && (
        <div id={id} role="dialog" aria-label={name} className="card fixed inset-x-3 bottom-3 z-50 flex max-h-[70dvh] flex-col border-edge bg-panel shadow-2xl shadow-black sm:absolute sm:inset-x-auto sm:top-full sm:bottom-auto sm:left-0 sm:mt-2 sm:max-h-96 sm:w-96">
          {children(close)}
        </div>
      )}
    </div>
  )
}

export interface Option {
  key: string
  name: string
  detail?: string
  isChosen: boolean
  choose: () => void
}

export function Options({ options, isLoading, onType, close }: { options: Option[]; isLoading?: boolean; onType?: (text: string) => void; close: () => void }) {
  const [text, setText] = useState('')
  const shown = onType ? options : options.filter(({ name, key }) => `${name} ${key}`.toLowerCase().includes(text.trim().toLowerCase()))
  return (
    <>
      {(onType || options.length > 6) && (
        <label className="flex items-center gap-2 border-b px-4 py-3">
          <Search size={18} aria-hidden className="text-faint" />
          <input
            autoFocus
            value={text}
            onChange={(event) => {
              setText(event.target.value)
              onType?.(event.target.value)
            }}
            aria-label="Search this list"
            placeholder="Type to search"
            className="w-full bg-transparent outline-none placeholder:text-faint"
          />
        </label>
      )}
      <ul className="overflow-y-auto p-1.5">
        {shown.map(({ key, name, detail, isChosen, choose }) => (
          <li key={key}>
            <button
              type="button"
              data-option
              aria-pressed={isChosen}
              title={key}
              onClick={() => {
                choose()
                close()
              }}
              className={`flex w-full items-baseline justify-between gap-4 rounded-md px-3 py-2 text-left hover:bg-raised focus:bg-raised ${isChosen ? 'bg-neon/20 font-semibold' : ''}`}
            >
              <span className="min-w-0 break-words">{name}</span>
              {detail && <span className="small shrink-0 font-normal text-faint">{detail}</span>}
            </button>
          </li>
        ))}
        {shown.length === 0 && <li className="px-3 py-3 text-faint">{isLoading ? 'Loading…' : 'Nothing found'}</li>}
      </ul>
    </>
  )
}

function without(filter: CallFilter, ...fields: (keyof CallFilter)[]): CallFilter {
  return Object.fromEntries(Object.entries(filter).filter(([field]) => !fields.includes(field as keyof CallFilter)))
}

function TimeOptions({ close }: { close: () => void }) {
  const { rangeName, range, change } = useFilters()
  const local = (timestamp: string) => {
    const date = new Date(timestamp)
    return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
  }
  const [from, setFrom] = useState(() => local(range.from))
  const [to, setTo] = useState(() => local(range.to))
  const isValid = Date.parse(from) < Date.parse(to)
  return (
    <>
      <Options close={close} options={(Object.keys(ranges) as RangeName[]).map((name) => ({ key: name, name: ranges[name].name, isChosen: name === rangeName, choose: () => change({ range: name }) }))} />
      <form
        className="grid gap-2 border-t p-4"
        onSubmit={(event) => {
          event.preventDefault()
          if (!isValid) return
          change({ from: new Date(from).toISOString(), to: new Date(to).toISOString() })
          close()
        }}
      >
        <p className="font-semibold">Or choose the dates yourself</p>
        {(
          [
            ['From', from, setFrom],
            ['To', to, setTo],
          ] as const
        ).map(([name, value, set]) => (
          <label key={name} className="flex items-center justify-between gap-3">
            {name}
            <input type="datetime-local" required value={value} onChange={(event) => set(event.target.value)} className="rounded-md border border-edge bg-ground px-2 py-1.5" />
          </label>
        ))}
        <button type="submit" disabled={!isValid} className="button mt-1 disabled:opacity-50">
          {isValid ? 'Show these dates' : 'From must be before To'}
        </button>
      </form>
    </>
  )
}

function SessionOptions({ close }: { close: () => void }) {
  const { filter, change } = useFilters()
  const [search, setSearch] = useState('')
  const [sent, setSent] = useState('')
  useEffect(() => {
    const timer = setTimeout(() => setSent(search.trim().slice(0, 200)), 250)
    return () => clearTimeout(timer)
  }, [search])
  const sessions = useAsk('search_sessions', { filter: { ...without(filter, 'session_id', 'search'), search: sent || undefined }, limit: 50 }, { isLive: false })
  return (
    <Options
      close={close}
      isLoading={sessions.isPending}
      onType={setSearch}
      options={(sessions.data?.sessions ?? []).map((session) => ({
        key: session.session_id,
        name: session.goal || 'Session without a goal',
        detail: formatWhen(session.started_at),
        isChosen: session.session_id === filter.session_id,
        choose: () => change({ session_id: session.session_id }),
      }))}
    />
  )
}

function FieldOptions({ field, close }: { field: CallField; close: () => void }) {
  const { filter, change } = useFilters()
  const projectName = useProjectNames()
  const facets = useAsk('facets', { filter, fields: [field] })
  const values = facets.data?.facets.find((facet) => facet.field === field)?.values.filter(({ value }) => value !== '') ?? []
  return <Options close={close} isLoading={facets.isPending} options={values.map(({ value, calls }) => ({ key: value, name: valueName(field, value, projectName), detail: count(calls, 'call'), isChosen: filter[field] === value, choose: () => change({ [field]: value }) }))} />
}

function SessionPicker() {
  const { filter, change } = useFilters()
  const chosen = useAsk('search_sessions', { filter: { session_id: filter.session_id }, limit: 1 }, { isEnabled: filter.session_id !== undefined, isLive: false })
  const name = filter.session_id && (chosen.data?.sessions.find(({ session_id }) => session_id === filter.session_id)?.goal || filter.session_id.slice(0, 8))
  return (
    <Picker name={names.session_id} value={name || undefined} onClear={filter.session_id ? () => change({ session_id: undefined }) : undefined}>
      {(close) => <SessionOptions close={close} />}
    </Picker>
  )
}

function RangePicker({ name, unit, choices, fields }: { name: string; unit: (value: number) => string; choices: readonly (readonly [string, number | undefined, number | undefined])[]; fields: readonly ['min_time_ms', 'max_time_ms'] | readonly ['min_usefulness', 'max_usefulness'] }) {
  const { filter, change } = useFilters()
  const [least, most] = [filter[fields[0]], filter[fields[1]]]
  const isSet = least !== undefined || most !== undefined
  const known = choices.find(([, from, to]) => from === least && to === most)?.[0]
  const text = known ?? (least !== undefined && most !== undefined ? `${unit(least)} to ${unit(most)}` : least !== undefined ? `at least ${unit(least)}` : most !== undefined ? `at most ${unit(most)}` : undefined)
  const set = (from: number | undefined, to: number | undefined) => change({ [fields[0]]: from, [fields[1]]: to } as FilterChange)
  return (
    <Picker name={name} value={text} onClear={isSet ? () => set(undefined, undefined) : undefined}>
      {(close) => <Options close={close} options={choices.map(([title, from, to]) => ({ key: title, name: title, isChosen: title === known, choose: () => set(from, to) }))} />}
    </Picker>
  )
}

function SearchBox() {
  const { filter, change } = useFilters()
  const [text, setText] = useState(filter.search ?? '')
  const sent = useRef(filter.search ?? '')
  useEffect(() => {
    if ((filter.search ?? '') !== sent.current) {
      sent.current = filter.search ?? ''
      setText(sent.current)
    }
  }, [filter.search])
  useEffect(() => {
    if (text.trim() === sent.current) return
    const timer = setTimeout(() => {
      sent.current = text.trim()
      change({ search: sent.current })
    }, 250)
    return () => clearTimeout(timer)
  }, [text, change])
  return (
    <label className="flex min-h-12 w-full items-center gap-3 rounded-lg border border-edge bg-panel px-4 focus-within:border-link">
      <Search size={20} className="shrink-0 text-faint" aria-hidden />
      <input type="search" value={text} maxLength={200} onChange={(event) => setText(event.target.value)} placeholder="Search for a command, file or goal, for example: go test" aria-label="Search" className="w-full min-w-0 bg-transparent outline-none placeholder:text-faint" />
    </label>
  )
}

export function FilterBar({ only = allFilters }: { only?: readonly FilterName[] }) {
  const { filter, rangeName, range, change, clear } = useFilters()
  const projectName = useProjectNames()
  const [isMoreOpen, setIsMoreOpen] = useState(false)
  const isSet = (name: FilterName) => (name === 'range' ? rangeName !== '7d' : name === 'length' ? filter.min_time_ms !== undefined || filter.max_time_ms !== undefined : name === 'usefulness' ? filter.min_usefulness !== undefined || filter.max_usefulness !== undefined : filter[name] !== undefined)
  const hidden = only.filter((name) => name !== 'search' && !alwaysShown.includes(name) && !isSet(name))
  return (
    <div className="mb-6 grid gap-3" role="search" aria-label="Filters">
      {only.includes('search') && <SearchBox />}
      <div className="flex flex-wrap items-center gap-2">
        {only.map((name) => {
          if (name === 'search' || (hidden.includes(name) && !isMoreOpen)) return null
          if (name === 'range') {
            return (
              <Picker key={name} name={names.range} isDefault={rangeName === '7d'} value={isRangeName(rangeName) ? ranges[rangeName].name : `${formatWhen(range.from)} to ${formatWhen(range.to)}`}>
                {(close) => <TimeOptions close={close} />}
              </Picker>
            )
          }
          if (name === 'session_id') return <SessionPicker key={name} />
          if (name === 'length') return <RangePicker key={name} name={names.length} unit={formatMs} choices={lengths} fields={['min_time_ms', 'max_time_ms']} />
          if (name === 'usefulness') return <RangePicker key={name} name={names.usefulness} unit={(value) => `${formatCount(value)}%`} choices={scores} fields={['min_usefulness', 'max_usefulness']} />
          const value = filter[name]
          return (
            <Picker key={name} name={names[name]} value={value && valueName(name, value, projectName)} onClear={value ? () => change({ [name]: undefined }) : undefined}>
              {(close) => <FieldOptions field={name} close={close} />}
            </Picker>
          )
        })}
        {(hidden.length > 0 || isMoreOpen) && (
          <button type="button" onClick={() => setIsMoreOpen(!isMoreOpen)} className="link min-h-11 px-2">
            {isMoreOpen ? 'Fewer filters' : 'More filters'}
          </button>
        )}
        {only.some(isSet) && (
          <button type="button" onClick={clear} className="link min-h-11 px-2">
            Clear all
          </button>
        )}
      </div>
    </div>
  )
}
