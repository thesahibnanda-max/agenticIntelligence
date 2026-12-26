package repository

import (
	"context"
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
	"gorm.io/gorm"
)

func (r *repository) PublishEventToQueue(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var event Event
		result := tx.Where("id = ?", id).Limit(1).Find(&event)
		if result.Error != nil {
			return fmt.Errorf("get event %q: %w", id, result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("get event %q: not found", id)
		}
		if event.Status == StatusPublished {
			return fmt.Errorf("publish event %q: already published", id)
		}
		if event.Status != StatusInformationCompleted {
			return fmt.Errorf("publish event %q: status is %s, needs %s", id, event.Status, StatusInformationCompleted)
		}
		if event.ProjectID == nil {
			return fmt.Errorf("publish event %q: it has no project yet", id)
		}

		event.Status = StatusPublished
		event.UpdatedAt = utils.CurrentTimestamp()
		payload, err := utils.FromObjectToStringOrByteArray[QueueMessage, string](QueueMessage{EventID: id})
		if err != nil {
			return fmt.Errorf("encode queue message of event %q: %w", id, err)
		}
		if err := tx.Exec("SELECT honker_stream_publish(?, ?, ?)", "agent_session_hook", id, payload).Error; err != nil {
			return fmt.Errorf("publish event %q: %w", id, err)
		}
		if err := tx.Model(&Event{}).
			Where("id = ?", id).
			Updates(map[string]interface{}{
				"status":     event.Status,
				"updated_at": event.UpdatedAt,
			}).Error; err != nil {
			return fmt.Errorf("mark event %q published: %w", id, err)
		}
		return nil
	})
}
