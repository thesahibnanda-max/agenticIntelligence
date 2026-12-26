import { Activity, Bot, Filter, House, Lightbulb, ListChecks, Menu, MessagesSquare, Route, Sparkles, Wrench, X } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'
import { NavLink, Outlet, useLocation } from 'react-router'
import { useMedia } from '../state/browser'
import { NightCity } from './NightCity'
import { Pet } from './Pet'
import { useFilters } from '../state/filters'
import { useHealth } from '../state/health'

export const pages = [
  { path: '/', name: 'Home', Icon: House },
  { path: '/sessions', name: 'Sessions', Icon: MessagesSquare },
  { path: '/calls', name: 'All calls', Icon: ListChecks },
  { path: '/problems', name: 'Problems', Icon: Lightbulb },
  { path: '/funnels', name: 'Funnels', Icon: Filter },
  { path: '/flows', name: 'Flows', Icon: Route },
  { path: '/tools', name: 'Tools', Icon: Wrench },
  { path: '/models', name: 'Agents and models', Icon: Bot },
  { path: '/intelligence', name: 'Intelligence', Icon: Sparkles },
  { path: '/system', name: 'System', Icon: Activity },
] as const

function HealthLine() {
  const { overall } = useHealth()
  if (overall === 'checking') return null
  return (
    <p className="flex items-center gap-2.5 px-3 pt-2 pb-2 text-soft">
      <span aria-hidden className={`size-2.5 shrink-0 rounded-full ${overall === 'working' ? 'bg-good' : 'bg-bad'}`} />
      {overall === 'working' ? 'Running great' : 'Something is wrong'}
    </p>
  )
}

export function Shell() {
  const { linkTo } = useFilters()
  const { pathname } = useLocation()
  const isPetInMenu = useMedia('(min-width: 64rem) and (min-height: 820px)')
  const [isMenuOpen, setIsMenuOpen] = useState(false)
  const page = pages.find(({ path }) => (path === '/' ? pathname === '/' : pathname.startsWith(path)))
  useEffect(() => {
    document.title = page ? `${page.name} · agenticIntelligence` : 'agenticIntelligence'
    window.scrollTo(0, 0)
    setIsMenuOpen(false)
  }, [page, pathname])
  return (
    <div className="lg:pl-64">
      <a href="#content" className="button sr-only z-50 focus:not-sr-only focus:fixed focus:top-2 focus:left-2">
        Skip to content
      </a>
      <div className="sticky top-0 z-30 flex items-center gap-3 border-b bg-panel px-4 py-2.5 lg:hidden">
        <button type="button" aria-expanded={isMenuOpen} aria-label={isMenuOpen ? 'Close the menu' : 'Open the menu'} onClick={() => setIsMenuOpen(!isMenuOpen)} className="button px-2.5">
          {isMenuOpen ? <X size={22} aria-hidden /> : <Menu size={22} aria-hidden />}
        </button>
        <span className="text-lg font-semibold">{page?.name ?? 'agenticIntelligence'}</span>
      </div>
      <nav aria-label="Pages" className={`${isMenuOpen ? 'flex' : 'hidden'} fixed inset-x-0 top-16 bottom-0 z-30 flex-col overflow-y-auto bg-panel p-3 lg:inset-y-0 lg:right-auto lg:left-0 lg:flex lg:w-64 lg:border-r`}>
        <span className="mb-5 hidden items-center gap-3 px-3 pt-3 lg:flex">
          <img src="/icon.svg" alt="" className="size-9" />
          <span className="font-head text-[1.12rem]">agenticIntelligence</span>
        </span>
        <ul className="grid gap-1">
          {pages.map(({ path, name, Icon }) => (
            <li key={path}>
              <NavLink to={linkTo(path)} end={path === '/'} className={({ isActive }) => `flex min-h-11 items-center gap-3 rounded-lg px-3 ${isActive ? 'bg-gradient-to-r from-neon/35 to-neon/5 font-semibold text-ink shadow-[inset_3px_0_0_var(--color-neon)]' : 'text-soft hover:bg-raised hover:text-ink'}`}>
                <Icon size={21} strokeWidth={1.9} aria-hidden />
                {name}
              </NavLink>
            </li>
          ))}
        </ul>
        <div className="mt-auto pt-4">
          {isPetInMenu && <Pet />}
          <HealthLine />
        </div>
      </nav>
      <main id="content" className="mx-auto max-w-[84rem] px-4 pt-6 pb-16 sm:px-8 lg:pt-9">
        <Outlet />
        {!isPetInMenu && (
          <div className="mt-10">
            <Pet />
          </div>
        )}
      </main>
    </div>
  )
}

export function PageTitle({ title, children, isName = true }: { title: string; children?: ReactNode; isName?: boolean }) {
  return (
    <header className="relative mb-6 flex min-h-44 flex-col justify-center overflow-hidden rounded-2xl border border-[#5a2a78] bg-gradient-to-b from-[#160a2c] via-[#3a1058] to-[#8a1c63] px-5 py-6 sm:px-8">
      <NightCity />
      <div className="relative max-w-3xl">
        <h1 className={isName ? 'sunset-text w-fit pr-4 font-script text-[2.9rem] leading-[1.15] font-normal tracking-normal drop-shadow-[0_0_18px_rgb(255_46_147/0.55)] sm:text-[3.7rem]' : 'text-3xl break-words'}>{title}</h1>
        {children && <p className="mt-1 max-w-xl text-lg text-ink [text-shadow:0_1px_10px_#160a2c,0_0_3px_#160a2c]">{children}</p>}
      </div>
    </header>
  )
}
