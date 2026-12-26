package externalFacingServerClient

import "github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"

type SessionRequest struct {
	SessionID    string `json:"session_id"`
	Directory    string `json:"directory,omitempty"`
	GitRemoteURL string `json:"git_remote_url,omitempty"`
}

type SessionStartResponse struct {
	SystemDirective string                 `json:"system_directive"`
	CurlCommands    map[string]CurlCommand `json:"curl_commands"`
}

type CurlCommand struct {
	SampleCurl      string        `json:"sample_curl"`
	SampleResponses utils.RawJSON `json:"sample_responses,omitempty"`
	Description     string        `json:"description"`
}

type UserPromptSubmitResponse struct {
	ProjectDirective  string    `json:"project_directive"`
	SuggestedProjects []Project `json:"suggested_projects"`
	OtherProjects     []Project `json:"other_projects"`
}

type Project struct {
	Name                    string   `json:"name"`
	Description             string   `json:"description"`
	DirectoriesOfInterest   []string `json:"directories_of_interest"`
	GitRemoteURLsOfInterest []string `json:"git_remote_urls_of_interest"`
}

type PreToolUseRequest struct {
	SessionID  string        `json:"session_id"`
	Agent      string        `json:"agent"`
	Directory  string        `json:"directory"`
	AgentID    string        `json:"agent_id,omitempty"`
	TurnID     string        `json:"turn_id,omitempty"`
	Model      string        `json:"model,omitempty"`
	Effort     string        `json:"effort,omitempty"`
	ToolName   string        `json:"tool_name"`
	ToolCallID string        `json:"tool_call_id"`
	Input      utils.RawJSON `json:"input"`
}

type PostToolUseRequest struct {
	PreToolUseRequest
	Output       utils.RawJSON `json:"output"`
	TimeTakenMs  *uint64       `json:"time_taken_ms"`
	IsSuccessful bool          `json:"is_successful"`
}

type ToolUseResponse struct {
	EventID string `json:"event_id"`
}

type StopRequest struct {
	SessionID      string `json:"session_id"`
	AgentID        string `json:"agent_id,omitempty"`
	StopHookActive bool   `json:"stop_hook_active"`
}

type StopResponse struct {
	EventDirective string        `json:"event_directive"`
	EventsToScore  utils.RawJSON `json:"events_to_score"`
}

type ModelUsageRequest struct {
	SessionID string        `json:"session_id"`
	Agent     string        `json:"agent"`
	Directory string        `json:"directory"`
	Answers   []ModelAnswer `json:"answers"`
}

type ModelAnswer struct {
	AnswerID         string `json:"answer_id"`
	AgentID          string `json:"agent_id,omitempty"`
	TurnID           string `json:"turn_id,omitempty"`
	Model            string `json:"model"`
	Effort           string `json:"effort,omitempty"`
	InputTokens      uint64 `json:"input_tokens"`
	OutputTokens     uint64 `json:"output_tokens"`
	CacheReadTokens  uint64 `json:"cache_read_tokens"`
	CacheWriteTokens uint64 `json:"cache_write_tokens"`
	AnsweredAt       string `json:"answered_at"`
}

type ModelUsageResponse struct {
	NewAnswers uint `json:"new_answers"`
}

type SessionEndRequest struct {
	SessionID string `json:"session_id"`
}

type SessionEndResponse struct {
	RejectedScores []string `json:"rejected_scores"`
}

type errorResponse struct {
	Error string `json:"error"`
}
