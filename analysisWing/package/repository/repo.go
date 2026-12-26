package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

const (
	schemaVersion = 2
	maxReaders    = 4
	defaultLimit  = 20
	insertBatch   = 500
	openAttempts  = 100
	openRetryWait = 20 * time.Millisecond
)

type PostponeSessionParams struct {
	SessionID string
	Version   int64
	Delay     time.Duration
}

type SaveSessionAnalysisParams struct {
	Version  int64
	Session  Session
	Findings []Finding
}

type SaveProjectFindingsParams struct {
	ProjectID string
	Findings  []Finding
}

type SaveSessionTasksParams struct {
	SessionID string
	Tasks     []Task
}

type GetTasksParams struct {
	ProjectID string
	Models    []string
}

type GetProjectFactsParams struct {
	ProjectID string
	Sessions  uint
}

type GetSessionsParams struct {
	SessionID string
	ProjectID string
	Model     string
	Offset    uint
	Limit     uint
}

type GetFindingsParams struct {
	SessionID        string
	ProjectID        string
	Rule             string
	Model            string
	IncludeDismissed bool
	Offset           uint
	Limit            uint
}

type Repository interface {
	SaveFact(ctx context.Context, fact Fact) error
	SaveRejectedEvent(ctx context.Context, event RejectedEvent) error
	GetSessionFacts(ctx context.Context, sessionID string) ([]Fact, error)
	GetProjectFacts(ctx context.Context, params GetProjectFactsParams) ([]Fact, error)
	GetPendingSessions(ctx context.Context, limit uint) ([]PendingSession, error)
	PostponeSession(ctx context.Context, params PostponeSessionParams) error
	SaveSessionTasks(ctx context.Context, params SaveSessionTasksParams) error
	GetTasks(ctx context.Context, params GetTasksParams) ([]Task, error)
	SaveSessionAnalysis(ctx context.Context, params SaveSessionAnalysisParams) (saved bool, err error)
	SaveProjectFindings(ctx context.Context, params SaveProjectFindingsParams) error
	GetSessions(ctx context.Context, params GetSessionsParams) ([]Session, error)
	GetFindings(ctx context.Context, params GetFindingsParams) ([]Finding, error)
	DismissFinding(ctx context.Context, id string) (dismissed bool, err error)
	SearchSessions(ctx context.Context, params SearchSessionsParams) (sessions []SessionRow, total uint64, err error)
	GetNumbers(ctx context.Context, filter CallFilter) (Numbers, error)
	CountCalls(ctx context.Context, filter CallFilter) (uint64, error)
	GetToolTimes(ctx context.Context, params GetToolNumbersParams) ([]ToolTime, error)
	SearchCalls(ctx context.Context, params SearchCallsParams) ([]Fact, error)
	SearchFindings(ctx context.Context, params SearchFindingsParams) ([]Finding, error)
	GetFindingAgents(ctx context.Context, findingIDs []string) ([]FindingAgent, error)
	GetFacet(ctx context.Context, params GetFacetParams) ([]FacetValue, error)
	GetSeries(ctx context.Context, params GetSeriesParams) ([]SeriesRow, error)
	GetDurations(ctx context.Context, params GetSeriesParams) ([]DurationRow, error)
	GetHeatmap(ctx context.Context, params GetHeatmapParams) ([]HeatmapRow, error)
	GetToolNumbers(ctx context.Context, params GetToolNumbersParams) ([]ToolRow, error)
	GetOrderedCalls(ctx context.Context, params GetOrderedCallsParams) ([]OrderedCall, error)
	ConsumerName() string
	Close() error
}

type repository struct {
	writer       *gorm.DB
	reader       *gorm.DB
	consumerName string
}
