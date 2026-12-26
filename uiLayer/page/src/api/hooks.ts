import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { createContext, useContext } from 'react'
import { ask } from './client'
import type { Endpoints } from './types'

export const RefreshContext = createContext(5000)

interface Options {
  isEnabled?: boolean
  isLive?: boolean
}

export function useAsk<Name extends keyof Endpoints>(name: Name, body: Endpoints[Name][0], { isEnabled = true, isLive = true }: Options = {}) {
  const refreshMs = useContext(RefreshContext)
  return useQuery<Endpoints[Name][1]>({
    queryKey: [name, body],
    queryFn: ({ signal }) => ask(name, body, signal),
    enabled: isEnabled,
    refetchInterval: isLive ? refreshMs : false,
    placeholderData: keepPreviousData,
  })
}

export function useProjectNames() {
  const { data } = useAsk('projects', {})
  return (id: string | null | undefined) => data?.projects.find((project) => project.id === id)?.name ?? (id ? 'unknown project' : 'no project yet')
}
