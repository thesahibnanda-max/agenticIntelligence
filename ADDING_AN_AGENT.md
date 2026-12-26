# Adding an AI agent

Everything after recording is the same for every agent. A new agent needs one adapter that speaks our common format, and one line in each list below.

## Steps

1. **hookRegistration** does the real work.
   - Add a file in `package/agent/` with a type that implements `Agent`. It finds the agent, registers its hooks and turns them into calls to externalFacingServer.
   - Give it a short `ID()` such as `codex`. The registered hook command is `hook codex`.
   - Add its constructor to `NewAgents()` in `package/agent/agent.go`.
2. **externalFacingServer:** add its name, such as `CODEX`, to `package/enums/enums.go`. Other names are refused.
3. **preRequisites:** add a `Requirement` that checks its version, and add it to the list in `package/app/app.go`. One usable agent is enough for users.
4. **uiLayer** (optional): add its name and instructions file to `page/src/lib/agents.ts`. Without this, `NEW_AGENT` is shown as "New Agent" with neutral tips.

analysisWing and intelligenceWing need no change.

## The common format

Agents name their tools differently. The adapter must translate them to these names and input fields, because everything else relies on them.

| The tool | Name to send | Input fields |
|---|---|---|
| Runs a command | `Bash` | `command` |
| Reads a file | `Read` | `file_path` |
| Changes a file | `Edit` | `file_path` |
| Writes a whole file | `Write` | `file_path` |
| Finds files | `Glob` | `path`, `pattern` |
| Searches inside files | `Grep` | `path`, `pattern` |
| Opens a website | `WebFetch` | `url` |
| Searches the web | `WebSearch` | `query` |
| Starts another agent | `Agent` | `subagent_type`, `description` |
| Uses a skill | `Skill` | `skill` |
| Uses an MCP server | `mcp__server__tool` | anything |
| Anything else | its own name | anything |

## Good to know

- Predictions are learned per project, not per agent. Two agents in one project are learned from together.
- The hooks must never touch the agent's other settings, and never stop the agent when something fails.
