import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ChevronDown, ChevronRight } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { ask } from '../api/client'
import type { Finding } from '../api/types'
import { count, formatMs } from '../lib/format'
import { agentName } from '../lib/agents'
import { modelName } from '../lib/names'
import { describeProblem, type ProblemGroup } from '../lib/problems'
import { useFilters } from '../state/filters'

function Occurrence({ finding, hasLink }: { finding: Finding; hasLink: boolean }) {
  const { linkTo } = useFilters()
  const queries = useQueryClient()
  const hide = useMutation({ mutationFn: () => ask('dismiss_finding', { finding_id: finding.finding_id }), onSuccess: () => queries.invalidateQueries({ queryKey: ['search_findings'] }) })
  return (
    <li className="py-3">
      <p className="break-words">{describeProblem(finding).title}</p>
      <p className="flex flex-wrap gap-x-5 text-faint">
        <span>{finding.project_name || 'Unknown project'}</span>
        {finding.agents.length > 0 && <span>{finding.agents.map(agentName).join(' and ')}</span>}
        {finding.models.length > 0 && <span>{finding.models.map(modelName).join(' and ')}</span>}
        <span>{formatMs(finding.wasted_ms)} lost</span>
        {hasLink && finding.session_id && (
          <Link className="link" to={linkTo(`/sessions/${encodeURIComponent(finding.session_id)}`)}>
            See the session
          </Link>
        )}
        <button type="button" className="link" disabled={hide.isPending} onClick={() => hide.mutate()}>
          {hide.isError ? 'Could not hide it, try again' : 'Hide'}
        </button>
      </p>
    </li>
  )
}

const step = 10

export function ProblemGroupItem({ group, hasLinks = true }: { group: ProblemGroup; hasLinks?: boolean }) {
  const [shown, setShown] = useState(0)
  const { findings, title, advice, lostMs } = group
  return (
    <li className="px-5 py-5 sm:px-6">
      <h3 className="text-lg break-words">{title}</h3>
      <p className="mt-1 break-words text-soft">
        <span className="font-semibold text-ink">What to do: </span>
        {advice}
      </p>
      <button type="button" aria-expanded={shown > 0} onClick={() => setShown(shown > 0 ? 0 : step)} className="link mt-1 inline-flex min-h-10 items-center gap-1.5 text-left">
        {shown > 0 ? <ChevronDown size={18} aria-hidden /> : <ChevronRight size={18} aria-hidden />}
        {count(findings.length, 'case')} found, {formatMs(lostMs)} lost
      </button>
      {shown > 0 && (
        <ul className="mt-1 divide-y rounded-lg bg-ground/60 px-4">
          {findings.slice(0, shown).map((finding) => (
            <Occurrence key={finding.finding_id} finding={finding} hasLink={hasLinks} />
          ))}
          {findings.length > shown && (
            <li className="py-2">
              <button type="button" className="link min-h-10" onClick={() => setShown(shown + step)}>
                Show more
              </button>
            </li>
          )}
        </ul>
      )}
    </li>
  )
}
