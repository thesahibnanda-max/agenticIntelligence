import { describe, expect, test } from 'vitest'
import { changeOf, formatAgo, isAxisLabelShown, formatBytes, formatCount, formatMs, formatShare } from './format'
import { agentName, instructionsFile } from './agents'
import { describeCall, modelName, shortPath, toolName, withModelNames } from './names'
import { describeProblem, groupProblems } from './problems'
import { readSteps, stepText } from './steps'
import { rangeOf, splitRange } from './range'

describe('numbers are easy to read', () => {
  test('times', () => {
    expect([0, 999, 1000, 9940, 59_400, 61_000, 600_000, 3_600_000, 5_400_000, 200 * 3_600_000].map(formatMs)).toEqual(['0 ms', '999 ms', '1.0 s', '9.9 s', '59 s', '1 min 1 s', '10 min', '1 h', '1 h 30 min', '8 d 8 h'])
    expect(formatMs(null)).toBe('–')
  })
  test('counts, shares and sizes', () => {
    expect([0, 9999, 12_345, 4_100_000].map(formatCount)).toEqual(['0', '9,999', '12.3K', '4.1M'])
    expect([0, 0.0001, 0.5, 0.943, 1, NaN].map((share) => formatShare(share))).toEqual(['0%', '<0.1%', '50%', '94.3%', '100%', '–'])
    expect([5, 5400, 8_400_000, 2_000_000_000].map(formatBytes)).toEqual(['5 B', '5 KB', '8.4 MB', '2.00 GB'])
    expect([changeOf(5, 0), changeOf(5, 10)]).toEqual([null, -0.5])
  })
  test('how long ago', () => {
    const now = Date.parse('2026-12-27T12:00:00Z')
    expect(['2026-12-27T12:00:03Z', '2026-12-27T11:59:20Z', '2026-12-27T11:00:00Z', '2026-12-25T12:00:00Z'].map((at) => formatAgo(at, now))).toEqual(['just now', '40 seconds ago', '1 h ago', '2 d ago'])
  })
})

describe('names are easy to read', () => {
  test('models, tools and paths', () => {
    expect(['claude-opus-5-6', 'claude-haiku-4-5', 'gpt-x', undefined].map(modelName)).toEqual(['Opus 5.6', 'Haiku 4.5', 'GPT-x', 'Unknown model'])
    expect([toolName('Read'), toolName('mcp__claude_ai_Slack__send_message')]).toEqual(['Read files', 'claude ai Slack: send message'])
    expect([shortPath('/a/b/c/d.go'), shortPath('/d.go')]).toEqual(['c/d.go', '/d.go'])
  })
})

describe('time is split at round local times', () => {
  const now = Date.parse('2026-12-27T12:07:31Z')
  test.each(['1h', '6h', '24h', '7d', '30d'] as const)('%s', (name) => {
    const range = rangeOf(name, now)
    expect(range.buckets).toBeLessThanOrEqual(61)
    expect(range.buckets).toBeGreaterThanOrEqual(24)
    expect(Date.parse(range.to)).toBeGreaterThan(now)
    expect(Date.parse(range.to) - Date.parse(range.from)).toBe(range.buckets * range.bucketMs)
  })
  test('days start at local midnight', () => {
    const range = splitRange(Date.parse('2026-11-01T10:00:00Z'), now, -330)
    expect(range.bucketMs).toBe(86_400_000)
    expect(range.from).toBe('2026-10-31T18:30:00.000Z')
  })
  test('the same moment gives the same range until the next part begins', () => {
    expect(rangeOf('24h', now)).toEqual(rangeOf('24h', now + 60_000))
  })
  test('very long and empty histories', () => {
    expect(splitRange(0, now, 0).buckets).toBeLessThanOrEqual(61)
    expect(rangeOf('all', now, '2026-12-27T12:07:31Z').buckets).toBeGreaterThanOrEqual(1)
  })
})

test('every day is named once', () => {
  const starts = Array.from({ length: 20 }, (_, part) => new Date(2026, 11, 20, part * 6).toISOString())
  expect(starts.filter((_, index) => isAxisLabelShown(starts, index, 5 * 86_400_000)).map((at) => new Date(at).getHours())).toEqual([0, 0, 0, 0])
})

test('models inside sentences', () => {
  expect(withModelNames('Done by claude-haiku-5-5 and claude-opus-5-6.')).toBe('Done by Haiku 5.5 and Opus 5.6.')
})

test('calls read like sentences', () => {
  const read = (tool: string, type: string, target: string) => Object.values(describeCall({ tool, type, target })).join(' ').trim()
  expect(read('Bash', 'CLI_CALL', 'go test')).toBe('Ran go test')
  expect(read('Edit', 'FILE_WRITE', '/a/b/c/d.go')).toBe('Changed c/d.go')
  expect(read('Grep', 'DIRECTORY_READ', '')).toBe('Searched inside files')
  expect(read('Grep', 'DIRECTORY_READ', '/a/b/src/tax')).toBe('Searched inside src/tax')
  expect(read('mcp__github__get_issue', 'MCP_CALL', '')).toBe('Used github: get issue')
  expect(read('Unknown', 'NEW_TYPE', '')).toBe('Used Unknown')
})

test('problems are told in plain words', () => {
  const tell = (rule: string, subject: string, message: string) => describeProblem({ rule, subject, message, suggestion: 'Do it.', agents: ['CLAUDE_CODE'] }).title
  expect(tell('unhelpful_calls', 'Agent', '2 of 5 scored Agent calls helped little or not at all.')).toBe("Using helper agents didn't help 2 of 5 times.")
  expect(tell('repeated_reads', 'Read /Users/me/shop/src/a b.go', '1 reads returned exactly what the agent had already read.')).toBe('Your agent read src/a b.go again 1 time, although nothing in it had changed.')
  expect(tell('retry_loops', 'Bash npm test', 'The same failing call was repeated 3 times with nothing changed in between.')).toBe('npm test failed, and your agent tried the same thing again 3 times without changing anything.')
  expect(tell('recurring_failures', 'Bash npm test', 'It failed in 4 of the last 9 sessions and never worked in those 4.')).toBe('npm test failed in 4 of the last 9 sessions and never worked in them.')
  expect(tell('new_rule', 'X', 'Something by claude-opus-5-6.')).toBe('X: Something by Opus 5.6.')
})

test('the same problem is told once', () => {
  const finding = (finding_id: string, rule: string, subject: string, wasted_ms: number) => ({ finding_id, rule, subject, wasted_ms, message: '2 of 5 x', suggestion: '', project_id: '', project_name: '', event_ids: [], models: [], agents: finding_id === '3' ? ['CODEX'] : ['CLAUDE_CODE'] })
  const groups = groupProblems([finding('1', 'unhelpful_calls', 'Bash', 50), finding('2', 'repeated_reads', 'Read /a', 30), finding('3', 'repeated_reads', 'Read /b', 40), finding('4', 'recurring_failures', 'Bash x', 5), finding('5', 'recurring_failures', 'Bash y', 4)])
  expect(groups[0]?.advice).toContain('the instructions file of your agent')
  expect(groups[1]?.advice).toContain('CLAUDE.md')
  expect(groups.map(({ lostMs, findings }) => [lostMs, findings.length])).toEqual([[70, 2], [50, 1], [5, 1], [4, 1]])
})

test('agents, also ones that are not known yet', () => {
  expect(['CLAUDE_CODE', 'CODEX', 'NEW_AGENT', ''].map(agentName)).toEqual(['Claude Code', 'Codex', 'New Agent', 'Unknown agent'])
  expect([['CLAUDE_CODE'], ['CODEX'], ['CLAUDE_CODE', 'CODEX'], ['NEW_AGENT'], []].map(instructionsFile)).toEqual(['CLAUDE.md', ...Array.from({ length: 4 }, () => 'the instructions file of your agent')])
})

test('funnel steps in the address are checked', () => {
  const steps = [{ type: 'FILE_READ' }, { tool: 'Bash', target: 'go test', result: 'FAILED' as const }]
  expect(readSteps(JSON.stringify(steps))).toEqual(steps)
  for (const broken of [null, '', '{', '[]', '[{"type":"FILE_READ"}]', '[{},{}]', '[1,2]', '{"a":1}', JSON.stringify(Array.from({ length: 9 }, () => ({ tool: 'a' })))]) expect(readSteps(broken)).toBeUndefined()
  expect(steps.map(stepText)).toEqual(['Reads a file', 'Runs go test and it fails'])
  expect(stepText({ type: 'CLI_CALL', result: 'SUCCEEDED' })).toBe('Runs a command that works')
})
