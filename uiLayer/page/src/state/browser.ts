import { useCallback, useState, useSyncExternalStore } from 'react'

export function useMedia(query: string): boolean {
  const subscribe = useCallback(
    (listener: () => void) => {
      const media = window.matchMedia(query)
      media.addEventListener('change', listener)
      return () => media.removeEventListener('change', listener)
    },
    [query],
  )
  return useSyncExternalStore(subscribe, () => window.matchMedia(query).matches)
}

export function useIsTabVisible(): boolean {
  return useSyncExternalStore(
    (listener) => {
      document.addEventListener('visibilitychange', listener)
      return () => document.removeEventListener('visibilitychange', listener)
    },
    () => !document.hidden,
  )
}

export function readSetting(name: string): string | null {
  try {
    return localStorage.getItem(name)
  } catch {
    return null
  }
}

export function writeSetting(name: string, value: string) {
  try {
    localStorage.setItem(name, value)
  } catch {
    return
  }
}

export function useSetting(name: string): [string | null, (value: string) => void] {
  const [value, setValue] = useState(() => readSetting(name))
  return [
    value,
    (next) => {
      writeSetting(name, next)
      setValue(next)
    },
  ]
}
