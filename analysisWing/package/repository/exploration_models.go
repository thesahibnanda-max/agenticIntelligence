package repository

import "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"

type CallFilter struct {
	ProjectID     string           `json:"project_id"`
	Agent         string           `json:"agent"`
	SessionID     string           `json:"session_id"`
	Tool          string           `json:"tool"`
	Target        string           `json:"target"`
	Type          string           `json:"type"`
	Model         string           `json:"model"`
	Effort        string           `json:"effort"`
	Result        enums.CallResult `json:"result"`
	Search        string           `json:"search"`
	MinTimeMs     *uint64          `json:"min_time_ms"`
	MaxTimeMs     *uint64          `json:"max_time_ms"`
	MinUsefulness *uint            `json:"min_usefulness"`
	MaxUsefulness *uint            `json:"max_usefulness"`
	FromUs        int64            `json:"from_us"`
	ToUs          int64            `json:"to_us"`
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

type SeriesRow struct {
	Bucket int64  `json:"bucket"`
	Name   string `json:"name"`
	CallNumbers
}

type DurationRow struct {
	Bucket int64  `json:"bucket"`
	Calls  uint64 `json:"calls"`
	P50Ms  uint64 `json:"p50_ms"`
	P75Ms  uint64 `json:"p75_ms"`
	P95Ms  uint64 `json:"p95_ms"`
	P99Ms  uint64 `json:"p99_ms"`
	MaxMs  uint64 `json:"max_ms"`
}

type HeatmapRow struct {
	Bucket int64  `json:"bucket"`
	Band   int    `json:"band"`
	Calls  uint64 `json:"calls"`
}

type ToolRow struct {
	Tool   string `json:"tool"`
	Target string `json:"target"`
	CallNumbers
}

type OrderedCall struct {
	EventID      string `json:"event_id"`
	SessionID    string `json:"session_id"`
	TurnID       string `json:"turn_id"`
	AgentID      string `json:"agent_id"`
	ProjectID    string `json:"project_id"`
	Tool         string `json:"tool"`
	Type         string `json:"type"`
	Target       string `json:"target"`
	Model        string `json:"model"`
	StartedAtUs  int64  `json:"started_at_us"`
	IsSuccessful *bool  `json:"is_successful"`
}

type FindingAgent struct {
	FindingID string `json:"finding_id"`
	Agent     string `json:"agent"`
}

type SessionGoal struct {
	SessionID string `json:"session_id"`
	Goal      string `json:"goal"`
}

type SessionRow struct {
	SessionID   string   `json:"session_id"`
	Goal        string   `json:"goal" gorm:"-"`
	ProjectIDs  []string `json:"project_ids" gorm:"serializer:json"`
	Models      []string `json:"models" gorm:"serializer:json"`
	Agents      []string `json:"agents" gorm:"serializer:json"`
	StartedAtUs int64    `json:"started_at_us"`
	EndedAtUs   int64    `json:"ended_at_us"`
	Tasks       uint64   `json:"tasks"`
	CallNumbers `gorm:"embedded"`
}

type Numbers struct {
	Sessions uint64 `json:"sessions"`
	CallNumbers
}

type ToolTime struct {
	Tool        string `json:"tool"`
	Target      string `json:"target"`
	TimeTakenMs uint64 `json:"time_taken_ms"`
}
