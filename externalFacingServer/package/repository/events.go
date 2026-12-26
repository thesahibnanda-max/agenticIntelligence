package repository

import (
	"context"
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repository) CreateEvent(ctx context.Context, event Event) (Event, error) {
	if err := r.checkEvent(event); err != nil {
		return Event{}, err
	}
	event.Status = StatusInformationCompleted
	return r.insertEvent(r.db.WithContext(ctx), event)
}

func (r *repository) CreateMissingEvents(ctx context.Context, events []Event) (created uint, err error) {
	if len(events) == 0 {
		return 0, nil
	}
	now := utils.CurrentTimestamp()
	prepared := make([]Event, 0, len(events))
	for _, event := range events {
		if err := r.checkEventProcess(event); err != nil {
			return 0, err
		}
		event.ID = utils.NewULID()
		if event.Input == nil {
			event.Input = map[string]interface{}{}
		}
		if event.StartedAt == "" {
			event.StartedAt = now
		}
		event.CreatedAt = now
		event.UpdatedAt = now
		event.Status = StatusInformationCompleted
		prepared = append(prepared, event)
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(prepared, insertBatch)
		created = uint(result.RowsAffected)
		return result.Error
	})
	if err != nil {
		return 0, fmt.Errorf("create events: %w", err)
	}
	return created, nil
}

func (r *repository) StartEventProcess(ctx context.Context, event Event) (Event, error) {
	if err := r.checkEventProcess(event); err != nil {
		return Event{}, err
	}
	event.Status = StatusEventProcessStarted
	return r.insertEvent(r.db.WithContext(ctx), event)
}

func (r *repository) CompleteEventProcess(ctx context.Context, event Event) (Event, error) {
	if err := r.checkEventProcess(event); err != nil {
		return Event{}, err
	}
	if event.IsSuccessful == nil {
		return Event{}, fmt.Errorf("completed event %q needs a result", event.ExternalID)
	}
	event.Status = StatusEventProcessCompleted

	var completed Event
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("session_id = ? AND external_id = ?", event.SessionID, event.ExternalID).Limit(1).Find(&completed)
		if result.Error != nil {
			return fmt.Errorf("get event with external id %q: %w", event.ExternalID, result.Error)
		}
		if result.RowsAffected == 0 {
			inserted, err := r.insertEvent(tx, event)
			completed = inserted
			return err
		}
		if completed.Status != StatusEventProcessStarted {
			return nil
		}

		if event.TimeTakenMs == nil {
			timeTakenMs, err := utils.MillisecondsSince(completed.StartedAt)
			if err != nil {
				return fmt.Errorf("measure event with external id %q: %w", event.ExternalID, err)
			}
			event.TimeTakenMs = &timeTakenMs
		}
		completed.Output = event.Output
		completed.TimeTakenMs = event.TimeTakenMs
		completed.IsSuccessful = event.IsSuccessful
		completed.InitialRemarks = event.InitialRemarks
		completed.Status = event.Status
		completed.UpdatedAt = utils.CurrentTimestamp()
		if err := tx.Model(&completed).
			Select("Output", "TimeTakenMs", "IsSuccessful", "InitialRemarks", "Status", "UpdatedAt").
			Updates(&completed).Error; err != nil {
			return fmt.Errorf("complete event with external id %q: %w", event.ExternalID, err)
		}
		return nil
	})
	if err != nil {
		return Event{}, err
	}
	return completed, nil
}

func (r *repository) AssignProjectToSession(ctx context.Context, params AssignProjectToSessionParams) error {
	if err := r.db.WithContext(ctx).
		Model(&Event{}).
		Where("session_id = ? AND project_id IS NULL", params.SessionID).
		Updates(map[string]interface{}{
			"project_id": params.ProjectID,
			"updated_at": utils.CurrentTimestamp(),
		}).Error; err != nil {
		return fmt.Errorf("assign project %q to session %q: %w", params.ProjectID, params.SessionID, err)
	}
	return nil
}

func (r *repository) CompleteEventInformation(ctx context.Context, params CompleteEventInformationParams) (completed bool, err error) {
	result := r.db.WithContext(ctx).
		Model(&Event{}).
		Where("id = ? AND session_id = ? AND agent_id = ? AND status = ?", params.ID, params.SessionID, params.AgentID, StatusEventProcessCompleted).
		Updates(map[string]interface{}{
			"goal":                  params.Goal,
			"usefulness_percentage": params.UsefulnessPercentage,
			"final_remarks":         params.FinalRemarks,
			"status":                StatusInformationCompleted,
			"updated_at":            utils.CurrentTimestamp(),
		})
	if result.Error != nil {
		return false, fmt.Errorf("complete information of event %q: %w", params.ID, result.Error)
	}
	return result.RowsAffected > 0, nil
}

func (r *repository) CompleteSessionInformation(ctx context.Context, sessionID string) error {
	if err := r.db.WithContext(ctx).
		Model(&Event{}).
		Where("session_id = ? AND status = ?", sessionID, StatusEventProcessCompleted).
		Updates(map[string]interface{}{
			"status":     StatusInformationCompleted,
			"updated_at": utils.CurrentTimestamp(),
		}).Error; err != nil {
		return fmt.Errorf("complete information of session %q: %w", sessionID, err)
	}
	return nil
}

func (r *repository) GetEventByID(ctx context.Context, id string) (Event, error) {
	var event Event
	result := r.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&event)
	if result.Error != nil {
		return Event{}, fmt.Errorf("get event %q: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return Event{}, fmt.Errorf("get event %q: not found", id)
	}
	return event, nil
}

func (r *repository) GetEvents(ctx context.Context, params GetEventsParams) ([]Event, error) {
	if params.Limit == 0 {
		params.Limit = defaultLimit
	}
	query := r.db.WithContext(ctx)
	if params.ProjectID != "" {
		query = query.Where("project_id = ?", params.ProjectID)
	}
	if params.HasProject {
		query = query.Where("project_id IS NOT NULL")
	}
	if params.SessionID != "" {
		query = query.Where("session_id = ?", params.SessionID)
	}
	if params.ParentSessionID != "" {
		query = query.Where("parent_session_id = ?", params.ParentSessionID)
	}
	if params.Agent != "" {
		query = query.Where("agent = ?", params.Agent)
	}
	if params.Type != "" {
		query = query.Where("type = ?", params.Type)
	}
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.AgentID != nil {
		query = query.Where("agent_id = ?", *params.AgentID)
	}

	events := make([]Event, 0)
	if err := query.
		Order("id").
		Offset(int(params.Offset)).
		Limit(int(params.Limit)).
		Find(&events).Error; err != nil {
		return nil, fmt.Errorf("get events: %w", err)
	}
	return events, nil
}

func (r *repository) GetPublishedEvents(ctx context.Context, params GetPublishedEventsParams) ([]Event, error) {
	query := r.db.WithContext(ctx).Where("id IN ? AND status = ?", params.IDs, StatusPublished)
	if params.WithoutOutput {
		query = query.Omit("output")
	}
	events := make([]Event, 0, len(params.IDs))
	if err := query.Order("id").Find(&events).Error; err != nil {
		return nil, fmt.Errorf("get published events: %w", err)
	}
	return events, nil
}
