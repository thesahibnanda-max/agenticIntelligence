package repository

import (
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
)

type Status string

const (
	StatusEventProcessStarted   Status = "EVENT_PROCESS_STARTED"
	StatusEventProcessCompleted Status = "EVENT_PROCESS_COMPLETED"
	StatusInformationCompleted  Status = "INFORMATION_COMPLETED"
	StatusPublished             Status = "PUBLISHED"
)

type Event struct {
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
	Input                map[string]interface{} `json:"input" gorm:"serializer:json"`
	Output               interface{}            `json:"output" gorm:"serializer:json"`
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
	Status               Status                 `json:"status"`
}

type QueueMessage struct {
	EventID string `json:"event_id"`
}

type Project struct {
	ID                      string   `json:"id"`
	Name                    string   `json:"name"`
	NormalizedName          string   `json:"-"`
	Description             string   `json:"description"`
	DirectoriesOfInterest   []string `json:"directories_of_interest" gorm:"serializer:json"`
	GitRemoteURLsOfInterest []string `json:"git_remote_urls_of_interest" gorm:"column:git_remote_urls_of_interest;serializer:json"`
	CreatedAt               string   `json:"created_at"`
	UpdatedAt               string   `json:"updated_at"`
}
