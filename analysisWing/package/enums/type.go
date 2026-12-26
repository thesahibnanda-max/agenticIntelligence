package enums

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

func (t Type) IsCall() bool {
	switch t {
	case ModelResponseType, UserPromptType, SessionStartType, SessionEndType, UnknownType:
		return false
	}
	return true
}
