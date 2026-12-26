import { ChevronDown, ChevronRight } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { useProjectNames } from '../api/hooks'
import type { Example } from '../api/types'
import { formatWhen } from '../lib/format'
import { useFilters } from '../state/filters'

export function Examples({ title, examples }: { title: string; examples: Example[] }) {
  const [isOpen, setIsOpen] = useState(false)
  const { linkTo } = useFilters()
  const projectName = useProjectNames()
  if (examples.length === 0) return null
  return (
    <div>
      <button type="button" aria-expanded={isOpen} onClick={() => setIsOpen(!isOpen)} className="link inline-flex min-h-9 items-center gap-1.5 text-left">
        {isOpen ? <ChevronDown size={18} aria-hidden /> : <ChevronRight size={18} aria-hidden />}
        {title}
      </button>
      {isOpen && (
        <ul className="mt-1 rounded-lg bg-ground/60 px-4 py-2">
          {examples.map((example) => (
            <li key={example.event_id} className="py-1">
              <Link className="link" to={linkTo(`/sessions/${encodeURIComponent(example.session_id)}`)}>
                {projectName(example.project_id)}, {formatWhen(example.started_at)}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
