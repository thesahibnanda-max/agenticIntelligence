package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repository) GetPendingSessions(ctx context.Context, limit uint) ([]PendingSession, error) {
	sessions := make([]PendingSession, 0)
	if err := r.reader.WithContext(ctx).
		Where("retry_at_ms <= ?", time.Now().UnixMilli()).
		Order("version").
		Limit(r.limitOrDefault(limit)).
		Find(&sessions).Error; err != nil {
		return nil, fmt.Errorf("get pending sessions: %w", err)
	}
	return sessions, nil
}

func (r *repository) PostponeSession(ctx context.Context, params PostponeSessionParams) error {
	if err := r.writer.WithContext(ctx).
		Model(&PendingSession{}).
		Where("session_id = ? AND version = ?", params.SessionID, params.Version).
		Update("retry_at_ms", time.Now().Add(params.Delay).UnixMilli()).Error; err != nil {
		return fmt.Errorf("postpone session %q: %w", params.SessionID, err)
	}
	return nil
}

func (r *repository) SaveSessionAnalysis(ctx context.Context, params SaveSessionAnalysisParams) (saved bool, err error) {
	session := params.Session
	if session.ProjectIDs == nil {
		session.ProjectIDs = []string{}
	}
	if session.Tools == nil {
		session.Tools = []ToolStats{}
	}
	if session.Models == nil {
		session.Models = []ModelStats{}
	}
	findings := make([]Finding, 0, len(params.Findings))
	for _, finding := range params.Findings {
		finding.SessionID = session.SessionID
		findings = append(findings, finding)
	}

	err = r.writer.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.
			Where("session_id = ? AND version = ?", session.SessionID, params.Version).
			Delete(&PendingSession{})
		if result.Error != nil {
			return fmt.Errorf("clear pending session %q: %w", session.SessionID, result.Error)
		}
		if result.RowsAffected == 0 {
			return nil
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&session).Error; err != nil {
			return fmt.Errorf("save session %q: %w", session.SessionID, err)
		}
		if err := tx.Where("session_id = ?", session.SessionID).Delete(&Finding{}).Error; err != nil {
			return fmt.Errorf("clear old findings of session %q: %w", session.SessionID, err)
		}
		if err := r.insertFindings(tx, findings); err != nil {
			return fmt.Errorf("save findings of session %q: %w", session.SessionID, err)
		}
		saved = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return saved, nil
}

func (r *repository) GetSessions(ctx context.Context, params GetSessionsParams) ([]Session, error) {
	query := r.reader.WithContext(ctx)
	if params.SessionID != "" {
		query = query.Where("session_id = ?", params.SessionID)
	}
	if params.ProjectID != "" {
		query = query.Where("session_id IN (SELECT session_id FROM facts WHERE project_id = ?)", params.ProjectID)
	}

	if params.Model != "" {
		query = query.Where("EXISTS (SELECT 1 FROM json_each(sessions.models) WHERE json_extract(value, '$.model') = ?)", params.Model)
	}

	sessions := make([]Session, 0)
	if err := query.
		Order("first_started_at_us DESC, session_id").
		Offset(int(params.Offset)).
		Limit(r.limitOrDefault(params.Limit)).
		Find(&sessions).Error; err != nil {
		return nil, fmt.Errorf("get sessions: %w", err)
	}
	return sessions, nil
}
