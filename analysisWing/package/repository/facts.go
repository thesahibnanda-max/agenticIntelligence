package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repository) SaveFact(ctx context.Context, fact Fact) error {
	if fact.EventID == "" || fact.SessionID == "" {
		return fmt.Errorf("fact needs an event id and a session id")
	}
	return r.writer.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.
			Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "event_id"}}, DoNothing: true}).
			Create(&fact)
		if result.Error != nil {
			return fmt.Errorf("save fact %q: %w", fact.EventID, result.Error)
		}
		if result.RowsAffected == 0 {
			return nil
		}

		pending := PendingSession{SessionID: fact.SessionID}
		if err := tx.Model(&Fact{}).
			Select("row_number").
			Where("event_id = ?", fact.EventID).
			Scan(&pending.Version).Error; err != nil {
			return fmt.Errorf("get row number of fact %q: %w", fact.EventID, err)
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&pending).Error; err != nil {
			return fmt.Errorf("mark session %q pending: %w", fact.SessionID, err)
		}
		return nil
	})
}

func (r *repository) SaveRejectedEvent(ctx context.Context, event RejectedEvent) error {
	if event.MessageHash == "" {
		return fmt.Errorf("rejected event needs a message hash")
	}
	if err := r.writer.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "message_hash"}}, DoNothing: true}).
		Create(&event).Error; err != nil {
		return fmt.Errorf("save rejected event: %w", err)
	}
	return nil
}

func (r *repository) GetSessionFacts(ctx context.Context, sessionID string) ([]Fact, error) {
	facts := make([]Fact, 0)
	if err := r.reader.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("started_at_us, event_id").
		Find(&facts).Error; err != nil {
		return nil, fmt.Errorf("get facts of session %q: %w", sessionID, err)
	}
	return facts, nil
}

func (r *repository) GetProjectFacts(ctx context.Context, params GetProjectFactsParams) ([]Fact, error) {
	latestSessions := r.reader.
		Model(&Fact{}).
		Select("session_id").
		Where("project_id = ?", params.ProjectID).
		Group("session_id").
		Order("MAX(started_at_us) DESC, session_id").
		Limit(r.limitOrDefault(params.Sessions))

	facts := make([]Fact, 0)
	if err := r.reader.WithContext(ctx).
		Where("project_id = ? AND session_id IN (?)", params.ProjectID, latestSessions).
		Order("started_at_us, event_id").
		Find(&facts).Error; err != nil {
		return nil, fmt.Errorf("get facts of project %q: %w", params.ProjectID, err)
	}
	return facts, nil
}
