import type { CallResult, FunnelScope, FunnelStep } from '../api/types'
import { describeThing, toolName, typeOf } from './names'

const typeSteps: Record<string, string> = {
  FILE_READ: 'Reads a file',
  FILE_WRITE: 'Changes a file',
  DIRECTORY_READ: 'Searches files or folders',
  CLI_CALL: 'Runs a command',
  WEB_CALL: 'Uses the web',
  MCP_CALL: 'Uses a connected app',
  SUBAGENT_CALL: 'Starts a helper agent',
  SKILL_CALL: 'Uses a skill',
}

export const commonTypes = Object.keys(typeSteps)

const endings: Record<CallResult, string> = { SUCCEEDED: ' that works', FAILED: ' that fails', UNKNOWN: ' without a result' }
const commandEndings: Record<CallResult, string> = { SUCCEEDED: ' and it works', FAILED: ' and it fails', UNKNOWN: ' without a result' }

export function stepName({ tool, target, type }: FunnelStep): string {
  if (type) return typeSteps[type] ?? type
  if (tool && target) return typeOf(tool) === 'CLI_CALL' ? `Runs ${target}` : describeThing({ tool, target, type: typeOf(tool) })
  return tool ? toolName(tool) : 'Any step'
}

export function stepText(step: FunnelStep): string {
  return stepName(step) + (step.result ? (step.type ? endings : commandEndings)[step.result] : '')
}

export interface FunnelSettings {
  scope: FunnelScope
  steps: FunnelStep[]
}

export const examples: readonly (FunnelSettings & { question: string })[] = [
  { question: 'Does it check its changes?', scope: 'TASK', steps: [{ type: 'FILE_READ' }, { type: 'FILE_WRITE' }, { type: 'CLI_CALL', result: 'SUCCEEDED' }] },
  { question: 'Does it recover when a command fails?', scope: 'TASK', steps: [{ type: 'CLI_CALL', result: 'FAILED' }, { type: 'FILE_WRITE' }, { type: 'CLI_CALL', result: 'SUCCEEDED' }] },
  { question: 'Does it look around before it changes something?', scope: 'TASK', steps: [{ type: 'DIRECTORY_READ' }, { type: 'FILE_READ' }, { type: 'FILE_WRITE' }] },
]

export const minSteps = 2
export const maxSteps = 8

export function readSteps(text: string | null): FunnelStep[] | undefined {
  if (!text) return undefined
  try {
    const value: unknown = JSON.parse(text)
    if (!Array.isArray(value) || value.length < minSteps || value.length > maxSteps) return undefined
    const steps = value.map((item: unknown): FunnelStep => {
      const step: FunnelStep = {}
      if (typeof item !== 'object' || item === null) return step
      for (const field of ['tool', 'target', 'type'] as const) {
        const found = (item as Record<string, unknown>)[field]
        if (typeof found === 'string' && found) step[field] = found
      }
      const result = (item as Record<string, unknown>)['result']
      if (result === 'SUCCEEDED' || result === 'FAILED' || result === 'UNKNOWN') step.result = result
      return step
    })
    return steps.every((step) => Object.keys(step).length > 0) ? steps : undefined
  } catch {
    return undefined
  }
}
