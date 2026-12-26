package repository

import (
	"context"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
	"gorm.io/gorm"
)

const (
	defaultLimit = 20
	insertBatch  = 100
)

type GetEventsParams struct {
	ProjectID       string
	SessionID       string
	ParentSessionID string
	Agent           enums.Agent
	Type            enums.Type
	Status          Status
	AgentID         *string
	HasProject      bool
	Offset          uint
	Limit           uint
}

type GetPublishedEventsParams struct {
	IDs           []string
	WithoutOutput bool
}

type RegisterProjectParams struct {
	Name           string
	NormalizedName string
	Description    string
	Directories    []string
	GitRemoteURLs  []string
}

type AddProjectInterestsParams struct {
	ID            string
	Directories   []string
	GitRemoteURLs []string
}

type UpdateProjectDescriptionParams struct {
	ID          string
	Description string
}

type AssignProjectToSessionParams struct {
	SessionID string
	ProjectID string
}

type CompleteEventInformationParams struct {
	ID                   string
	SessionID            string
	AgentID              string
	Goal                 string
	UsefulnessPercentage *uint
	FinalRemarks         string
}

type Repository interface {
	RegisterProject(ctx context.Context, params RegisterProjectParams) (Project, error)
	GetProjectByID(ctx context.Context, id string) (Project, error)
	UpdateProjectDescription(ctx context.Context, params UpdateProjectDescriptionParams) error
	AddProjectInterests(ctx context.Context, params AddProjectInterestsParams) (Project, error)
	GetProjects(ctx context.Context) ([]Project, error)
	CreateEvent(ctx context.Context, event Event) (Event, error)
	CreateMissingEvents(ctx context.Context, events []Event) (created uint, err error)
	StartEventProcess(ctx context.Context, event Event) (Event, error)
	CompleteEventProcess(ctx context.Context, event Event) (Event, error)
	AssignProjectToSession(ctx context.Context, params AssignProjectToSessionParams) error
	CompleteEventInformation(ctx context.Context, params CompleteEventInformationParams) (completed bool, err error)
	CompleteSessionInformation(ctx context.Context, sessionID string) error
	GetEventByID(ctx context.Context, id string) (Event, error)
	GetEvents(ctx context.Context, params GetEventsParams) ([]Event, error)
	GetPublishedEvents(ctx context.Context, params GetPublishedEventsParams) ([]Event, error)
	GetLatestEvents(ctx context.Context, params GetLatestEventsParams) ([]Event, error)
	PublishEventToQueue(ctx context.Context, id string) error
	Close() error
}

type repository struct {
	db *gorm.DB
}
