package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repository) SaveProjectFindings(ctx context.Context, params SaveProjectFindingsParams) error {
	if params.ProjectID == "" {
		return fmt.Errorf("project findings need a project id")
	}
	findings := make([]Finding, 0, len(params.Findings))
	for _, finding := range params.Findings {
		finding.SessionID = ""
		finding.ProjectID = params.ProjectID
		findings = append(findings, finding)
	}

	return r.writer.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("session_id = '' AND project_id = ?", params.ProjectID).Delete(&Finding{}).Error; err != nil {
			return fmt.Errorf("clear old findings of project %q: %w", params.ProjectID, err)
		}
		if err := r.insertFindings(tx, findings); err != nil {
			return fmt.Errorf("save findings of project %q: %w", params.ProjectID, err)
		}
		return nil
	})
}

func (r *repository) GetFindings(ctx context.Context, params GetFindingsParams) ([]Finding, error) {
	findings := make([]Finding, 0)
	err := r.reader.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.
			Select("findings.*, dismissed_findings.finding_id IS NOT NULL AS is_dismissed").
			Joins("LEFT JOIN dismissed_findings ON dismissed_findings.finding_id = findings.id")
		if params.SessionID != "" {
			query = query.Where("findings.session_id = ?", params.SessionID)
		}
		if params.ProjectID != "" {
			query = query.Where("findings.project_id = ?", params.ProjectID)
		}
		if params.Rule != "" {
			query = query.Where("findings.rule = ?", params.Rule)
		}
		if params.Model != "" {
			query = query.Where("EXISTS (SELECT 1 FROM json_each(findings.models) WHERE value = ?)", params.Model)
		}
		if !params.IncludeDismissed {
			query = query.Where("dismissed_findings.finding_id IS NULL")
		}
		if err := query.
			Order("findings.wasted_ms DESC, findings.id").
			Offset(int(params.Offset)).
			Limit(r.limitOrDefault(params.Limit)).
			Find(&findings).Error; err != nil {
			return fmt.Errorf("get findings: %w", err)
		}
		return r.loadEventIDs(tx, findings)
	})
	if err != nil {
		return nil, err
	}
	return findings, nil
}

func (r *repository) DismissFinding(ctx context.Context, id string) (dismissed bool, err error) {
	err = r.writer.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&Finding{}).Where("id = ?", id).Count(&count).Error; err != nil {
			return fmt.Errorf("get finding %q: %w", id, err)
		}
		if count == 0 {
			return nil
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&dismissedFinding{FindingID: id}).Error; err != nil {
			return fmt.Errorf("dismiss finding %q: %w", id, err)
		}
		dismissed = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return dismissed, nil
}
