package service

import (
	"context"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/cache"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/normalization"
	projectMatchingEngine "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/project_matching_engine"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/set"
	staticCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/static_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/validator"
)

func (s *service) matchProject(ctx context.Context, sessionID string, parentSessionID string, directory string, gitRemoteURL string) (set.Set[string], error) {

	key := s.keyToStoreSessionProjects + ":" + sessionID
	for _, cache := range []cache.Cache[[]string]{s.l1Cache, s.l2Cache} {
		if cachedValue, found, err := cache.Get(ctx, key); err == nil && found {
			return set.NewHashSetFromSlice(cachedValue), nil
		}
	}

	matchedProjectIDs, ok, err := s.projectMatchingEngine.MatchProject(ctx, projectMatchingEngine.MatchProjectInput{
		ParentSessionID: parentSessionID,
		SessionID:       sessionID,
		Directory:       directory,
		GitRemoteURL:    gitRemoteURL,
	})
	if err != nil {
		return set.NewHashSet[string](), err

	}

	if matchedProjectIDs == nil || !ok {
		matchedProjectIDs = set.NewHashSet[string]()
	}

	if matchedProjectIDs.Empty() {
		return set.NewHashSet[string](), nil
	}

	_ = s.l1Cache.Set(ctx, cache.SetParams[[]string]{
		Key:   key,
		Value: matchedProjectIDs.Items(),
		TTL:   10 * time.Minute,
	})
	_ = s.l2Cache.Set(ctx, cache.SetParams[[]string]{
		Key:   key,
		Value: matchedProjectIDs.Items(),
		TTL:   1 * time.Hour,
	})

	return matchedProjectIDs, nil
}

func (s *service) linkSessionToProject(ctx context.Context, sessionID string) (*string, error) {
	saved, isSaved, err := s.staticCtx.SessionProject(sessionID)
	if err != nil || !isSaved {
		return nil, nil
	}
	project, err := s.matchActualProject(ctx, saved.Name)
	if err != nil {
		return nil, err
	}
	if err := s.repository.AssignProjectToSession(ctx, repository.AssignProjectToSessionParams{SessionID: sessionID, ProjectID: project.ID}); err != nil {
		return nil, err
	}
	if err := s.saveProjectDetails(ctx, sessionID, project, saved); err != nil {
		log.Printf("save details of project %q: %v", project.ID, err)
	}
	return &project.ID, nil
}

func (s *service) saveProjectDetails(ctx context.Context, sessionID string, project repository.Project, saved staticCtx.SessionProject) error {
	details, err := utils.FromObjectToStringOrByteArray[staticCtx.SessionProject, string](saved)
	if err != nil {
		return fmt.Errorf("encode project details: %w", err)
	}
	key := s.keyToStoreProjectDetails + ":" + sessionID
	for _, cache := range []cache.Cache[[]string]{s.l1Cache, s.l2Cache} {
		if applied, found, err := cache.Get(ctx, key); err == nil && found && slices.Equal(applied, []string{details}) {
			return nil
		}
	}

	description := normalization.ProjectDescription(saved.Description)
	if description != "" && description != project.Description {
		if err := s.repository.UpdateProjectDescription(ctx, repository.UpdateProjectDescriptionParams{ID: project.ID, Description: description}); err != nil {
			return err
		}
	}
	gitRemoteURLs := slices.DeleteFunc(normalization.GitRemoteURLs(saved.GitRemoteURLsOfInterest), func(remote string) bool {
		_, repositoryPath, _ := strings.Cut(remote, "/")
		return repositoryPath == ""
	})
	if _, err := s.repository.AddProjectInterests(ctx, repository.AddProjectInterestsParams{
		ID:            project.ID,
		Directories:   normalization.Directories(saved.DirectoriesOfInterest),
		GitRemoteURLs: gitRemoteURLs,
	}); err != nil {
		return err
	}

	_ = s.l1Cache.Set(ctx, cache.SetParams[[]string]{Key: key, Value: []string{details}, TTL: 10 * time.Minute})
	return s.l2Cache.Set(ctx, cache.SetParams[[]string]{Key: key, Value: []string{details}, TTL: 30 * 24 * time.Hour})
}

func (s *service) matchActualProject(ctx context.Context, projectName string) (repository.Project, error) {
	projects, err := s.repository.GetProjects(ctx)
	if err != nil {
		return repository.Project{}, err
	}
	normalizedName := normalization.ProjectName(projectName)
	for _, project := range projects {
		if project.NormalizedName == normalizedName {
			return project, nil
		}
	}

	return s.repository.RegisterProject(ctx, repository.RegisterProjectParams{
		Name:           projectName,
		NormalizedName: normalizedName,
	})
}

func (s *service) collectEventScores(ctx context.Context, sessionID string, agentID string, stopHookActive bool) (dto.StopHookResponse, error) {
	if _, err := s.linkSessionToProject(ctx, sessionID); err != nil {
		return dto.StopHookResponse{}, err
	}
	rejectedScores, err := s.saveEventScores(ctx, sessionID, agentID)
	if err != nil {
		return dto.StopHookResponse{}, err
	}
	if err := s.publishScoredEvents(ctx, sessionID, &agentID); err != nil {
		return dto.StopHookResponse{}, err
	}

	response := dto.StopHookResponse{EventsToScore: []dto.EventToScore{}, RejectedScores: rejectedScores}
	if stopHookActive {
		return response, nil
	}

	events, err := s.repository.GetEvents(ctx, repository.GetEventsParams{
		SessionID: sessionID,
		AgentID:   &agentID,
		Status:    repository.StatusEventProcessCompleted,
		Limit:     maxEventsToScore,
	})
	if err != nil {
		return dto.StopHookResponse{}, err
	}
	if len(events) == 0 {
		return response, nil
	}

	for _, event := range events {
		input, err := s.shortenInput(event.Input)
		if err != nil {
			return dto.StopHookResponse{}, err
		}
		response.EventsToScore = append(response.EventsToScore, dto.EventToScore{
			EventID: event.ID,
			Name:    event.Name,
			Input:   input,
		})
	}
	response.EventDirective = s.staticCtx.EventCtx(staticCtx.EventScoresParams{SessionID: sessionID, AgentID: agentID})
	return response, nil
}

func (s *service) saveEventScores(ctx context.Context, sessionID string, agentID string) ([]string, error) {
	rejectedScores := []string{}
	scoresParams := staticCtx.EventScoresParams{SessionID: sessionID, AgentID: agentID}
	scores, _, err := s.staticCtx.EventScores(scoresParams)
	if err != nil {
		rejectedScores = append(rejectedScores, err.Error())
	}

	for _, eventID := range slices.Sorted(maps.Keys(scores)) {
		content, err := utils.FromObjectToStringOrByteArray[interface{}, []byte](scores[eventID])
		if err != nil {
			return nil, fmt.Errorf("encode score of event %q: %w", eventID, err)
		}
		score, err := utils.FromStringOrByteArrayToObject[dto.EventScore](content)
		if err != nil {
			rejectedScores = append(rejectedScores, fmt.Sprintf("event %q: score must be an object with a goal, a whole number usefulness_percentage or null, and final_remarks", eventID))
			continue
		}
		score.Goal = normalization.Text(score.Goal)
		score.FinalRemarks = normalization.Text(score.FinalRemarks)
		if vErr := validator.ValidateEventScore(score); vErr != nil {
			rejectedScores = append(rejectedScores, fmt.Sprintf("event %q: %s", eventID, vErr))
			continue
		}

		completed, err := s.repository.CompleteEventInformation(ctx, repository.CompleteEventInformationParams{
			ID:                   normalization.Text(eventID),
			SessionID:            sessionID,
			AgentID:              agentID,
			Goal:                 score.Goal,
			UsefulnessPercentage: score.UsefulnessPercentage,
			FinalRemarks:         score.FinalRemarks,
		})
		if err != nil {
			return nil, err
		}
		if !completed {
			rejectedScores = append(rejectedScores, fmt.Sprintf("event %q: not waiting for a score from this agent", eventID))
		}
	}

	if err := s.staticCtx.DeleteEventScores(scoresParams); err != nil {
		return nil, err
	}
	return rejectedScores, nil
}

func (s *service) publishScoredEvents(ctx context.Context, sessionID string, agentID *string) error {
	for {
		events, err := s.repository.GetEvents(ctx, repository.GetEventsParams{
			SessionID:  sessionID,
			AgentID:    agentID,
			Status:     repository.StatusInformationCompleted,
			HasProject: true,
			Limit:      eventsPageSize,
		})
		if err != nil {
			return err
		}
		if len(events) == 0 {
			return nil
		}
		for _, event := range events {
			if err := s.repository.PublishEventToQueue(ctx, event.ID); err != nil {
				current, getErr := s.repository.GetEventByID(ctx, event.ID)
				if getErr != nil || current.Status != repository.StatusPublished {
					return err
				}
			}
		}
	}
}

func (s *service) shortenInput(input map[string]interface{}) (map[string]string, error) {
	shortened := make(map[string]string, len(input))
	for field, value := range input {
		text, isText := value.(string)
		if !isText {
			encoded, err := utils.FromObjectToStringOrByteArray[interface{}, string](value)
			if err != nil {
				return nil, fmt.Errorf("encode input field %q: %w", field, err)
			}
			text = encoded
		}
		if characters := []rune(text); len(characters) > maxInputValueToScore {
			text = string(characters[:maxInputValueToScore]) + "..."
		}
		shortened[field] = text
	}
	return shortened, nil
}

func (s *service) fillSampleCurl(sampleCurl string, request dto.SessionStartHookRequest) (string, error) {
	for pattern, value := range map[string]string{
		"{{session_id}}":     request.SessionID,
		"{{directory}}":      request.Directory,
		"{{git_remote_url}}": request.GitRemoteURL,
	} {
		encoded, err := utils.FromObjectToStringOrByteArray[string, string](value)
		if err != nil {
			return "", fmt.Errorf("encode %s of sample curl: %w", pattern, err)
		}
		encoded = utils.ReplaceAllPatterns(encoded, "'", `'\''`)
		sampleCurl = utils.ReplaceAllPatterns(sampleCurl, `"`+pattern+`"`, encoded)
	}
	return sampleCurl, nil
}

func (s *service) projectNames(ctx context.Context) (map[string]string, error) {
	projects, err := s.repository.GetProjects(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(projects))
	for _, project := range projects {
		names[project.ID] = project.Name
	}
	return names, nil
}
