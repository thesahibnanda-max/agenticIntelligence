package enums

import "strings"

type Type string

const (
	ToolCallType       Type = "TOOL_CALL"
	FileReadType       Type = "FILE_READ"
	FileWriteType      Type = "FILE_WRITE"
	DirectoryReadType  Type = "DIRECTORY_READ"
	DirectoryWriteType Type = "DIRECTORY_WRITE"
	CLICallType        Type = "CLI_CALL"
	MCPCallType        Type = "MCP_CALL"
	WebCallType        Type = "WEB_CALL"
	SubagentCallType   Type = "SUBAGENT_CALL"
	SkillCallType      Type = "SKILL_CALL"
	ModelResponseType  Type = "MODEL_RESPONSE"
	UserPromptType     Type = "USER_PROMPT"
	SessionStartType   Type = "SESSION_START"
	SessionEndType     Type = "SESSION_END"
	UnknownType        Type = "UNKNOWN"
)

func (t Type) IsValid() bool {
	switch t {
	case ToolCallType, FileReadType, FileWriteType, DirectoryReadType, DirectoryWriteType, CLICallType, MCPCallType, WebCallType, SubagentCallType, SkillCallType, ModelResponseType, UserPromptType, SessionStartType, SessionEndType, UnknownType:
		return true
	}
	return false
}

func TypeOfTool(toolName string) Type {
	switch toolName {
	case "Read":
		return FileReadType
	case "Edit", "MultiEdit", "Write", "NotebookEdit":
		return FileWriteType
	case "Glob", "Grep", "LS":
		return DirectoryReadType
	case "Bash":
		return CLICallType
	case "WebFetch", "WebSearch":
		return WebCallType
	case "Agent", "Task":
		return SubagentCallType
	case "Skill":
		return SkillCallType
	}
	if strings.HasPrefix(toolName, "mcp__") {
		return MCPCallType
	}
	return ToolCallType
}
