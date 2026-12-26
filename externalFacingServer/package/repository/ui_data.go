package repository

import (
	"context"
	"fmt"
)

type GetLatestEventsParams struct {
	ProjectID     string
	OnlyUnscored  bool
	WithoutOutput bool
	Limit         uint
}

func (r *repository) GetLatestEvents(ctx context.Context, params GetLatestEventsParams) ([]Event, error) {
	if params.Limit == 0 {
		params.Limit = defaultLimit
	}
	query := r.db.WithContext(ctx)
	if params.ProjectID != "" {
		query = query.Where("project_id = ?", params.ProjectID)
	}
	if params.OnlyUnscored {
		query = query.Where("status <> ?", StatusPublished)
	}
	if params.WithoutOutput {
		query = query.Omit("output")
	}
	events := make([]Event, 0)
	if err := query.Order("id DESC").Limit(int(params.Limit)).Find(&events).Error; err != nil {
		return nil, fmt.Errorf("get latest events: %w", err)
	}
	return events, nil
}
