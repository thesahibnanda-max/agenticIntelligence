package service

import (
	"context"

	intelligenceWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/intelligenceWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/normalization"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/validator"
)

func (s *service) GetProjects(ctx context.Context, _ dto.GetProjectsRequest) (dto.GetProjectsResponse, error) {
	projects, err := s.repository.GetProjects(ctx)
	if err != nil {
		return dto.GetProjectsResponse{}, err
	}
	response := dto.GetProjectsResponse{Projects: make([]dto.ProjectResponse, 0, len(projects))}
	for _, project := range projects {
		response.Projects = append(response.Projects, dto.ProjectResponse{
			ID:                      project.ID,
			Name:                    project.Name,
			Description:             project.Description,
			DirectoriesOfInterest:   project.DirectoriesOfInterest,
			GitRemoteURLsOfInterest: project.GitRemoteURLsOfInterest,
			CreatedAt:               project.CreatedAt,
			UpdatedAt:               project.UpdatedAt,
		})
	}
	return response, nil
}

func (s *service) GetLatestEvents(ctx context.Context, request dto.GetLatestEventsRequest) (dto.GetLatestEventsResponse, error) {
	request.ProjectID = normalization.Text(request.ProjectID)
	if vErr := validator.ValidateGetLatestEventsRequest(request); vErr != nil {
		return dto.GetLatestEventsResponse{}, vErr
	}
	events, err := s.repository.GetLatestEvents(ctx, repository.GetLatestEventsParams{
		ProjectID:     request.ProjectID,
		OnlyUnscored:  request.OnlyUnscored,
		WithoutOutput: true,
		Limit:         request.Limit,
	})
	if err != nil {
		return dto.GetLatestEventsResponse{}, err
	}
	response := dto.GetLatestEventsResponse{Events: make([]dto.LatestEvent, 0, len(events))}
	for _, event := range events {
		input, err := s.shortenInput(event.Input)
		if err != nil {
			return dto.GetLatestEventsResponse{}, err
		}
		response.Events = append(response.Events, dto.LatestEvent{
			EventSummary: dto.EventSummary{
				EventID:              event.ID,
				AgentID:              event.AgentID,
				Type:                 event.Type,
				Name:                 event.Name,
				Input:                input,
				IsSuccessful:         event.IsSuccessful,
				Goal:                 event.Goal,
				UsefulnessPercentage: event.UsefulnessPercentage,
				StartedAt:            event.StartedAt,
				Status:               string(event.Status),
			},
			SessionID:   event.SessionID,
			ProjectID:   event.ProjectID,
			TimeTakenMs: event.TimeTakenMs,
			Model:       event.Model,
		})
	}
	return response, nil
}

func (s *service) GetPredictions(ctx context.Context, request dto.GetPredictionsRequest) (dto.GetPredictionsResponse, error) {
	request.ProjectID = normalization.Text(request.ProjectID)
	request.SessionID = normalization.Text(request.SessionID)
	if vErr := validator.ValidateGetPredictionsRequest(request); vErr != nil {
		return dto.GetPredictionsResponse{}, vErr
	}
	result, err := s.intelligenceWingClient.GetPredictions(ctx, intelligenceWingClient.GetPredictionsRequest{ProjectID: request.ProjectID, SessionID: request.SessionID})
	if err != nil {
		return dto.GetPredictionsResponse{}, err
	}
	return dto.GetPredictionsResponse{
		Remarks:                 result.Remarks,
		CurrentStatus:           result.Data.CurrentStatus,
		NeededForInferenceReady: result.Data.NeededForInferenceReady,
		Prediction:              result.Data.Prediction,
	}, nil
}
