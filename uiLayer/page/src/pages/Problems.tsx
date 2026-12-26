import { useAsk } from '../api/hooks'
import { FilterBar } from '../components/FilterBar'
import { ProblemGroupItem } from '../components/problems'
import { PageTitle } from '../components/Shell'
import { Loaded, Notice, Section } from '../components/ui'
import { groupProblems } from '../lib/problems'
import { useFilters } from '../state/filters'

const limit = 100

export function Problems() {
  const { filter } = useFilters()
  const findings = useAsk('search_findings', { filter, limit })
  return (
    <>
      <PageTitle title="Problems">Things your AI agent does again and again that cost time, and what you can do about them.</PageTitle>
      <FilterBar />
      <Section title="Problems found" description="The ones that cost the most time come first." isFlush>
        <Loaded from={findings} className="m-6 h-96">
          {({ findings: found }) =>
            found.length === 0 ? (
              <div className="px-5 sm:px-6">
                <Notice title="No problems found">Choose a longer time or clear a filter. When your agent repeats mistakes, you'll see it here with a tip.</Notice>
              </div>
            ) : (
              <>
                <ul className="divide-y">
                  {groupProblems(found).map((group) => (
                    <ProblemGroupItem key={group.key} group={group} />
                  ))}
                </ul>
                {found.length === limit && <p className="border-t px-6 py-4 text-faint">Built from the {limit} most costly cases. Use a filter to see others.</p>}
              </>
            )
          }
        </Loaded>
      </Section>
    </>
  )
}
