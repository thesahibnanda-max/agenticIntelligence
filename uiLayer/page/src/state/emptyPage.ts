import { useEffect, useSyncExternalStore } from 'react'

let emptyParts = 0
const listeners = new Set<() => void>()

function change(by: number) {
  emptyParts += by
  for (const listener of listeners) listener()
}

export function EmptyPage() {
  useEffect(() => {
    change(1)
    return () => change(-1)
  }, [])
  return null
}

export function useIsPageEmpty(): boolean {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
    () => emptyParts > 0,
  )
}
