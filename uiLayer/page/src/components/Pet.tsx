import { useIsFetching } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { useAsk } from '../api/hooks'
import type { FeatureName } from '../api/types'
import { readSetting, useIsTabVisible, useMedia, useSetting, writeSetting } from '../state/browser'
import { useIsPageEmpty } from '../state/emptyPage'
import { useHealth } from '../state/health'
import { Animal, animalKinds, sounds, type AnimalKind, type Mood } from './animals'
import { features, isReady } from './learning'

const animalWidth = 112
const pixelsPerSecond = 34
const partyMs = 7000
const readySetting = 'predictions-ready'

const chosen: AnimalKind = animalKinds[Math.floor(Math.random() * animalKinds.length)] ?? 'cat'

function between(least: number, most: number) {
  return least + Math.random() * (most - least)
}

function useNewPrediction(): string | undefined {
  const { data } = useAsk('predictions', { project_id: 'health' })
  const [title, setTitle] = useState<string>()
  useEffect(() => {
    if (!data) return
    const ready = features.filter(({ name }) => isReady(name, data)).map(({ name }) => name)
    const before = readSetting(readySetting)
    writeSetting(readySetting, ready.join(' '))
    if (before === null) return
    const known = before.split(' ') as FeatureName[]
    const fresh = features.find(({ name }) => ready.includes(name) && !known.includes(name))
    if (fresh) setTitle(fresh.title)
  }, [data])
  useEffect(() => {
    if (!title) return
    const timer = setTimeout(() => setTitle(undefined), partyMs)
    return () => clearTimeout(timer)
  }, [title])
  return title
}

function useIsLoadingLong(): boolean {
  const isLoading = useIsFetching({ predicate: ({ state }) => state.data === undefined && state.error === null }) > 0
  const [isLong, setIsLong] = useState(false)
  useEffect(() => {
    if (!isLoading) {
      setIsLong(false)
      return
    }
    const timer = setTimeout(() => setIsLong(true), 500)
    return () => clearTimeout(timer)
  }, [isLoading])
  return isLong
}

function Stage({ kind }: { kind: AnimalKind }) {
  const stage = useRef<HTMLDivElement>(null)
  const animal = useRef<HTMLButtonElement>(null)
  const isStill = useMedia('(prefers-reduced-motion: reduce)')
  const isVisible = useIsTabVisible()
  const isEmpty = useIsPageEmpty()
  const isLoading = useIsLoadingLong()
  const { overall } = useHealth()
  const newPrediction = useNewPrediction()
  const [own, setOwn] = useState<Mood>('idle')
  const [walk, setWalk] = useState({ x: 0, seconds: 0, isLeft: false })
  const [look, setLook] = useState({ x: 0, y: 0 })
  const [says, setSays] = useState('')

  const told: Mood | undefined = newPrediction ? 'party' : overall === 'broken' ? 'confused' : isLoading ? 'dig' : isEmpty ? 'sleep' : undefined
  const mood = says ? 'cool' : (told ?? own)
  const isFree = !told && !says && isVisible && !isStill

  useEffect(() => {
    if (!says) return
    const timer = setTimeout(() => setSays(''), 2600)
    return () => clearTimeout(timer)
  }, [says])

  useEffect(() => {
    if (!isFree) {
      setOwn('idle')
      return
    }
    let timer: ReturnType<typeof setTimeout>
    const next = () => {
      const room = Math.max(0, (stage.current?.clientWidth ?? 0) - animalWidth)
      const roll = Math.random()
      if (roll < 0.5 && room > 20) {
        setWalk((current) => {
          const x = Math.round(between(0, room))
          const seconds = Math.abs(x - current.x) / pixelsPerSecond
          clearTimeout(timer)
          timer = setTimeout(rest, seconds * 1000 + 50)
          return { x, seconds, isLeft: x < current.x }
        })
        setOwn('walk')
        return
      }
      setOwn(roll < 0.62 ? 'sleep' : 'idle')
      timer = setTimeout(next, roll < 0.62 ? between(9000, 16_000) : between(3000, 7000))
    }
    const rest = () => {
      setOwn('idle')
      timer = setTimeout(next, between(2500, 6000))
    }
    timer = setTimeout(next, between(800, 2500))
    return () => clearTimeout(timer)
  }, [isFree])

  useEffect(() => {
    if (isStill || !isVisible) return
    let frame = 0
    const watch = (event: PointerEvent) => {
      if (frame) return
      frame = requestAnimationFrame(() => {
        frame = 0
        const box = animal.current?.getBoundingClientRect()
        if (!box) return
        const step = (distance: number) => Math.round(Math.max(-1, Math.min(1, distance / 260)) * 4) / 4
        const next = { x: step(event.clientX - box.x - box.width / 2), y: step(event.clientY - box.y - box.height / 2) }
        setLook((current) => (current.x === next.x && current.y === next.y ? current : next))
      })
    }
    window.addEventListener('pointermove', watch, { passive: true })
    return () => {
      window.removeEventListener('pointermove', watch)
      cancelAnimationFrame(frame)
    }
  }, [isStill, isVisible])

  const isWalking = mood === 'walk'
  const bubble = newPrediction ? `${newPrediction}: ready!` : says || (mood === 'confused' ? 'Hm?' : mood === 'sleep' ? 'z z z' : mood === 'dig' ? 'One moment…' : '')
  return (
    <div ref={stage} data-testid="stage" className="relative h-32 overflow-hidden">
      <div aria-hidden className="absolute inset-x-0 bottom-0 h-7 border-t border-neon/80 bg-gradient-to-b from-neon/25 to-transparent" />
      {bubble && (
        <p className="small absolute top-0 max-w-full truncate rounded-md bg-raised px-2 text-ink" style={{ left: bubble.length > 12 ? 0 : walk.x + 24 }}>
          {bubble}
        </p>
      )}
      <button
        ref={animal}
        type="button"
        aria-label={`Say hello to the ${kind}`}
        onClick={() => setSays(sounds[kind])}
        className="absolute bottom-3 left-0 h-[86px] rounded-lg"
        style={{ width: animalWidth, transform: `translateX(${walk.x}px)`, transition: isWalking ? `transform ${walk.seconds}s linear` : 'none' }}
      >
        <span className="block h-full" style={{ transform: walk.isLeft ? 'scaleX(-1)' : undefined }}>
          <Animal kind={kind} mood={mood} look={walk.isLeft ? { x: -look.x, y: look.y } : look} />
        </span>
      </button>
    </div>
  )
}

export function Pet() {
  const [setting, setSetting] = useSetting('animal')
  const isOff = setting === 'off'
  return (
    <section aria-label="A little company">
      {!isOff && <Stage kind={chosen} />}
      <button type="button" onClick={() => setSetting(isOff ? 'on' : 'off')} className="small min-h-9 px-3 text-faint hover:text-ink hover:underline">
        {isOff ? 'Bring an animal' : `Send the ${chosen} home`}
      </button>
    </section>
  )
}
