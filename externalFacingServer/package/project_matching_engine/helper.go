package projectMatchingEngine

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/set"
)

const eventsPageSize = 200

func (engine *sessionEngine) matchSession(ctx context.Context, sessionID string) (set.Set[string], bool, error) {
	final := set.NewHashSet[string]()
	if sessionID == "" {
		return final, false, nil
	}

	offset := uint(0)
	for {
		events, err := engine.repository.GetEvents(ctx, repository.GetEventsParams{
			SessionID:  sessionID,
			HasProject: true,
			Offset:     offset,
			Limit:      eventsPageSize,
		})
		if err != nil {
			return set.NewHashSet[string](), false, fmt.Errorf("match session %q: %w", sessionID, err)
		}
		for _, event := range events {
			final.Add(*event.ProjectID)
		}
		if len(events) < eventsPageSize {
			return final, !final.Empty(), nil
		}
		offset += eventsPageSize
	}
}

func (engine *directoryEngine) isInside(directory string, parent string) bool {
	relative, err := filepath.Rel(parent, directory)
	return err == nil && filepath.IsLocal(relative)
}
