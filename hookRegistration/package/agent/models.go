package agent

import "github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"

const (
	sessionStartEvent       = "SessionStart"
	userPromptSubmitEvent   = "UserPromptSubmit"
	preToolUseEvent         = "PreToolUse"
	postToolUseEvent        = "PostToolUse"
	postToolUseFailureEvent = "PostToolUseFailure"
	stopEvent               = "Stop"
	subagentStopEvent       = "SubagentStop"
	sessionEndEvent         = "SessionEnd"
)

type hookInput struct {
	HookEventName  string        `json:"hook_event_name"`
	SessionID      string        `json:"session_id"`
	PromptID       string        `json:"prompt_id"`
	TranscriptPath string        `json:"transcript_path"`
	Directory      string        `json:"cwd"`
	AgentID        string        `json:"agent_id"`
	AgentType      string        `json:"agent_type"`
	Model          string        `json:"model"`
	Effort         effortLevel   `json:"effort"`
	ToolName       string        `json:"tool_name"`
	ToolUseID      string        `json:"tool_use_id"`
	ToolInput      utils.RawJSON `json:"tool_input"`
	ToolResponse   utils.RawJSON `json:"tool_response"`
	Error          utils.RawJSON `json:"error"`
	DurationMs     *float64      `json:"duration_ms"`
	StopHookActive bool          `json:"stop_hook_active"`
}

type effortLevel string

func (e *effortLevel) UnmarshalJSON(data []byte) error {
	if text, err := utils.FromStringOrByteArrayToObject[string](data); err == nil {
		*e = effortLevel(text)
		return nil
	}
	if object, err := utils.FromStringOrByteArrayToObject[struct {
		Level string `json:"level"`
	}](data); err == nil {
		*e = effortLevel(object.Level)
	}
	return nil
}

type toolInput struct {
	FilePath string `json:"file_path"`
	Command  string `json:"command"`
}

type hookOutput struct {
	Decision           string              `json:"decision,omitempty"`
	Reason             string              `json:"reason,omitempty"`
	HookSpecificOutput *hookSpecificOutput `json:"hookSpecificOutput,omitempty"`
}

type hookSpecificOutput struct {
	HookEventName            string `json:"hookEventName"`
	AdditionalContext        string `json:"additionalContext,omitempty"`
	PermissionDecision       string `json:"permissionDecision,omitempty"`
	PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
}
