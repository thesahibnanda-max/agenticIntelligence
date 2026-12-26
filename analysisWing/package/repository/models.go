package repository

type Fact struct {
	EventID              string  `json:"event_id" gorm:"primaryKey"`
	SessionID            string  `json:"session_id"`
	ParentSessionID      string  `json:"parent_session_id,omitempty"`
	TurnID               string  `json:"turn_id,omitempty"`
	Agent                string  `json:"agent"`
	AgentID              string  `json:"agent_id,omitempty"`
	StartedAgentID       string  `json:"started_agent_id,omitempty"`
	ProjectID            string  `json:"project_id"`
	Tool                 string  `json:"tool"`
	Type                 string  `json:"type"`
	Target               string  `json:"target"`
	InputHash            string  `json:"input_hash"`
	OutputHash           string  `json:"output_hash"`
	StartedAtUs          int64   `json:"started_at_us"`
	TimeTakenMs          *uint64 `json:"time_taken_ms"`
	IsSuccessful         *bool   `json:"is_successful"`
	UsefulnessPercentage *uint   `json:"usefulness_percentage"`
	Goal                 string  `json:"goal"`
	Model                string  `json:"model,omitempty"`
	Effort               string  `json:"effort,omitempty"`
	OnlyReads            bool    `json:"only_reads"`
	InputTokens          uint64  `json:"input_tokens"`
	OutputTokens         uint64  `json:"output_tokens"`
	CacheReadTokens      uint64  `json:"cache_read_tokens"`
	CacheWriteTokens     uint64  `json:"cache_write_tokens"`
}

type RejectedEvent struct {
	MessageHash string `json:"message_hash" gorm:"primaryKey"`
	EventID     string `json:"event_id"`
	Reason      string `json:"reason"`
}

type PendingSession struct {
	SessionID string `json:"session_id" gorm:"primaryKey"`
	Version   int64  `json:"version"`
	RetryAtMs int64  `json:"retry_at_ms"`
}

type Session struct {
	SessionID         string       `json:"session_id" gorm:"primaryKey"`
	ProjectIDs        []string     `json:"project_ids" gorm:"serializer:json"`
	FirstStartedAtUs  int64        `json:"first_started_at_us"`
	LastEndedAtUs     int64        `json:"last_ended_at_us"`
	Calls             uint         `json:"calls"`
	FailedCalls       uint         `json:"failed_calls"`
	ScoredCalls       uint         `json:"scored_calls"`
	AverageUsefulness *float64     `json:"average_usefulness"`
	ActiveMs          uint64       `json:"active_ms"`
	WastedMs          uint64       `json:"wasted_ms"`
	Subagents         uint         `json:"subagents"`
	Tools             []ToolStats  `json:"tools" gorm:"serializer:json"`
	Models            []ModelStats `json:"models" gorm:"serializer:json"`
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
	SessionID        string `json:"session_id" gorm:"primaryKey"`
	TurnID           string `json:"turn_id" gorm:"primaryKey"`
	AgentID          string `json:"agent_id,omitempty" gorm:"primaryKey"`
	ProjectID        string `json:"project_id"`
	Model            string `json:"model"`
	Effort           string `json:"effort"`
	Kind             string `json:"kind"`
	StartedAtUs      int64  `json:"started_at_us"`
	Calls            uint   `json:"calls"`
	FailedCalls      uint   `json:"failed_calls"`
	RepeatedCalls    uint   `json:"repeated_calls"`
	ScoredCalls      uint   `json:"scored_calls"`
	TotalUsefulness  uint   `json:"total_usefulness"`
	TimeMs           uint64 `json:"time_ms"`
	InputTokens      uint64 `json:"input_tokens"`
	OutputTokens     uint64 `json:"output_tokens"`
	CacheReadTokens  uint64 `json:"cache_read_tokens"`
	CacheWriteTokens uint64 `json:"cache_write_tokens"`
}

type Finding struct {
	ID          string   `json:"id" gorm:"primaryKey"`
	Rule        string   `json:"rule"`
	SessionID   string   `json:"session_id,omitempty"`
	ProjectID   string   `json:"project_id"`
	Subject     string   `json:"subject"`
	Message     string   `json:"message"`
	Suggestion  string   `json:"suggestion"`
	WastedMs    uint64   `json:"wasted_ms"`
	EventIDs    []string `json:"event_ids" gorm:"-"`
	Models      []string `json:"models" gorm:"serializer:json"`
	IsDismissed bool     `json:"is_dismissed" gorm:"->"`
}

type findingEvent struct {
	FindingID string `json:"finding_id" gorm:"primaryKey"`
	EventID   string `json:"event_id" gorm:"primaryKey"`
}

type dismissedFinding struct {
	FindingID string `json:"finding_id" gorm:"primaryKey"`
}
