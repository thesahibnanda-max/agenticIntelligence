interface AgentLooks {
  name: string
  instructionsFile: string
}

const agents: Record<string, AgentLooks> = {
  CLAUDE_CODE: { name: 'Claude Code', instructionsFile: 'CLAUDE.md' },
}

export function agentName(agent: string): string {
  return agents[agent]?.name ?? (agent.toLowerCase().replace(/[_-]+/g, ' ').trim().replace(/\b[a-z]/g, (letter) => letter.toUpperCase()) || 'Unknown agent')
}

export function instructionsFile(names: readonly string[]): string {
  const files = new Set(names.map((name) => agents[name]?.instructionsFile))
  const [file] = files
  return files.size === 1 && file ? file : 'the instructions file of your agent'
}
