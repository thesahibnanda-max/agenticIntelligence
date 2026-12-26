import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'
import type { Session } from '../api/types'
import { count, formatCount, formatWhen } from '../lib/format'
import { agentName } from '../lib/agents'
import { modelName } from '../lib/names'
import { useFilters } from '../state/filters'

export function SessionItem({ session }: { session: Session }) {
  const { linkTo } = useFilters()
  const { calls, failed_calls } = session.numbers
  return (
    <li>
      <Link to={linkTo(`/sessions/${encodeURIComponent(session.session_id)}`)} className="flex items-center gap-4 px-5 py-4 hover:bg-raised sm:px-6">
        <span className="min-w-0 flex-1">
          <span className="block truncate text-lg font-semibold">{session.goal || 'Session without a goal'}</span>
          <span className="block text-faint">
            {session.projects.map(({ name }) => name || 'Unknown project').join(', ')} · {session.agents.map(agentName).join(', ')} · {session.models.map(modelName).join(', ') || 'Unknown model'} · {formatWhen(session.started_at)}
          </span>
        </span>
        <span className="shrink-0 text-right">
          <span className="block">{count(calls, 'call')}</span>
          <span className={failed_calls > 0 ? 'block text-bad' : 'block text-good'}>{failed_calls > 0 ? `${formatCount(failed_calls)} failed` : 'none failed'}</span>
        </span>
        <ChevronRight size={20} aria-hidden className="shrink-0 text-faint" />
      </Link>
    </li>
  )
}
