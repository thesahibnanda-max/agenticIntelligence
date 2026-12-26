import type { Finding } from '../api/types'
import { count } from './format'
import { instructionsFile } from './agents'
import { readCallName, shortPath, withModelNames } from './names'

export interface PlainProblem {
  title: string
  advice: string
}

export function describeProblem({ rule, subject, message, suggestion, agents }: Pick<Finding, 'rule' | 'subject' | 'message' | 'suggestion' | 'agents'>): PlainProblem {
  const file = instructionsFile(agents)
  const [first, second] = [...message.matchAll(/\d+/g)].map(([number]) => Number(number))
  const thing = readCallName(subject)
  if (rule === 'unhelpful_calls' && first !== undefined && second !== undefined) {
    return { title: `${thing} didn't help ${first} of ${count(second, 'time')}.`, advice: `Look at what your agent was trying to find, and write the answer in ${file}. Then it knows next time.` }
  }
  if (rule === 'repeated_reads' && first !== undefined) {
    return { title: `Your agent read ${shortPath(subject.replace(/^\S+ /, ''))} again ${count(first, 'time')}, although nothing in it had changed.`, advice: `Write in ${file} that it should not read a file again unless the file has changed.` }
  }
  if (rule === 'retry_loops' && first !== undefined) {
    return { title: `${thing} failed, and your agent tried the same thing again ${count(first, 'time')} without changing anything.`, advice: `Write in ${file} that it should read the error and change something before trying again.` }
  }
  if (rule === 'recurring_failures' && first !== undefined && second !== undefined) {
    return { title: `${thing} failed in ${first} of the last ${count(second, 'session')} and never worked in them.`, advice: `Write the right way to do this in ${file}, so your agent stops guessing.` }
  }
  if (rule === 'equal_model') return { title: `${withModelNames(subject)}: both did equally well.`, advice: 'Use the cheaper one for this kind of work.' }
  return { title: withModelNames(`${subject}: ${message}`), advice: withModelNames(suggestion) }
}

export interface ProblemGroup {
  key: string
  title: string
  advice: string
  lostMs: number
  findings: Finding[]
}

function groupTitle({ rule, subject }: Finding): string | undefined {
  switch (rule) {
    case 'unhelpful_calls':
      return `${readCallName(subject)} often doesn't help`
    case 'repeated_reads':
      return "Reading files again that haven't changed"
    case 'retry_loops':
      return 'Trying the same failing thing again and again'
  }
}

export function groupProblems(findings: readonly Finding[]): ProblemGroup[] {
  const groups = new Map<string, ProblemGroup>()
  for (const finding of findings) {
    const shared = groupTitle(finding)
    const key = shared ?? finding.finding_id
    const group = groups.get(key) ?? { key, title: shared ?? describeProblem(finding).title, advice: '', lostMs: 0, findings: [] }
    group.lostMs += finding.wasted_ms
    group.findings.push(finding)
    group.advice = describeProblem({ ...finding, agents: [...new Set(group.findings.flatMap(({ agents }) => agents))] }).advice
    groups.set(key, group)
  }
  return [...groups.values()].toSorted((a, b) => b.lostMs - a.lostMs)
}
