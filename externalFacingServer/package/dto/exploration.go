package dto

import "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"

type AnalysisCallFilter struct {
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

type SearchAnalysisCallsRequest struct {
	Filter AnalysisCallFilter `json:"filter"`
	Order  enums.CallOrder    `json:"order,omitempty"`
	Offset uint               `json:"offset,omitempty"`
	Limit  uint               `json:"limit,omitempty"`
}

type SearchAnalysisCallsResponse struct {
	Calls []AnalysisFact `json:"calls"`
	Total uint64         `json:"total"`
}

type GetAnalysisFacetsRequest struct {
	Filter AnalysisCallFilter `json:"filter"`
	Fields []enums.CallField  `json:"fields,omitempty"`
}

type GetAnalysisFacetsResponse struct {
	Facets []AnalysisFacet `json:"facets"`
}

type AnalysisFacet struct {
	Field  enums.CallField      `json:"field"`
	Values []AnalysisFacetValue `json:"values"`
}

type AnalysisFacetValue struct {
	Value string `json:"value"`
	Calls uint64 `json:"calls"`
}

type AnalysisCallNumbers struct {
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

type GetAnalysisSummaryRequest struct {
	Filter AnalysisCallFilter `json:"filter"`
}

type GetAnalysisSummaryResponse struct {
	Current  AnalysisSummary  `json:"current"`
	Previous *AnalysisSummary `json:"previous"`
}

type AnalysisSummary struct {
	Sessions uint64              `json:"sessions"`
	Numbers  AnalysisCallNumbers `json:"numbers"`
}

type GetAnalysisSeriesRequest struct {
	Filter  AnalysisCallFilter `json:"filter"`
	GroupBy enums.CallField    `json:"group_by,omitempty"`
	Buckets uint               `json:"buckets"`
}

type GetAnalysisSeriesResponse struct {
	StartsAt []string         `json:"starts_at"`
	Series   []AnalysisSeries `json:"series"`
}

type AnalysisSeries struct {
	Name    string                `json:"name"`
	IsOther bool                  `json:"is_other"`
	Numbers []AnalysisCallNumbers `json:"numbers"`
}

type GetAnalysisDurationsRequest struct {
	Filter  AnalysisCallFilter `json:"filter"`
	Buckets uint               `json:"buckets"`
}

type GetAnalysisDurationsResponse struct {
	StartsAt  []string            `json:"starts_at"`
	Durations []*AnalysisDuration `json:"durations"`
}

type AnalysisDuration struct {
	Calls uint64 `json:"calls"`
	P50Ms uint64 `json:"p50_ms"`
	P75Ms uint64 `json:"p75_ms"`
	P95Ms uint64 `json:"p95_ms"`
	P99Ms uint64 `json:"p99_ms"`
	MaxMs uint64 `json:"max_ms"`
}

type GetAnalysisHeatmapRequest struct {
	Filter  AnalysisCallFilter `json:"filter"`
	Buckets uint               `json:"buckets"`
}

type GetAnalysisHeatmapResponse struct {
	StartsAt []string   `json:"starts_at"`
	LimitsMs []uint64   `json:"limits_ms"`
	Calls    [][]uint64 `json:"calls"`
}

type GetAnalysisToolsRequest struct {
	Filter          AnalysisCallFilter `json:"filter"`
	ByTarget        bool               `json:"by_target,omitempty"`
	WithoutDuration bool               `json:"without_duration,omitempty"`
}

type GetAnalysisToolsResponse struct {
	Tools []AnalysisToolNumbers `json:"tools"`
}

type AnalysisToolNumbers struct {
	Tool     string              `json:"tool"`
	Target   string              `json:"target"`
	Numbers  AnalysisCallNumbers `json:"numbers"`
	Duration *AnalysisDuration   `json:"duration"`
}

type AnalysisFunnelStep struct {
	Tool   string           `json:"tool,omitempty"`
	Target string           `json:"target,omitempty"`
	Type   string           `json:"type,omitempty"`
	Result enums.CallResult `json:"result,omitempty"`
}

type ComputeAnalysisFunnelRequest struct {
	Filter AnalysisCallFilter   `json:"filter"`
	Steps  []AnalysisFunnelStep `json:"steps"`
	Scope  enums.FunnelScope    `json:"scope,omitempty"`
}

type ComputeAnalysisFunnelResponse struct {
	Considered       uint64                     `json:"considered"`
	IsLimited        bool                       `json:"is_limited"`
	Steps            []AnalysisFunnelStepResult `json:"steps"`
	FinishedExamples []AnalysisExample          `json:"finished_examples"`
	Models           []AnalysisFunnelGroup      `json:"models"`
}

type AnalysisFunnelStepResult struct {
	Reached              uint64            `json:"reached"`
	Stopped              uint64            `json:"stopped"`
	MedianMsFromPrevious *uint64           `json:"median_ms_from_previous"`
	P90MsFromPrevious    *uint64           `json:"p90_ms_from_previous"`
	StoppedExamples      []AnalysisExample `json:"stopped_examples"`
}

type AnalysisFunnelGroup struct {
	Model   string   `json:"model"`
	Reached []uint64 `json:"reached"`
}

type AnalysisExample struct {
	SessionID string `json:"session_id"`
	TurnID    string `json:"turn_id"`
	AgentID   string `json:"agent_id"`
	ProjectID string `json:"project_id"`
	EventID   string `json:"event_id"`
	StartedAt string `json:"started_at"`
}

type GetAnalysisFlowRequest struct {
	Filter      AnalysisCallFilter `json:"filter"`
	StartCall   string             `json:"start_call,omitempty"`
	Depth       uint               `json:"depth,omitempty"`
	KeepRepeats bool               `json:"keep_repeats,omitempty"`
}

type GetAnalysisFlowResponse struct {
	Tasks     uint64             `json:"tasks"`
	IsLimited bool               `json:"is_limited"`
	Nodes     []AnalysisFlowNode `json:"nodes"`
	Links     []AnalysisFlowLink `json:"links"`
}

type AnalysisFlowNode struct {
	Step  int    `json:"step"`
	Name  string `json:"name"`
	Tasks uint64 `json:"tasks"`
}

type AnalysisFlowLink struct {
	Step     int               `json:"step"`
	From     string            `json:"from"`
	To       string            `json:"to"`
	Tasks    uint64            `json:"tasks"`
	Examples []AnalysisExample `json:"examples"`
}

type SearchAnalysisSessionsRequest struct {
	Filter AnalysisCallFilter `json:"filter"`
	Order  enums.SessionOrder `json:"order,omitempty"`
	Offset uint               `json:"offset,omitempty"`
	Limit  uint               `json:"limit,omitempty"`
}

type SearchAnalysisSessionsResponse struct {
	Sessions []AnalysisFoundSession `json:"sessions"`
	Total    uint64                 `json:"total"`
}

type AnalysisFoundSession struct {
	SessionID string              `json:"session_id"`
	Goal      string              `json:"goal"`
	Projects  []AnalysisProject   `json:"projects"`
	Models    []string            `json:"models"`
	Agents    []string            `json:"agents"`
	StartedAt string              `json:"started_at"`
	EndedAt   string              `json:"ended_at"`
	Tasks     uint64              `json:"tasks"`
	Numbers   AnalysisCallNumbers `json:"numbers"`
}

type SearchAnalysisFindingsRequest struct {
	Filter AnalysisCallFilter `json:"filter"`
	Offset uint               `json:"offset,omitempty"`
	Limit  uint               `json:"limit,omitempty"`
}

type SearchAnalysisFindingsResponse struct {
	Findings []AnalysisFoundFinding `json:"findings"`
}

type AnalysisFoundFinding struct {
	AnalysisFinding
	Agents []string `json:"agents"`
}
