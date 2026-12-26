package analysis

import "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"

type Event struct {
	EventID              string     `json:"event_id"`
	SessionID            string     `json:"session_id"`
	TurnID               string     `json:"turn_id,omitempty"`
	AgentID              string     `json:"agent_id,omitempty"`
	StartedAgentID       string     `json:"started_agent_id,omitempty"`
	ProjectID            string     `json:"project_id"`
	Tool                 string     `json:"tool"`
	Type                 enums.Type `json:"type"`
	Target               string     `json:"target"`
	OnlyReads            bool       `json:"only_reads"`
	Model                string     `json:"model,omitempty"`
	Effort               string     `json:"effort,omitempty"`
	InputHash            string     `json:"input_hash"`
	OutputHash           string     `json:"output_hash"`
	Goal                 string     `json:"goal"`
	StartedAtUs          int64      `json:"started_at_us"`
	TimeTakenMs          *uint64    `json:"time_taken_ms"`
	IsSuccessful         *bool      `json:"is_successful"`
	UsefulnessPercentage *uint      `json:"usefulness_percentage"`
	InputTokens          uint64     `json:"input_tokens"`
	OutputTokens         uint64     `json:"output_tokens"`
	CacheReadTokens      uint64     `json:"cache_read_tokens"`
	CacheWriteTokens     uint64     `json:"cache_write_tokens"`
}

func (e Event) IsCall() bool {
	return e.Tool != "" && e.Type.IsCall()
}

func (e Event) IsAnswer() bool {
	return e.Type == enums.ModelResponseType
}

func (e Event) HasFailed() bool {
	return e.IsSuccessful != nil && !*e.IsSuccessful
}

func (e Event) WaitsForUser() bool {
	switch e.Tool {
	case "AskUserQuestion", "ExitPlanMode":
		return true
	}
	return false
}

type Session struct {
	ProjectIDs        []string    `json:"project_ids"`
	FirstStartedAtUs  int64       `json:"first_started_at_us"`
	LastEndedAtUs     int64       `json:"last_ended_at_us"`
	Calls             uint        `json:"calls"`
	FailedCalls       uint        `json:"failed_calls"`
	ScoredCalls       uint        `json:"scored_calls"`
	AverageUsefulness *float64    `json:"average_usefulness"`
	ActiveMs          uint64      `json:"active_ms"`
	Subagents         uint        `json:"subagents"`
	Tools             []ToolStats `json:"tools"`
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

type Task struct {
	TurnID           string         `json:"turn_id"`
	AgentID          string         `json:"agent_id,omitempty"`
	ProjectID        string         `json:"project_id"`
	Model            string         `json:"model"`
	Effort           string         `json:"effort"`
	Kind             enums.TaskKind `json:"kind"`
	StartedAtUs      int64          `json:"started_at_us"`
	Calls            uint           `json:"calls"`
	FailedCalls      uint           `json:"failed_calls"`
	ScoredCalls      uint           `json:"scored_calls"`
	TotalUsefulness  uint           `json:"total_usefulness"`
	TimeMs           uint64         `json:"time_ms"`
	InputTokens      uint64         `json:"input_tokens"`
	OutputTokens     uint64         `json:"output_tokens"`
	CacheReadTokens  uint64         `json:"cache_read_tokens"`
	CacheWriteTokens uint64         `json:"cache_write_tokens"`
	Events           []Event        `json:"events"`
}

type Trace struct {
	Calls          []Span       `json:"calls"`
	UnlinkedAgents []AgentTrace `json:"unlinked_agents"`
}

type AgentTrace struct {
	AgentID string `json:"agent_id"`
	Calls   []Span `json:"calls"`
}

type Span struct {
	Event
	OwnMs *uint64 `json:"own_ms"`
	Calls []Span  `json:"calls"`
}

type interval struct {
	startUs int64
	endUs   int64
}
