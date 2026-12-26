import { agentName } from './agents'
import type { Call, CallField, CallResult } from '../api/types'

export const resultNames: Record<CallResult, string> = { SUCCEEDED: 'Worked', FAILED: 'Failed', UNKNOWN: 'Unknown result' }

const typeNames: Record<string, string> = {
  TOOL_CALL: 'Other tools',
  FILE_READ: 'Reading files',
  FILE_WRITE: 'Changing files',
  DIRECTORY_READ: 'Looking in folders',
  DIRECTORY_WRITE: 'Changing folders',
  CLI_CALL: 'Running commands',
  MCP_CALL: 'Connected apps (MCP)',
  WEB_CALL: 'Using the web',
  SUBAGENT_CALL: 'Starting helper agents',
  SKILL_CALL: 'Using skills',
}

const toolNames: Record<string, string> = {
  Bash: 'Run commands (Bash)',
  Read: 'Read files',
  Edit: 'Edit files',
  Write: 'Write files',
  Grep: 'Search inside files (Grep)',
  Glob: 'Find files (Glob)',
  WebFetch: 'Open websites',
  WebSearch: 'Search the web',
  Agent: 'Helper agents',
  Task: 'Helper agents',
}

export function modelName(model: string | undefined): string {
  if (!model) return 'Unknown model'
  return model.replace(/^claude-/, '').replace(/-(\d+)-(\d+)$/, ' $1.$2').replace(/^gpt\b/, 'GPT').replace(/^./, (letter) => letter.toUpperCase())
}

export function withModelNames(text: string): string {
  return text.replace(/\bclaude-[a-z0-9]+(?:-[a-z0-9]+)*/g, (model) => modelName(model))
}

function appOf(tool: string): { app: string; name: string } | undefined {
  const [, app, name] = /^mcp__(.+?)__(.+)$/.exec(tool) ?? []
  return app && name ? { app: app.replaceAll('_', ' '), name: name.replaceAll('_', ' ') } : undefined
}

export function toolName(tool: string): string {
  const app = appOf(tool)
  return app ? `${app.app}: ${app.name}` : (toolNames[tool] ?? tool)
}

export function resultOf(call: { is_successful: boolean | null }): CallResult {
  return call.is_successful === null ? 'UNKNOWN' : call.is_successful ? 'SUCCEEDED' : 'FAILED'
}

export function shortPath(path: string): string {
  const parts = path.split(/[\\/]/).filter(Boolean)
  return parts.length > 2 ? parts.slice(-2).join('/') : path
}

export function describeCall({ tool, type, target }: Pick<Call, 'tool' | 'type' | 'target'>): { action: string; object: string } {
  const app = appOf(tool)
  if (app) return { action: 'Used', object: `${app.app}: ${app.name}` }
  if (tool === 'Grep') return target ? { action: 'Searched inside', object: shortPath(target) } : { action: 'Searched inside files', object: '' }
  switch (type) {
    case 'FILE_READ':
      return { action: 'Read', object: shortPath(target) || 'a file' }
    case 'FILE_WRITE':
      return { action: tool === 'Write' ? 'Wrote' : 'Changed', object: shortPath(target) || 'a file' }
    case 'DIRECTORY_READ':
      return { action: 'Looked in', object: shortPath(target) || 'a folder' }
    case 'DIRECTORY_WRITE':
      return { action: 'Changed the folder', object: shortPath(target) }
    case 'CLI_CALL':
      return { action: 'Ran', object: target || 'a command' }
    case 'WEB_CALL':
      return tool === 'WebSearch' ? { action: 'Searched the web', object: target } : { action: 'Opened', object: target || 'a website' }
    case 'SUBAGENT_CALL':
      return { action: 'Started a helper agent', object: target }
    case 'SKILL_CALL':
      return { action: 'Used the skill', object: target || tool }
  }
  return { action: 'Used', object: target ? `${tool} ${shortPath(target)}` : tool }
}

export function describeThing({ tool, type, target }: Pick<Call, 'tool' | 'type' | 'target'>): string {
  const place = target.startsWith('/') || /^[A-Za-z]:\\/.test(target) ? shortPath(target) : target
  if (tool.startsWith('mcp__')) return toolName(tool)
  if (tool === 'Grep') return place ? `Searching inside ${place}` : 'Searching inside files'
  switch (type) {
    case 'CLI_CALL':
      return target || 'Running commands'
    case 'FILE_READ':
      return place ? `Reading ${place}` : 'Reading files'
    case 'FILE_WRITE':
      return `${tool === 'Write' ? 'Writing' : 'Changing'} ${place || 'files'}`
    case 'DIRECTORY_READ':
      return place ? `Looking in ${place}` : 'Finding files'
    case 'WEB_CALL':
      return place ? `Opening ${place}` : 'Using the web'
    case 'SUBAGENT_CALL':
      return place ? `The helper agent ${place}` : 'Using helper agents'
    case 'SKILL_CALL':
      return `The skill ${place || tool}`
  }
  return place ? `${tool} ${place}` : tool
}

export function readCallName(name: string): string {
  const [, tool = name, target = ''] = /^(\S+) ?([\s\S]*)$/.exec(name) ?? []
  return describeThing({ tool, target, type: typeOf(tool) })
}

export function valueName(field: CallField, value: string, projectName: (id: string) => string): string {
  switch (field) {
    case 'project_id':
      return projectName(value)
    case 'agent':
      return agentName(value)
    case 'result':
      return resultNames[value as CallResult] ?? value
    case 'type':
      return typeNames[value] ?? value
    case 'model':
      return modelName(value)
    case 'tool':
      return toolName(value)
    case 'target':
      return value.startsWith('/') ? shortPath(value) : value
    case 'effort':
      return value.replace(/^./, (letter) => letter.toUpperCase())
  }
}

export function typeOf(tool: string): string {
  return { Bash: 'CLI_CALL', Read: 'FILE_READ', Edit: 'FILE_WRITE', Write: 'FILE_WRITE', NotebookEdit: 'FILE_WRITE', Glob: 'DIRECTORY_READ', Grep: 'DIRECTORY_READ', LS: 'DIRECTORY_READ', MultiEdit: 'FILE_WRITE', WebFetch: 'WEB_CALL', WebSearch: 'WEB_CALL', Agent: 'SUBAGENT_CALL', Task: 'SUBAGENT_CALL', Skill: 'SKILL_CALL' }[tool] ?? 'TOOL_CALL'
}
