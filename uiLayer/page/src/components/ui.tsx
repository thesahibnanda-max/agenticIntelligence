import { Check, CircleAlert, CircleHelp, X } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { RequestError } from '../api/client'
import type { CallResult } from '../api/types'
import { resultNames } from '../lib/names'

export function Section({ title, description, actions, children, isFlush = false }: { title: string; description?: ReactNode; actions?: ReactNode; children: ReactNode; isFlush?: boolean }) {
  return (
    <section className="card min-w-0">
      <header className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3 px-5 pt-5 pb-4 sm:px-6">
        <div className="min-w-0 flex-1 basis-52">
          <h2 className="text-xl">{title}</h2>
          {description && <p className="mt-0.5 text-faint">{description}</p>}
        </div>
        {actions}
      </header>
      <div className={isFlush ? 'border-t' : 'px-5 pb-6 sm:px-6'}>{children}</div>
    </section>
  )
}

const resultLooks = {
  SUCCEEDED: { className: 'text-good', Icon: Check },
  FAILED: { className: 'text-bad', Icon: X },
  UNKNOWN: { className: 'text-warn', Icon: CircleHelp },
} as const

export function ResultMark({ result, hasText = false }: { result: CallResult; hasText?: boolean }) {
  const { className, Icon } = resultLooks[result]
  return (
    <span className={`inline-flex shrink-0 items-center gap-1.5 ${className}`} title={resultNames[result]}>
      <Icon size={20} strokeWidth={2.6} aria-hidden />
      <span className={hasText ? '' : 'sr-only'}>{resultNames[result]}</span>
    </span>
  )
}

export function Meter({ share, color, label }: { share: number; color?: string; label: string }) {
  const percent = Math.min(100, Math.max(0, share * 100))
  return (
    <span role="img" aria-label={label} className="block h-2.5 w-full overflow-hidden rounded-full bg-raised">
      <span className="block h-full rounded-full" style={{ width: `${percent}%`, minWidth: percent > 0 ? 4 : 0, background: color ?? 'linear-gradient(90deg, #7a4dff, #12a5c9 55%, #5fe9ff)' }} />
    </span>
  )
}

export function Choice<Value extends string>({ value, options, onChange, label }: { value: Value; options: readonly (readonly [Value, string])[]; onChange: (value: Value) => void; label: string }) {
  return (
    <div role="group" aria-label={label} className="flex flex-wrap gap-2">
      {options.map(([option, name]) => (
        <button key={option} type="button" aria-pressed={option === value} onClick={() => onChange(option)} className={`min-h-10 rounded-lg border px-3.5 ${option === value ? 'border-neon bg-neon/20 text-ink' : 'border-transparent text-soft hover:bg-raised'}`}>
          {name}
        </button>
      ))}
    </div>
  )
}

export function Loading({ className = 'h-40' }: { className?: string }) {
  return <div role="status" aria-label="Loading" className={`skeleton ${className}`} />
}

export function Notice({ title, children, isProblem = false }: { title: string; children?: ReactNode; isProblem?: boolean }) {
  return (
    <div role={isProblem ? 'alert' : undefined} className="flex gap-3 px-1 py-4">
      {isProblem && <CircleAlert className="mt-0.5 shrink-0 text-warn" size={22} aria-hidden />}
      <div className="min-w-0">
        <p className="font-semibold">{title}</p>
        {children && <div className="max-w-prose break-words text-soft">{children}</div>}
      </div>
    </div>
  )
}

export function Problem({ error }: { error: unknown }) {
  if (error instanceof RequestError && error.isStopped) {
    return (
      <Notice isProblem title="This can't be shown right now">
        It tries again by itself every few seconds.
      </Notice>
    )
  }
  return (
    <Notice isProblem title="This part could not be loaded">
      {error instanceof Error ? error.message.replace(/^./, (letter) => letter.toUpperCase()) : 'Reload the page to try again.'}
    </Notice>
  )
}

interface Loadable<Data> {
  data: Data | undefined
  error: unknown
}

export function useLastError({ data, error }: Loadable<unknown>): unknown {
  const [last, setLast] = useState<unknown>(null)
  const current = error ?? (data === undefined ? last : null)
  if (current !== last) setLast(current)
  return current
}

export function Loaded<Data>({ from, className, children }: { from: Loadable<Data>; className?: string; children: (data: Data) => ReactNode }) {
  const error = useLastError(from)
  if (error) return <Problem error={error} />
  if (from.data === undefined) return <Loading className={className} />
  return children(from.data)
}
