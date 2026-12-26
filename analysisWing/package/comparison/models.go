package comparison

import "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"

const (
	FailedCallsMeasure   = "failed_calls"
	RepeatedCallsMeasure = "repeated_calls"
	TimeMeasure          = "time"
	MinTasks             = 20
)

type Task struct {
	ProjectID        string         `json:"project_id"`
	Model            string         `json:"model"`
	Effort           string         `json:"effort"`
	Kind             enums.TaskKind `json:"kind"`
	IsSubagent       bool           `json:"is_subagent"`
	Calls            uint           `json:"calls"`
	FailedCalls      uint           `json:"failed_calls"`
	RepeatedCalls    uint           `json:"repeated_calls"`
	ScoredCalls      uint           `json:"scored_calls"`
	TotalUsefulness  uint           `json:"total_usefulness"`
	TimeMs           uint64         `json:"time_ms"`
	InputTokens      uint64         `json:"input_tokens"`
	OutputTokens     uint64         `json:"output_tokens"`
	CacheReadTokens  uint64         `json:"cache_read_tokens"`
	CacheWriteTokens uint64         `json:"cache_write_tokens"`
}

type Group struct {
	ProjectID  string         `json:"project_id"`
	Kind       enums.TaskKind `json:"kind"`
	Effort     string         `json:"effort"`
	IsSubagent bool           `json:"is_subagent"`
}

type Stats struct {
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

type GroupStats struct {
	Group
	Stats
}

type ModelTotals struct {
	Model            string       `json:"model"`
	Tasks            uint         `json:"tasks"`
	Calls            uint         `json:"calls"`
	FailedCalls      uint         `json:"failed_calls"`
	RepeatedCalls    uint         `json:"repeated_calls"`
	InputTokens      uint64       `json:"input_tokens"`
	OutputTokens     uint64       `json:"output_tokens"`
	CacheReadTokens  uint64       `json:"cache_read_tokens"`
	CacheWriteTokens uint64       `json:"cache_write_tokens"`
	Groups           []GroupStats `json:"groups"`
}

type Measure struct {
	Name        string                 `json:"name"`
	Result      enums.ComparisonResult `json:"result"`
	BetterModel string                 `json:"better_model,omitempty"`
}

type Comparison struct {
	Group
	Result      enums.ComparisonResult `json:"result"`
	BetterModel string                 `json:"better_model,omitempty"`
	First       Stats                  `json:"first"`
	Second      Stats                  `json:"second"`
	Measures    []Measure              `json:"measures"`
}
