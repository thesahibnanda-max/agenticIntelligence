package dto

import "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"

type AcceptEventRequest struct {
	SessionID                string                 `json:"session_id"`
	ParentSessionID          string                 `json:"parent_session_id,omitempty"`
	Agent                    enums.Agent            `json:"agent"`
	ProjectID                string                 `json:"project_id"`
	WorkingDirectory         string                 `json:"working_directory"`
	AgentID                  string                 `json:"agent_id,omitempty"`
	TurnID                   string                 `json:"turn_id,omitempty"`
	Type                     enums.Type             `json:"type"`
	ToolName                 string                 `json:"tool_name,omitempty"`
	ToolCallID               string                 `json:"tool_call_id,omitempty"`
	Input                    map[string]interface{} `json:"input"`
	Output                   interface{}            `json:"output"`
	TimeTakenMs              uint64                 `json:"time_taken_ms"`
	IsSuccessful             *bool                  `json:"is_successful"`
	Remarks                  string                 `json:"remarks"`
	UsefulnessPercentage     *uint                  `json:"usefulness_percentage"`
	WhatWasTheGoalOfToolCall string                 `json:"what_was_the_goal_of_tool_call"`
	Model                    string                 `json:"model,omitempty"`
	InputTokens              uint64                 `json:"input_tokens"`
	OutputTokens             uint64                 `json:"output_tokens"`
	CacheReadTokens          uint64                 `json:"cache_read_tokens"`
	CacheWriteTokens         uint64                 `json:"cache_write_tokens"`
	CostUSD                  float64                `json:"cost_usd"`
	StartedAt                string                 `json:"started_at"`
}

type AcceptEventResponse struct {
	EventID string `json:"event_id"`
}

type RegisterProjectRequest struct {
	Name                    string   `json:"name"`
	Description             string   `json:"description"`
	DirectoriesOfInterest   []string `json:"directories_of_interest"`
	GitRemoteURLsOfInterest []string `json:"git_remote_urls_of_interest"`
}

type UpdateProjectRequest struct {
	ID                      string   `json:"id"`
	Description             string   `json:"description,omitempty"`
	DirectoriesOfInterest   []string `json:"directories_of_interest,omitempty"`
	GitRemoteURLsOfInterest []string `json:"git_remote_urls_of_interest,omitempty"`
}

type ListProjectsResponse struct {
	Projects               []ProjectResponse `json:"projects"`
	DirectiveForTheAIAgent string            `json:"directive_for_the_ai_agent"`
}

type DirectivesResponse struct {
	DirectiveForTheAIAgent string `json:"directive_for_the_ai_agent"`
}

type ProjectResponse struct {
	ID                      string   `json:"id"`
	Name                    string   `json:"name"`
	Description             string   `json:"description"`
	DirectoriesOfInterest   []string `json:"directories_of_interest"`
	GitRemoteURLsOfInterest []string `json:"git_remote_urls_of_interest"`
	CreatedAt               string   `json:"created_at"`
	UpdatedAt               string   `json:"updated_at"`
}

/*
ABOVE IS OLDER, WE CAN REMOVE IT AFTER WE MAKE NEW STRCUTS (THEY ARE ABOVE FROM REFERENCE)
*/

type CurlCommand struct {
	SampleCurl      string       `json:"sample_curl"`
	SampleResponses map[uint]any `json:"sample_responses"`
	Description     string       `json:"description"`
}

type SessionStartHookRequest struct {
	SessionID       string `json:"session_id"`
	ParentSessionID string `json:"parent_session_id,omitempty"`
	Directory       string `json:"directory,omitempty"`
	GitRemoteURL    string `json:"git_remote_url,omitempty"`
}

type SessionStartHookResponse struct {
	SystemDirective string                 `json:"system_directive"`
	CurlCommands    map[string]CurlCommand `json:"curl_commands"`
}

type UserPromptSubmitHookRequest struct {
	SessionID       string `json:"session_id"`
	ParentSessionID string `json:"parent_session_id,omitempty"`
	Directory       string `json:"directory,omitempty"`
	GitRemoteURL    string `json:"git_remote_url,omitempty"`
}

type UserPromptSubmitHookResponse struct {
	ProjectDirective  string            `json:"project_directive"`
	SuggestedProjects []ProjectResponse `json:"suggested_projects"`
	OtherProjects     []ProjectResponse `json:"other_projects"`
}

type PreToolUseHookRequest struct {
	SessionID       string                 `json:"session_id"`
	ParentSessionID string                 `json:"parent_session_id,omitempty"`
	Agent           enums.Agent            `json:"agent"`
	Directory       string                 `json:"directory"`
	AgentID         string                 `json:"agent_id,omitempty"`
	TurnID          string                 `json:"turn_id,omitempty"`
	Model           string                 `json:"model,omitempty"`
	Effort          string                 `json:"effort,omitempty"`
	ToolName        string                 `json:"tool_name"`
	ToolCallID      string                 `json:"tool_call_id"`
	Input           map[string]interface{} `json:"input"`
}

type PreToolUseHookResponse struct {
	EventID string `json:"event_id"`
}

type PostToolUseHookRequest struct {
	PreToolUseHookRequest
	Output         interface{} `json:"output"`
	TimeTakenMs    *uint64     `json:"time_taken_ms"`
	IsSuccessful   *bool       `json:"is_successful"`
	InitialRemarks string      `json:"initial_remarks"`
}

type PostToolUseHookResponse struct {
	EventID string `json:"event_id"`
}

type StopHookRequest struct {
	SessionID      string `json:"session_id"`
	StopHookActive bool   `json:"stop_hook_active"`
}

type SubagentStopHookRequest struct {
	StopHookRequest
	AgentID string `json:"agent_id"`
}

type StopHookResponse struct {
	EventDirective string         `json:"event_directive"`
	EventsToScore  []EventToScore `json:"events_to_score"`
	RejectedScores []string       `json:"rejected_scores"`
}

type ModelUsageHookRequest struct {
	SessionID       string        `json:"session_id"`
	ParentSessionID string        `json:"parent_session_id,omitempty"`
	Agent           enums.Agent   `json:"agent"`
	Directory       string        `json:"directory"`
	Answers         []ModelAnswer `json:"answers"`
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

type ModelUsageHookResponse struct {
	NewAnswers uint `json:"new_answers"`
}

type SessionEndHookRequest struct {
	SessionID string `json:"session_id"`
}

type SessionEndHookResponse struct {
	RejectedScores []string `json:"rejected_scores"`
}

type GetEventByIDRequest struct {
	EventID string `json:"event_id"`
}

type GetEventByIDResponse struct {
	EventID              string                 `json:"event_id"`
	SessionID            string                 `json:"session_id"`
	ParentSessionID      string                 `json:"parent_session_id,omitempty"`
	Agent                enums.Agent            `json:"agent"`
	ProjectID            *string                `json:"project_id"`
	WorkingDirectory     string                 `json:"working_directory"`
	AgentID              string                 `json:"agent_id,omitempty"`
	TurnID               string                 `json:"turn_id,omitempty"`
	Type                 enums.Type             `json:"type"`
	Name                 string                 `json:"name,omitempty"`
	ExternalID           string                 `json:"external_id,omitempty"`
	Input                map[string]interface{} `json:"input"`
	Output               interface{}            `json:"output"`
	TimeTakenMs          *uint64                `json:"time_taken_ms"`
	IsSuccessful         *bool                  `json:"is_successful"`
	InitialRemarks       string                 `json:"initial_remarks"`
	FinalRemarks         string                 `json:"final_remarks"`
	UsefulnessPercentage *uint                  `json:"usefulness_percentage"`
	Goal                 string                 `json:"goal"`
	Model                string                 `json:"model,omitempty"`
	Effort               string                 `json:"effort,omitempty"`
	InputTokens          uint64                 `json:"input_tokens,omitempty"`
	OutputTokens         uint64                 `json:"output_tokens,omitempty"`
	CacheReadTokens      uint64                 `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens     uint64                 `json:"cache_write_tokens,omitempty"`
	CostUSD              float64                `json:"cost_usd,omitempty"`
	StartedAt            string                 `json:"started_at"`
	CreatedAt            string                 `json:"created_at"`
	UpdatedAt            string                 `json:"updated_at"`
	Status               string                 `json:"status"`
}

type GetEventsByIDsRequest struct {
	EventIDs      []string `json:"event_ids"`
	WithoutOutput bool     `json:"without_output,omitempty"`
}

type GetEventsByIDsResponse struct {
	Events []PublishedEvent `json:"events"`
}

type PublishedEvent struct {
	ID                   string                 `json:"id"`
	SessionID            string                 `json:"session_id"`
	ParentSessionID      string                 `json:"parent_session_id,omitempty"`
	Agent                enums.Agent            `json:"agent"`
	ProjectID            *string                `json:"project_id"`
	WorkingDirectory     string                 `json:"working_directory"`
	AgentID              string                 `json:"agent_id,omitempty"`
	TurnID               string                 `json:"turn_id,omitempty"`
	Type                 enums.Type             `json:"type"`
	Name                 string                 `json:"name,omitempty"`
	ExternalID           string                 `json:"external_id,omitempty"`
	Input                map[string]interface{} `json:"input"`
	Output               interface{}            `json:"output"`
	TimeTakenMs          *uint64                `json:"time_taken_ms"`
	IsSuccessful         *bool                  `json:"is_successful"`
	InitialRemarks       string                 `json:"initial_remarks"`
	FinalRemarks         string                 `json:"final_remarks"`
	UsefulnessPercentage *uint                  `json:"usefulness_percentage"`
	Goal                 string                 `json:"goal"`
	Model                string                 `json:"model,omitempty"`
	Effort               string                 `json:"effort,omitempty"`
	InputTokens          uint64                 `json:"input_tokens"`
	OutputTokens         uint64                 `json:"output_tokens"`
	CacheReadTokens      uint64                 `json:"cache_read_tokens"`
	CacheWriteTokens     uint64                 `json:"cache_write_tokens"`
	CostUSD              float64                `json:"cost_usd"`
	StartedAt            string                 `json:"started_at"`
	CreatedAt            string                 `json:"created_at"`
	UpdatedAt            string                 `json:"updated_at"`
	Status               string                 `json:"status"`
}

type GetEventsBySessionIDRequest struct {
	SessionID string `json:"session_id"`
	Offset    uint   `json:"offset,omitempty"`
	Limit     uint   `json:"limit,omitempty"`
}

type GetEventsBySessionIDResponse struct {
	Events []EventSummary `json:"events"`
}

type EventSummary struct {
	EventID              string            `json:"event_id"`
	AgentID              string            `json:"agent_id,omitempty"`
	Type                 enums.Type        `json:"type"`
	Name                 string            `json:"name,omitempty"`
	Input                map[string]string `json:"input"`
	IsSuccessful         *bool             `json:"is_successful"`
	Goal                 string            `json:"goal"`
	UsefulnessPercentage *uint             `json:"usefulness_percentage"`
	StartedAt            string            `json:"started_at"`
	Status               string            `json:"status"`
}

type EventToScore struct {
	EventID string            `json:"event_id"`
	Name    string            `json:"name"`
	Input   map[string]string `json:"input"`
}

type EventScore struct {
	Goal                 string `json:"goal"`
	UsefulnessPercentage *uint  `json:"usefulness_percentage"`
	FinalRemarks         string `json:"final_remarks"`
}

type GetAnalysisSessionsRequest struct {
	ProjectID string `json:"project_id,omitempty"`
	Model     string `json:"model,omitempty"`
	Offset    uint   `json:"offset,omitempty"`
	Limit     uint   `json:"limit,omitempty"`
}

type GetAnalysisSessionsResponse struct {
	Sessions []AnalysisSession `json:"sessions"`
}

type GetAnalysisSessionByIDRequest struct {
	SessionID string `json:"session_id"`
}

type GetAnalysisSessionByIDResponse struct {
	Session  *AnalysisSession  `json:"session"`
	Findings []AnalysisFinding `json:"findings"`
}

type GetAnalysisSessionFactsRequest struct {
	SessionID string `json:"session_id"`
	Model     string `json:"model,omitempty"`
	Offset    uint   `json:"offset,omitempty"`
	Limit     uint   `json:"limit,omitempty"`
}

type GetAnalysisSessionFactsResponse struct {
	Facts []AnalysisFact `json:"facts"`
}

type GetAnalysisFindingsRequest struct {
	SessionID        string `json:"session_id,omitempty"`
	ProjectID        string `json:"project_id,omitempty"`
	Rule             string `json:"rule,omitempty"`
	Model            string `json:"model,omitempty"`
	IncludeDismissed bool   `json:"include_dismissed,omitempty"`
	Offset           uint   `json:"offset,omitempty"`
	Limit            uint   `json:"limit,omitempty"`
}

type GetAnalysisFindingsResponse struct {
	Findings []AnalysisFinding `json:"findings"`
}

type DismissAnalysisFindingRequest struct {
	FindingID string `json:"finding_id"`
}

type DismissAnalysisFindingResponse struct {
	Dismissed bool `json:"dismissed"`
}

type AnalysisSession struct {
	SessionID         string               `json:"session_id"`
	Projects          []AnalysisProject    `json:"projects"`
	StartedAt         string               `json:"started_at"`
	EndedAt           string               `json:"ended_at"`
	Calls             uint                 `json:"calls"`
	FailedCalls       uint                 `json:"failed_calls"`
	ScoredCalls       uint                 `json:"scored_calls"`
	AverageUsefulness *float64             `json:"average_usefulness"`
	ActiveMs          uint64               `json:"active_ms"`
	WastedMs          uint64               `json:"wasted_ms"`
	Subagents         uint                 `json:"subagents"`
	Tools             []AnalysisToolStats  `json:"tools"`
	Models            []AnalysisModelStats `json:"models"`
}

type AnalysisToolStats struct {
	Tool        string  `json:"tool"`
	Calls       uint    `json:"calls"`
	FailedCalls uint    `json:"failed_calls"`
	TotalMs     uint64  `json:"total_ms"`
	AverageMs   *uint64 `json:"average_ms"`
	MedianMs    *uint64 `json:"median_ms"`
	P95Ms       *uint64 `json:"p95_ms"`
	SlowestMs   *uint64 `json:"slowest_ms"`
}

type AnalysisFact struct {
	EventID              string     `json:"event_id"`
	SessionID            string     `json:"session_id"`
	ParentSessionID      string     `json:"parent_session_id,omitempty"`
	TurnID               string     `json:"turn_id,omitempty"`
	Agent                string     `json:"agent"`
	AgentID              string     `json:"agent_id,omitempty"`
	StartedAgentID       string     `json:"started_agent_id,omitempty"`
	ProjectID            string     `json:"project_id"`
	ProjectName          string     `json:"project_name"`
	Tool                 string     `json:"tool"`
	Type                 enums.Type `json:"type"`
	Target               string     `json:"target"`
	InputHash            string     `json:"input_hash"`
	OutputHash           string     `json:"output_hash"`
	StartedAt            string     `json:"started_at"`
	TimeTakenMs          *uint64    `json:"time_taken_ms"`
	IsSuccessful         *bool      `json:"is_successful"`
	UsefulnessPercentage *uint      `json:"usefulness_percentage"`
	Goal                 string     `json:"goal"`
	Model                string     `json:"model,omitempty"`
	Effort               string     `json:"effort,omitempty"`
	OnlyReads            bool       `json:"only_reads"`
	InputTokens          uint64     `json:"input_tokens"`
	OutputTokens         uint64     `json:"output_tokens"`
	CacheReadTokens      uint64     `json:"cache_read_tokens"`
	CacheWriteTokens     uint64     `json:"cache_write_tokens"`
}

type AnalysisFinding struct {
	FindingID   string   `json:"finding_id"`
	Rule        string   `json:"rule"`
	SessionID   string   `json:"session_id,omitempty"`
	ProjectID   string   `json:"project_id"`
	ProjectName string   `json:"project_name"`
	Subject     string   `json:"subject"`
	Message     string   `json:"message"`
	Suggestion  string   `json:"suggestion"`
	WastedMs    uint64   `json:"wasted_ms"`
	EventIDs    []string `json:"event_ids"`
	Models      []string `json:"models"`
	IsDismissed bool     `json:"is_dismissed"`
}

type AnalysisProject struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type AnalysisModelStats struct {
	Model             string   `json:"model"`
	Calls             uint     `json:"calls"`
	FailedCalls       uint     `json:"failed_calls"`
	ScoredCalls       uint     `json:"scored_calls"`
	AverageUsefulness *float64 `json:"average_usefulness"`
	ActiveMs          uint64   `json:"active_ms"`
	WastedMs          uint64   `json:"wasted_ms"`
	Answers           uint     `json:"answers"`
	InputTokens       uint64   `json:"input_tokens"`
	OutputTokens      uint64   `json:"output_tokens"`
	CacheReadTokens   uint64   `json:"cache_read_tokens"`
	CacheWriteTokens  uint64   `json:"cache_write_tokens"`
}

type AnalysisTaskStats struct {
	Model                  string   `json:"model"`
	Tasks                  uint     `json:"tasks"`
	Calls                  uint     `json:"calls"`
	FailedCalls            uint     `json:"failed_calls"`
	RepeatedCalls          uint     `json:"repeated_calls"`
	AverageUsefulness      *float64 `json:"average_usefulness"`
	MedianTimeMs           uint64   `json:"median_time_ms"`
	MedianInputTokens      uint64   `json:"median_input_tokens"`
	MedianOutputTokens     uint64   `json:"median_output_tokens"`
	MedianCacheReadTokens  uint64   `json:"median_cache_read_tokens"`
	MedianCacheWriteTokens uint64   `json:"median_cache_write_tokens"`
}

type GetAnalysisModelsRequest struct {
	ProjectID string `json:"project_id,omitempty"`
}

type GetAnalysisModelsResponse struct {
	Models []AnalysisModel `json:"models"`
}

type AnalysisModel struct {
	Model            string               `json:"model"`
	Tasks            uint                 `json:"tasks"`
	Calls            uint                 `json:"calls"`
	FailedCalls      uint                 `json:"failed_calls"`
	RepeatedCalls    uint                 `json:"repeated_calls"`
	InputTokens      uint64               `json:"input_tokens"`
	OutputTokens     uint64               `json:"output_tokens"`
	CacheReadTokens  uint64               `json:"cache_read_tokens"`
	CacheWriteTokens uint64               `json:"cache_write_tokens"`
	Groups           []AnalysisModelGroup `json:"groups"`
}

type AnalysisModelGroup struct {
	ProjectID   string            `json:"project_id"`
	ProjectName string            `json:"project_name"`
	Kind        string            `json:"kind"`
	Effort      string            `json:"effort"`
	IsSubagent  bool              `json:"is_subagent"`
	Stats       AnalysisTaskStats `json:"stats"`
}

type CompareAnalysisModelsRequest struct {
	ProjectID   string `json:"project_id"`
	FirstModel  string `json:"first_model"`
	SecondModel string `json:"second_model"`
}

type CompareAnalysisModelsResponse struct {
	Comparisons []AnalysisModelComparison `json:"comparisons"`
}

type AnalysisModelComparison struct {
	Kind        string                 `json:"kind"`
	Effort      string                 `json:"effort"`
	IsSubagent  bool                   `json:"is_subagent"`
	Result      string                 `json:"result"`
	BetterModel string                 `json:"better_model,omitempty"`
	First       AnalysisTaskStats      `json:"first"`
	Second      AnalysisTaskStats      `json:"second"`
	Measures    []AnalysisModelMeasure `json:"measures"`
}

type AnalysisModelMeasure struct {
	Name        string `json:"name"`
	Result      string `json:"result"`
	BetterModel string `json:"better_model,omitempty"`
}
