package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

func (r *repository) SaveSessionTasks(ctx context.Context, params SaveSessionTasksParams) error {
	if params.SessionID == "" {
		return fmt.Errorf("tasks need a session id")
	}
	tasks := make([]Task, 0, len(params.Tasks))
	for _, task := range params.Tasks {
		task.SessionID = params.SessionID
		tasks = append(tasks, task)
	}

	return r.writer.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("session_id = ?", params.SessionID).Delete(&Task{}).Error; err != nil {
			return fmt.Errorf("clear old tasks of session %q: %w", params.SessionID, err)
		}
		if len(tasks) == 0 {
			return nil
		}
		if err := tx.CreateInBatches(tasks, insertBatch).Error; err != nil {
			return fmt.Errorf("save tasks of session %q: %w", params.SessionID, err)
		}
		return nil
	})
}

func (r *repository) GetTasks(ctx context.Context, params GetTasksParams) ([]Task, error) {
	query := r.reader.WithContext(ctx)
	if params.ProjectID != "" {
		query = query.Where("project_id = ?", params.ProjectID)
	}
	if len(params.Models) > 0 {
		query = query.Where("model IN ?", params.Models)
	}

	tasks := make([]Task, 0)
	if err := query.
		Order("started_at_us, session_id, turn_id, agent_id").
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}
	return tasks, nil
}
