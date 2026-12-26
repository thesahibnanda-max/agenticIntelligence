package dto

import "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"

type QueueMessage struct {
	EventID string `json:"event_id"`
}

type EventID struct {
	ID string `json:"id"`
}

type Event struct {
	ID                   string                 `json:"id"`
	SessionID            string                 `json:"session_id"`
	ParentSessionID      string                 `json:"parent_session_id,omitempty"`
	TurnID               string                 `json:"turn_id,omitempty"`
	Agent                string                 `json:"agent"`
	AgentID              string                 `json:"agent_id,omitempty"`
	ProjectID            string                 `json:"project_id"`
	WorkingDirectory     string                 `json:"working_directory"`
	Type                 enums.Type             `json:"type"`
	Name                 string                 `json:"name,omitempty"`
	Input                map[string]interface{} `json:"input"`
	Output               interface{}            `json:"output"`
	TimeTakenMs          *uint64                `json:"time_taken_ms"`
	IsSuccessful         *bool                  `json:"is_successful"`
	UsefulnessPercentage *uint                  `json:"usefulness_percentage"`
	Goal                 string                 `json:"goal"`
	Model                string                 `json:"model,omitempty"`
	Effort               string                 `json:"effort,omitempty"`
	InputTokens          uint64                 `json:"input_tokens"`
	OutputTokens         uint64                 `json:"output_tokens"`
	CacheReadTokens      uint64                 `json:"cache_read_tokens"`
	CacheWriteTokens     uint64                 `json:"cache_write_tokens"`
	StartedAt            string                 `json:"started_at"`
}

type GetSessionsRequest struct {
	ProjectID string `json:"project_id,omitempty"`
	Model     string `json:"model,omitempty"`
	Offset    uint   `json:"offset,omitempty"`
	Limit     uint   `json:"limit,omitempty"`
}

type GetSessionsResponse struct {
	Sessions []Session `json:"sessions"`
}

type GetSessionByIDRequest struct {
	SessionID string `json:"session_id"`
}

type GetSessionByIDResponse struct {
	Session  *Session  `json:"session"`
	Findings []Finding `json:"findings"`
}

type GetSessionFactsRequest struct {
	SessionID string `json:"session_id"`
	Model     string `json:"model,omitempty"`
	Offset    uint   `json:"offset,omitempty"`
	Limit     uint   `json:"limit,omitempty"`
}

type GetSessionFactsResponse struct {
	Facts []Fact `json:"facts"`
}

type GetFindingsRequest struct {
	SessionID        string `json:"session_id,omitempty"`
	ProjectID        string `json:"project_id,omitempty"`
	Rule             string `json:"rule,omitempty"`
	Model            string `json:"model,omitempty"`
	IncludeDismissed bool   `json:"include_dismissed,omitempty"`
	Offset           uint   `json:"offset,omitempty"`
	Limit            uint   `json:"limit,omitempty"`
}

type GetFindingsResponse struct {
	Findings []Finding `json:"findings"`
}

type DismissFindingRequest struct {
	FindingID string `json:"finding_id"`
}

type DismissFindingResponse struct {
	Dismissed bool `json:"dismissed"`
}

type Session struct {
	SessionID         string       `json:"session_id"`
	ProjectIDs        []string     `json:"project_ids"`
	StartedAt         string       `json:"started_at"`
	EndedAt           string       `json:"ended_at"`
	Calls             uint         `json:"calls"`
	FailedCalls       uint         `json:"failed_calls"`
	ScoredCalls       uint         `json:"scored_calls"`
	AverageUsefulness *float64     `json:"average_usefulness"`
	ActiveMs          uint64       `json:"active_ms"`
	WastedMs          uint64       `json:"wasted_ms"`
	Subagents         uint         `json:"subagents"`
	Tools             []ToolStats  `json:"tools"`
	Models            []ModelStats `json:"models"`
}

type ToolStats struct {
	Tool        string  `json:"tool"`
	Calls       uint    `json:"calls"`
	FailedCalls uint    `json:"failed_calls"`
	TotalMs     uint64  `json:"total_ms"`
	AverageMs   *uint64 `json:"average_ms"`
	MedianMs    *uint64 `json:"median_ms"`
	P95Ms       *uint64 `json:"p95_ms"`
	SlowestMs   *uint64 `json:"slowest_ms"`
}

type Fact struct {
	EventID              string     `json:"event_id"`
	SessionID            string     `json:"session_id"`
	ParentSessionID      string     `json:"parent_session_id,omitempty"`
	TurnID               string     `json:"turn_id,omitempty"`
	Agent                string     `json:"agent"`
	AgentID              string     `json:"agent_id,omitempty"`
	StartedAgentID       string     `json:"started_agent_id,omitempty"`
	ProjectID            string     `json:"project_id"`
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

type Finding struct {
	FindingID   string   `json:"finding_id"`
	Rule        string   `json:"rule"`
	SessionID   string   `json:"session_id,omitempty"`
	ProjectID   string   `json:"project_id"`
	Subject     string   `json:"subject"`
	Message     string   `json:"message"`
	Suggestion  string   `json:"suggestion"`
	WastedMs    uint64   `json:"wasted_ms"`
	EventIDs    []string `json:"event_ids"`
	Models      []string `json:"models"`
	IsDismissed bool     `json:"is_dismissed"`
}

type ModelStats struct {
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

type TaskStats struct {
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

type GetModelsRequest struct {
	ProjectID string `json:"project_id,omitempty"`
}

type GetModelsResponse struct {
	Models []Model `json:"models"`
}

type Model struct {
	Model            string       `json:"model"`
	Tasks            uint         `json:"tasks"`
	Calls            uint         `json:"calls"`
	FailedCalls      uint         `json:"failed_calls"`
	RepeatedCalls    uint         `json:"repeated_calls"`
	InputTokens      uint64       `json:"input_tokens"`
	OutputTokens     uint64       `json:"output_tokens"`
	CacheReadTokens  uint64       `json:"cache_read_tokens"`
	CacheWriteTokens uint64       `json:"cache_write_tokens"`
	Groups           []ModelGroup `json:"groups"`
}

type ModelGroup struct {
	ProjectID  string         `json:"project_id"`
	Kind       enums.TaskKind `json:"kind"`
	Effort     string         `json:"effort"`
	IsSubagent bool           `json:"is_subagent"`
	Stats      TaskStats      `json:"stats"`
}

type CompareModelsRequest struct {
	ProjectID   string `json:"project_id"`
	FirstModel  string `json:"first_model"`
	SecondModel string `json:"second_model"`
}

type CompareModelsResponse struct {
	Comparisons []ModelComparison `json:"comparisons"`
}

type ModelComparison struct {
	Kind        enums.TaskKind         `json:"kind"`
	Effort      string                 `json:"effort"`
	IsSubagent  bool                   `json:"is_subagent"`
	Result      enums.ComparisonResult `json:"result"`
	BetterModel string                 `json:"better_model,omitempty"`
	First       TaskStats              `json:"first"`
	Second      TaskStats              `json:"second"`
	Measures    []ModelMeasure         `json:"measures"`
}

type ModelMeasure struct {
	Name        string                 `json:"name"`
	Result      enums.ComparisonResult `json:"result"`
	BetterModel string                 `json:"better_model,omitempty"`
}

type CallFilter struct {
	ProjectID     string           `json:"project_id,omitempty"`
	Agent         string           `json:"agent,omitempty"`
	SessionID     string           `json:"session_id,omitempty"`
	Tool          string           `json:"tool,omitempty"`
	Target        string           `json:"target,omitempty"`
	Type          string           `json:"type,omitempty"`
	Model         string           `json:"model,omitempty"`
	Effort        string           `json:"effort,omitempty"`
	Result        enums.CallResult `json:"result,omitempty"`
	Search        string           `json:"search,omitempty"`
	MinTimeMs     *uint64          `json:"min_time_ms,omitempty"`
	MaxTimeMs     *uint64          `json:"max_time_ms,omitempty"`
	MinUsefulness *uint            `json:"min_usefulness,omitempty"`
	MaxUsefulness *uint            `json:"max_usefulness,omitempty"`
	From          string           `json:"from,omitempty"`
	To            string           `json:"to,omitempty"`
}

type SearchCallsRequest struct {
	Filter CallFilter      `json:"filter"`
	Order  enums.CallOrder `json:"order,omitempty"`
	Offset uint            `json:"offset,omitempty"`
	Limit  uint            `json:"limit,omitempty"`
}

type SearchCallsResponse struct {
	Calls []Fact `json:"calls"`
	Total uint64 `json:"total"`
}

type GetFacetsRequest struct {
	Filter CallFilter        `json:"filter"`
	Fields []enums.CallField `json:"fields,omitempty"`
}

type GetFacetsResponse struct {
	Facets []Facet `json:"facets"`
}

type Facet struct {
	Field  enums.CallField `json:"field"`
	Values []FacetValue    `json:"values"`
}

type FacetValue struct {
	Value string `json:"value"`
	Calls uint64 `json:"calls"`
}

type CallNumbers struct {
	Calls            uint64 `json:"calls"`
	FailedCalls      uint64 `json:"failed_calls"`
	ScoredCalls      uint64 `json:"scored_calls"`
	UnhelpfulCalls   uint64 `json:"unhelpful_calls"`
	TotalUsefulness  uint64 `json:"total_usefulness"`
	TotalMs          uint64 `json:"total_ms"`
	WastedMs         uint64 `json:"wasted_ms"`
	InputTokens      uint64 `json:"input_tokens"`
	OutputTokens     uint64 `json:"output_tokens"`
	CacheReadTokens  uint64 `json:"cache_read_tokens"`
	CacheWriteTokens uint64 `json:"cache_write_tokens"`
}

type GetSummaryRequest struct {
	Filter CallFilter `json:"filter"`
}

type GetSummaryResponse struct {
	Current  Summary  `json:"current"`
	Previous *Summary `json:"previous"`
}

type Summary struct {
	Sessions uint64      `json:"sessions"`
	Numbers  CallNumbers `json:"numbers"`
}

type GetSeriesRequest struct {
	Filter  CallFilter      `json:"filter"`
	GroupBy enums.CallField `json:"group_by,omitempty"`
	Buckets uint            `json:"buckets"`
}

type GetSeriesResponse struct {
	StartsAt []string `json:"starts_at"`
	Series   []Series `json:"series"`
}

type Series struct {
	Name    string        `json:"name"`
	IsOther bool          `json:"is_other"`
	Numbers []CallNumbers `json:"numbers"`
}

type GetDurationsRequest struct {
	Filter  CallFilter `json:"filter"`
	Buckets uint       `json:"buckets"`
}

type GetDurationsResponse struct {
	StartsAt  []string    `json:"starts_at"`
	Durations []*Duration `json:"durations"`
}

type Duration struct {
	Calls uint64 `json:"calls"`
	P50Ms uint64 `json:"p50_ms"`
	P75Ms uint64 `json:"p75_ms"`
	P95Ms uint64 `json:"p95_ms"`
	P99Ms uint64 `json:"p99_ms"`
	MaxMs uint64 `json:"max_ms"`
}

type GetHeatmapRequest struct {
	Filter  CallFilter `json:"filter"`
	Buckets uint       `json:"buckets"`
}

type GetHeatmapResponse struct {
	StartsAt []string   `json:"starts_at"`
	LimitsMs []uint64   `json:"limits_ms"`
	Calls    [][]uint64 `json:"calls"`
}

type GetToolsRequest struct {
	Filter          CallFilter `json:"filter"`
	ByTarget        bool       `json:"by_target,omitempty"`
	WithoutDuration bool       `json:"without_duration,omitempty"`
}

type GetToolsResponse struct {
	Tools []ToolNumbers `json:"tools"`
}

type ToolNumbers struct {
	Tool     string      `json:"tool"`
	Target   string      `json:"target"`
	Numbers  CallNumbers `json:"numbers"`
	Duration *Duration   `json:"duration"`
}

type FunnelStep struct {
	Tool   string           `json:"tool,omitempty"`
	Target string           `json:"target,omitempty"`
	Type   string           `json:"type,omitempty"`
	Result enums.CallResult `json:"result,omitempty"`
}

type ComputeFunnelRequest struct {
	Filter CallFilter        `json:"filter"`
	Steps  []FunnelStep      `json:"steps"`
	Scope  enums.FunnelScope `json:"scope,omitempty"`
}

type ComputeFunnelResponse struct {
	Considered       uint64             `json:"considered"`
	IsLimited        bool               `json:"is_limited"`
	Steps            []FunnelStepResult `json:"steps"`
	FinishedExamples []Example          `json:"finished_examples"`
	Models           []FunnelGroup      `json:"models"`
}

type FunnelStepResult struct {
	Reached              uint64    `json:"reached"`
	Stopped              uint64    `json:"stopped"`
	MedianMsFromPrevious *uint64   `json:"median_ms_from_previous"`
	P90MsFromPrevious    *uint64   `json:"p90_ms_from_previous"`
	StoppedExamples      []Example `json:"stopped_examples"`
}

type FunnelGroup struct {
	Model   string   `json:"model"`
	Reached []uint64 `json:"reached"`
}

type Example struct {
	SessionID string `json:"session_id"`
	TurnID    string `json:"turn_id"`
	AgentID   string `json:"agent_id"`
	ProjectID string `json:"project_id"`
	EventID   string `json:"event_id"`
	StartedAt string `json:"started_at"`
}

type GetFlowRequest struct {
	Filter      CallFilter `json:"filter"`
	StartCall   string     `json:"start_call,omitempty"`
	Depth       uint       `json:"depth,omitempty"`
	KeepRepeats bool       `json:"keep_repeats,omitempty"`
}

type GetFlowResponse struct {
	Tasks     uint64     `json:"tasks"`
	IsLimited bool       `json:"is_limited"`
	Nodes     []FlowNode `json:"nodes"`
	Links     []FlowLink `json:"links"`
}

type FlowNode struct {
	Step  int    `json:"step"`
	Name  string `json:"name"`
	Tasks uint64 `json:"tasks"`
}

type FlowLink struct {
	Step     int       `json:"step"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Tasks    uint64    `json:"tasks"`
	Examples []Example `json:"examples"`
}

type SearchSessionsRequest struct {
	Filter CallFilter         `json:"filter"`
	Order  enums.SessionOrder `json:"order,omitempty"`
	Offset uint               `json:"offset,omitempty"`
	Limit  uint               `json:"limit,omitempty"`
}

type SearchSessionsResponse struct {
	Sessions []FoundSession `json:"sessions"`
	Total    uint64         `json:"total"`
}

type FoundSession struct {
	SessionID  string      `json:"session_id"`
	Goal       string      `json:"goal"`
	ProjectIDs []string    `json:"project_ids"`
	Models     []string    `json:"models"`
	Agents     []string    `json:"agents"`
	StartedAt  string      `json:"started_at"`
	EndedAt    string      `json:"ended_at"`
	Tasks      uint64      `json:"tasks"`
	Numbers    CallNumbers `json:"numbers"`
}

type SearchFindingsRequest struct {
	Filter CallFilter `json:"filter"`
	Offset uint       `json:"offset,omitempty"`
	Limit  uint       `json:"limit,omitempty"`
}

type SearchFindingsResponse struct {
	Findings []FoundFinding `json:"findings"`
}

type FoundFinding struct {
	Finding
	Agents []string `json:"agents"`
}
