import { CircleAlert, CircleCheck, LoaderCircle } from 'lucide-react'
import { PageTitle } from '../components/Shell'
import { useHealth } from '../state/health'

const looks = {
  working: { Icon: CircleCheck, color: 'text-good', word: 'Working' },
  broken: { Icon: CircleAlert, color: 'text-bad', word: 'Not working' },
  checking: { Icon: LoaderCircle, color: 'text-faint', word: 'Checking' },
} as const

export function System() {
  const { parts, broken, overall } = useHealth()
  const { Icon, color } = looks[overall]
  return (
    <>
      <PageTitle title="System" />
      <section role="status" className="card mb-5 flex items-start gap-5 p-6 sm:p-8">
        <Icon size={48} strokeWidth={1.9} aria-hidden className={`shrink-0 ${color}`} />
        <div>
          <h2 className="text-2xl">{overall === 'working' ? 'Everything is running great' : overall === 'broken' ? 'Something is wrong' : 'Checking…'}</h2>
          <p className="mt-1 text-lg text-soft">
            {overall === 'working'
              ? 'Your calls are saved, counted and learned from.'
              : overall === 'broken'
                ? `${broken === parts.length ? 'Nothing is' : broken === 1 ? 'One part isn’t' : `${broken} parts aren’t`} working right now. Restart agenticIntelligence. This page notices by itself when it works again.`
                : 'This takes a moment.'}
          </p>
        </div>
      </section>
      <ul className="card divide-y">
        {parts.map(({ name, job, effect, state }) => {
          const { Icon: PartIcon, color: partColor, word } = looks[state]
          return (
            <li key={name} className="flex flex-wrap items-start justify-between gap-x-6 gap-y-1 px-5 py-5 sm:px-6">
              <div className="min-w-0">
                <h3 className="text-lg">{name}</h3>
                <p className="text-soft">{job}</p>
                {state === 'broken' && <p>{effect}</p>}
              </div>
              <span className={`inline-flex items-center gap-2 font-semibold ${partColor}`}>
                <PartIcon size={21} aria-hidden />
                {word}
              </span>
            </li>
          )
        })}
      </ul>
    </>
  )
}
