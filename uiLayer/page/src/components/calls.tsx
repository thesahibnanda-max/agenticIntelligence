import { X } from 'lucide-react'
import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { useAsk } from '../api/hooks'
import type { Call } from '../api/types'
import { formatMs, formatTime, formatWhen } from '../lib/format'
import { agentName } from '../lib/agents'
import { describeCall, modelName, resultOf, toolName } from '../lib/names'
import { useFilters } from '../state/filters'
import { Loaded, ResultMark } from './ui'

const maxShown = 20_000

export function CallText({ call }: { call: Pick<Call, 'tool' | 'type' | 'target'> }) {
  const { action, object } = describeCall(call)
  return (
    <>
      {action} <span className="font-semibold break-words">{object}</span>
    </>
  )
}

export function CallRow({ call, isChosen, onChoose, hasDay = false }: { call: Call; isChosen: boolean; onChoose: (call: Call) => void; hasDay?: boolean }) {
  return (
    <button type="button" aria-pressed={isChosen} onClick={() => onChoose(call)} className={`flex h-full w-full items-center gap-3 px-4 py-2.5 text-left sm:gap-4 sm:px-6 ${isChosen ? 'bg-neon/20' : 'hover:bg-raised'}`}>
      <ResultMark result={resultOf(call)} />
      <span className="min-w-0 flex-1">
        <span className="block truncate">
          <CallText call={call} />
        </span>
        {call.goal && <span className="small block truncate text-faint">{call.goal}</span>}
      </span>
      <span className="shrink-0 text-right">
        <span className="block">{formatMs(call.time_taken_ms)}</span>
        <span className="small block text-faint">{hasDay ? formatWhen(call.started_at) : formatTime(call.started_at)}</span>
      </span>
    </button>
  )
}

function asText(value: unknown): string {
  if (value === null || value === undefined) return ''
  return typeof value === 'string' ? value : JSON.stringify(value, null, 2)
}

function Text({ name, value }: { name: string; value: unknown }) {
  const text = asText(value)
  if (!text) return null
  return (
    <div className="mt-5">
      <h3 className="mb-1.5">{name}</h3>
      <pre className="max-h-96 overflow-auto rounded-lg border bg-ground p-4 font-mono text-[0.88rem] leading-relaxed break-words whitespace-pre-wrap">{text.length > maxShown ? `${text.slice(0, maxShown)}\n\n… ${text.length - maxShown} more characters` : text}</pre>
    </div>
  )
}

function Row({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div className="flex items-baseline justify-between gap-6 border-b py-2.5">
      <dt className="shrink-0 text-faint">{name}</dt>
      <dd className="min-w-0 text-right break-words">{children}</dd>
    </div>
  )
}

const inputNames: Record<string, string> = { command: 'The command', file_path: 'The file', old_string: 'Text before', new_string: 'Text after', content: 'New content', pattern: 'Searched for', url: 'The address', prompt: 'Instructions', description: 'Description', path: 'Where', query: 'Searched for' }

export function CallDetails({ call, onClose }: { call: Call; onClose: () => void }) {
  const [isOutputShown, setIsOutputShown] = useState(false)
  const details = useAsk('event', { event_id: call.event_id }, { isLive: false })
  const { linkTo } = useFilters()
  const box = useRef<HTMLElement>(null)
  useEffect(() => setIsOutputShown(false), [call.event_id])
  useEffect(() => {
    const before = document.activeElement
    box.current?.focus({ preventScroll: true })
    const pressed = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', pressed)
    return () => {
      window.removeEventListener('keydown', pressed)
      if (before instanceof HTMLElement) before.focus({ preventScroll: true })
    }
  }, [onClose])
  return (
    <>
      <button type="button" aria-label="Close the details" className="fixed inset-0 z-40 bg-black/60" onClick={onClose} />
      <aside ref={box} tabIndex={-1} role="dialog" aria-label="Call details" className="fixed inset-y-0 right-0 z-50 flex w-full max-w-2xl flex-col border-l bg-panel outline-none">
        <header className="flex items-start justify-between gap-4 border-b p-5 sm:p-6">
          <div className="min-w-0">
            <h2 className="text-xl font-normal break-words">
              <CallText call={call} />
            </h2>
            {call.goal && <p className="mt-1 break-words text-soft">Why: {call.goal}</p>}
          </div>
          <button type="button" aria-label="Close" onClick={onClose} className="button shrink-0 px-2.5">
            <X size={20} aria-hidden />
          </button>
        </header>
        <div className="flex-1 overflow-y-auto p-5 sm:p-6">
          <dl>
            <Row name="Result">
              <ResultMark result={resultOf(call)} hasText />
            </Row>
            <Row name="How long it took">{formatMs(call.time_taken_ms)}</Row>
            <Row name="How helpful it was">{call.usefulness_percentage === null ? 'Your agent gave no score' : `${call.usefulness_percentage} out of 100, scored by your agent`}</Row>
            <Row name="When">{formatWhen(call.started_at)}</Row>
            <Row name="AI agent">{agentName(call.agent)}</Row>
            <Row name="AI model">
              {modelName(call.model)}
              {call.effort ? `, ${call.effort} effort` : ''}
            </Row>
            <Row name="Tool">{toolName(call.tool)}</Row>
            <Row name="Project">{call.project_name || 'Unknown project'}</Row>
            <Row name="Session">
              <Link className="link" to={linkTo(`/sessions/${encodeURIComponent(call.session_id)}`)}>
                Open the whole session
              </Link>
            </Row>
          </dl>
          <Loaded from={details} className="mt-5 h-40">
            {(event) => (
              <>
                <Text name="What your agent learned" value={event.final_remarks} />
                {Object.entries(event.input ?? {}).map(([name, value]) => (
                  <Text key={name} name={inputNames[name] ?? name.replaceAll('_', ' ').replace(/^./, (letter) => letter.toUpperCase())} value={value} />
                ))}
                {isOutputShown ? (
                  <Text name="The answer it got" value={asText(event.output) || 'Nothing came back.'} />
                ) : (
                  <button type="button" className="button mt-5 w-full" onClick={() => setIsOutputShown(true)}>
                    Show the answer it got (may contain private text)
                  </button>
                )}
              </>
            )}
          </Loaded>
        </div>
      </aside>
    </>
  )
}
