import type { Endpoints } from './types'

interface Config {
  refresh_ms: number
  endpoints: Record<string, string>
}

export class RequestError extends Error {
  readonly status: number

  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }

  get isStopped() {
    return this.status === 0 || this.status === 503
  }
}

export async function post<Response>(path: string, body: unknown, signal?: AbortSignal): Promise<Response> {
  let answer: globalThis.Response
  try {
    answer = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), signal })
  } catch (error) {
    if (signal?.aborted) throw error
    throw new RequestError('This website is not running', 0)
  }
  const content = (await answer.json().catch(() => null)) as { error?: string } | null
  if (!answer.ok || content === null) {
    throw new RequestError(content?.error ?? `The server answered with status ${answer.status}`, answer.status)
  }
  return content as Response
}

let config: Promise<Config> | undefined

export function loadConfig(): Promise<Config> {
  config ??= post<Config>('/ui/get-config', {}).catch((error: unknown) => {
    config = undefined
    throw error
  })
  return config
}

export async function ask<Name extends keyof Endpoints>(name: Name, body: Endpoints[Name][0], signal?: AbortSignal): Promise<Endpoints[Name][1]> {
  const { endpoints } = await loadConfig()
  return post<Endpoints[Name][1]>(`/api${endpoints[name]}`, body, signal)
}
