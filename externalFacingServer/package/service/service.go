package service

import (
	"context"
	"errors"
	"log"
	"runtime/debug"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/api_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/cache"
	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	intelligenceWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/intelligenceWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/normalization"
	projectMatchingEngine "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/project_matching_engine"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/set"
	staticCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/static_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/validator"
)

const (
	maxEventsToScore     = 50
	maxInputValueToScore = 100
	eventsPageSize       = 100
)

type Service interface {
	SessionStartHook(ctx context.Context, request dto.SessionStartHookRequest) (dto.SessionStartHookResponse, error)
	UserPromptSubmitHook(ctx context.Context, request dto.UserPromptSubmitHookRequest) (dto.UserPromptSubmitHookResponse, error)
	PreToolUseHook(ctx context.Context, request dto.PreToolUseHookRequest) (dto.PreToolUseHookResponse, error)
	PostToolUseHook(ctx context.Context, request dto.PostToolUseHookRequest) (dto.PostToolUseHookResponse, error)
	StopHook(ctx context.Context, request dto.StopHookRequest) (dto.StopHookResponse, error)
	SubagentStopHook(ctx context.Context, request dto.SubagentStopHookRequest) (dto.StopHookResponse, error)
	SessionEndHook(ctx context.Context, request dto.SessionEndHookRequest) (dto.SessionEndHookResponse, error)
	ModelUsageHook(ctx context.Context, request dto.ModelUsageHookRequest) (dto.ModelUsageHookResponse, error)
	GetEventByID(ctx context.Context, request dto.GetEventByIDRequest) (dto.GetEventByIDResponse, error)
	GetEventsByIDs(ctx context.Context, request dto.GetEventsByIDsRequest) (dto.GetEventsByIDsResponse, error)
	GetEventsBySessionID(ctx context.Context, request dto.GetEventsBySessionIDRequest) (dto.GetEventsBySessionIDResponse, error)
	GetAnalysisSessions(ctx context.Context, request dto.GetAnalysisSessionsRequest) (dto.GetAnalysisSessionsResponse, error)
	GetAnalysisSessionByID(ctx context.Context, request dto.GetAnalysisSessionByIDRequest) (dto.GetAnalysisSessionByIDResponse, error)
	GetAnalysisSessionFacts(ctx context.Context, request dto.GetAnalysisSessionFactsRequest) (dto.GetAnalysisSessionFactsResponse, error)
	GetAnalysisFindings(ctx context.Context, request dto.GetAnalysisFindingsRequest) (dto.GetAnalysisFindingsResponse, error)
	DismissAnalysisFinding(ctx context.Context, request dto.DismissAnalysisFindingRequest) (dto.DismissAnalysisFindingResponse, error)
	GetAnalysisModels(ctx context.Context, request dto.GetAnalysisModelsRequest) (dto.GetAnalysisModelsResponse, error)
	CompareAnalysisModels(ctx context.Context, request dto.CompareAnalysisModelsRequest) (dto.CompareAnalysisModelsResponse, error)
	GetProjects(ctx context.Context, request dto.GetProjectsRequest) (dto.GetProjectsResponse, error)
	GetLatestEvents(ctx context.Context, request dto.GetLatestEventsRequest) (dto.GetLatestEventsResponse, error)
	GetPredictions(ctx context.Context, request dto.GetPredictionsRequest) (dto.GetPredictionsResponse, error)
	SearchAnalysisFindings(ctx context.Context, request dto.SearchAnalysisFindingsRequest) (dto.SearchAnalysisFindingsResponse, error)
	SearchAnalysisSessions(ctx context.Context, request dto.SearchAnalysisSessionsRequest) (dto.SearchAnalysisSessionsResponse, error)
	SearchAnalysisCalls(ctx context.Context, request dto.SearchAnalysisCallsRequest) (dto.SearchAnalysisCallsResponse, error)
	GetAnalysisFacets(ctx context.Context, request dto.GetAnalysisFacetsRequest) (dto.GetAnalysisFacetsResponse, error)
	GetAnalysisSummary(ctx context.Context, request dto.GetAnalysisSummaryRequest) (dto.GetAnalysisSummaryResponse, error)
	GetAnalysisSeries(ctx context.Context, request dto.GetAnalysisSeriesRequest) (dto.GetAnalysisSeriesResponse, error)
	GetAnalysisDurations(ctx context.Context, request dto.GetAnalysisDurationsRequest) (dto.GetAnalysisDurationsResponse, error)
	GetAnalysisHeatmap(ctx context.Context, request dto.GetAnalysisHeatmapRequest) (dto.GetAnalysisHeatmapResponse, error)
	GetAnalysisTools(ctx context.Context, request dto.GetAnalysisToolsRequest) (dto.GetAnalysisToolsResponse, error)
	ComputeAnalysisFunnel(ctx context.Context, request dto.ComputeAnalysisFunnelRequest) (dto.ComputeAnalysisFunnelResponse, error)
	GetAnalysisFlow(ctx context.Context, request dto.GetAnalysisFlowRequest) (dto.GetAnalysisFlowResponse, error)
	Close() error
}

type service struct {
	repository                repository.Repository
	staticCtx                 staticCtx.Context
	apiCtx                    apiCtx.Context
	analysisWingClient        analysisWingClient.AnalysisWingClient
	intelligenceWingClient    intelligenceWingClient.IntelligenceWingClient
	projectMatchingEngine     projectMatchingEngine.ProjectMatchingEngine
	l2Cache                   cache.Cache[[]string]
	l1Cache                   cache.Cache[[]string]
	keyToStoreSessionProjects string
	keyToStoreProjectDetails  string
}

func NewService(repository repository.Repository, staticCtx staticCtx.Context, apiCtx apiCtx.Context, analysisWingClient analysisWingClient.AnalysisWingClient, intelligenceWingClient intelligenceWingClient.IntelligenceWingClient) (Service, error) {
	l2Cache, err := cache.NewEmbeddedCache[[]string]("service_l2_cache")
	if err != nil {
		return nil, err
	}
	return &service{
		repository:                repository,
		staticCtx:                 staticCtx,
		apiCtx:                    apiCtx,
		analysisWingClient:        analysisWingClient,
		intelligenceWingClient:    intelligenceWingClient,
		projectMatchingEngine:     projectMatchingEngine.NewProjectMatchingEngine(repository),
		l2Cache:                   l2Cache,
		l1Cache:                   cache.NewInmemoryCache[[]string](),
		keyToStoreSessionProjects: "session_projects",
		keyToStoreProjectDetails:  "project_details",
	}, nil
}

func (s *service) SessionStartHook(ctx context.Context, request dto.SessionStartHookRequest) (dto.SessionStartHookResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.ParentSessionID = normalization.Text(request.ParentSessionID)
	request.Directory = normalization.Directory(request.Directory)
	request.GitRemoteURL = normalization.GitRemoteURL(request.GitRemoteURL)

	if vErr := validator.ValidateSessionStartHookRequest(request); vErr != nil {
		return dto.SessionStartHookResponse{}, vErr
	}

	bgCtx := context.WithoutCancel(ctx)
	go func(bgCtx context.Context, request dto.SessionStartHookRequest) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic in background project matching: %v\n%s", recovered, debug.Stack())
			}
		}()
		_, _ = s.matchProject(bgCtx, request.SessionID, request.ParentSessionID, request.Directory, request.GitRemoteURL)
	}(bgCtx, request)

	curlCommands := map[string]dto.CurlCommand{}
	for name, curl := range map[string]apiCtx.CurlInformation{
		"session_start_hook":       s.apiCtx.StartSessionCurl(),
		"user_prompt_submit_hook":  s.apiCtx.UserPromptCurl(),
		"get_event_by_id":          s.apiCtx.GetEventByIDCurl(),
		"get_events_by_session_id": s.apiCtx.GetEventsBySessionIDCurl(),
	} {
		sampleCurl, err := s.fillSampleCurl(curl.SampleCurl, request)
		if err != nil {
			return dto.SessionStartHookResponse{}, err
		}
		curlCommands[name] = dto.CurlCommand{
			SampleCurl:      sampleCurl,
			SampleResponses: curl.SampleResponses,
			Description:     curl.Description,
		}
	}

	return dto.SessionStartHookResponse{
		SystemDirective: s.staticCtx.SystemCtx(),
		CurlCommands:    curlCommands,
	}, nil
}

func (s *service) UserPromptSubmitHook(ctx context.Context, request dto.UserPromptSubmitHookRequest) (dto.UserPromptSubmitHookResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.ParentSessionID = normalization.Text(request.ParentSessionID)
	request.Directory = normalization.Directory(request.Directory)
	request.GitRemoteURL = normalization.GitRemoteURL(request.GitRemoteURL)

	if vErr := validator.ValidateUserPromptSubmitHookRequest(request); vErr != nil {
		return dto.UserPromptSubmitHookResponse{}, vErr
	}

	matchedProjects, err := s.matchProject(ctx, request.SessionID, request.ParentSessionID, request.Directory, request.GitRemoteURL)
	if err != nil {
		return dto.UserPromptSubmitHookResponse{}, err
	}

	allProjects, err := s.repository.GetProjects(ctx)
	if err != nil {
		return dto.UserPromptSubmitHookResponse{}, err
	}

	suggestedProjects := make([]dto.ProjectResponse, 0, matchedProjects.Len())
	otherProjects := make([]dto.ProjectResponse, 0, len(allProjects))
	for _, project := range allProjects {
		response := dto.ProjectResponse{
			ID:                      project.ID,
			Name:                    project.Name,
			Description:             project.Description,
			DirectoriesOfInterest:   project.DirectoriesOfInterest,
			GitRemoteURLsOfInterest: project.GitRemoteURLsOfInterest,
			CreatedAt:               project.CreatedAt,
			UpdatedAt:               project.UpdatedAt,
		}
		if matchedProjects.Exists(project.ID) {
			suggestedProjects = append(suggestedProjects, response)
			continue
		}
		otherProjects = append(otherProjects, response)
	}

	projectDirective := ""
	if _, isSaved, err := s.staticCtx.SessionProject(request.SessionID); err != nil || !isSaved {
		projectDirective = s.staticCtx.ProjectCtx(staticCtx.ProjectCtxParams{
			SessionID:    request.SessionID,
			Directory:    request.Directory,
			GitRemoteURL: request.GitRemoteURL,
		})
	}
	return dto.UserPromptSubmitHookResponse{
		ProjectDirective:  projectDirective,
		SuggestedProjects: suggestedProjects,
		OtherProjects:     otherProjects,
	}, nil
}

func (s *service) PreToolUseHook(ctx context.Context, request dto.PreToolUseHookRequest) (dto.PreToolUseHookResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.ParentSessionID = normalization.Text(request.ParentSessionID)
	request.Directory = normalization.Directory(request.Directory)
	request.AgentID = normalization.Text(request.AgentID)
	request.TurnID = normalization.Text(request.TurnID)
	request.Model = normalization.Text(request.Model)
	request.Effort = normalization.Text(request.Effort)
	request.ToolName = normalization.Text(request.ToolName)
	request.ToolCallID = normalization.Text(request.ToolCallID)

	if vErr := validator.ValidatePreToolUseHookRequest(request); vErr != nil {
		return dto.PreToolUseHookResponse{}, vErr
	}

	if s.staticCtx.IsInternalCall(request.Input) || s.apiCtx.IsInternalCall(request.Input) {
		return dto.PreToolUseHookResponse{}, nil
	}

	projectID, err := s.linkSessionToProject(ctx, request.SessionID)
	if err != nil {
		return dto.PreToolUseHookResponse{}, err
	}

	event, err := s.repository.StartEventProcess(ctx, repository.Event{
		SessionID:        request.SessionID,
		ParentSessionID:  request.ParentSessionID,
		Agent:            request.Agent,
		ProjectID:        projectID,
		WorkingDirectory: request.Directory,
		AgentID:          request.AgentID,
		TurnID:           request.TurnID,
		Type:             enums.TypeOfTool(request.ToolName),
		Name:             request.ToolName,
		ExternalID:       request.ToolCallID,
		Input:            request.Input,
		Model:            request.Model,
		Effort:           request.Effort,
	})
	if err != nil {
		return dto.PreToolUseHookResponse{}, err
	}
	return dto.PreToolUseHookResponse{EventID: event.ID}, nil
}

func (s *service) PostToolUseHook(ctx context.Context, request dto.PostToolUseHookRequest) (dto.PostToolUseHookResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.ParentSessionID = normalization.Text(request.ParentSessionID)
	request.Directory = normalization.Directory(request.Directory)
	request.AgentID = normalization.Text(request.AgentID)
	request.TurnID = normalization.Text(request.TurnID)
	request.Model = normalization.Text(request.Model)
	request.Effort = normalization.Text(request.Effort)
	request.ToolName = normalization.Text(request.ToolName)
	request.ToolCallID = normalization.Text(request.ToolCallID)
	request.InitialRemarks = normalization.Text(request.InitialRemarks)

	if vErr := validator.ValidatePostToolUseHookRequest(request); vErr != nil {
		return dto.PostToolUseHookResponse{}, vErr
	}

	if s.staticCtx.IsInternalCall(request.Input) || s.apiCtx.IsInternalCall(request.Input) {
		return dto.PostToolUseHookResponse{}, nil
	}

	projectID, err := s.linkSessionToProject(ctx, request.SessionID)
	if err != nil {
		return dto.PostToolUseHookResponse{}, err
	}

	event, err := s.repository.CompleteEventProcess(ctx, repository.Event{
		SessionID:        request.SessionID,
		ParentSessionID:  request.ParentSessionID,
		Agent:            request.Agent,
		ProjectID:        projectID,
		WorkingDirectory: request.Directory,
		AgentID:          request.AgentID,
		TurnID:           request.TurnID,
		Type:             enums.TypeOfTool(request.ToolName),
		Name:             request.ToolName,
		ExternalID:       request.ToolCallID,
		Input:            request.Input,
		Model:            request.Model,
		Effort:           request.Effort,
		Output:           request.Output,
		TimeTakenMs:      request.TimeTakenMs,
		IsSuccessful:     request.IsSuccessful,
		InitialRemarks:   request.InitialRemarks,
	})
	if err != nil {
		return dto.PostToolUseHookResponse{}, err
	}
	return dto.PostToolUseHookResponse{EventID: event.ID}, nil
}

func (s *service) StopHook(ctx context.Context, request dto.StopHookRequest) (dto.StopHookResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)

	if vErr := validator.ValidateStopHookRequest(request); vErr != nil {
		return dto.StopHookResponse{}, vErr
	}

	return s.collectEventScores(ctx, request.SessionID, "", request.StopHookActive)
}

func (s *service) SubagentStopHook(ctx context.Context, request dto.SubagentStopHookRequest) (dto.StopHookResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.AgentID = normalization.Text(request.AgentID)

	if vErr := validator.ValidateSubagentStopHookRequest(request); vErr != nil {
		return dto.StopHookResponse{}, vErr
	}

	return s.collectEventScores(ctx, request.SessionID, request.AgentID, request.StopHookActive)
}

func (s *service) SessionEndHook(ctx context.Context, request dto.SessionEndHookRequest) (dto.SessionEndHookResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)

	if vErr := validator.ValidateSessionEndHookRequest(request); vErr != nil {
		return dto.SessionEndHookResponse{}, vErr
	}

	ctx = context.WithoutCancel(ctx)

	if _, err := s.linkSessionToProject(ctx, request.SessionID); err != nil {
		return dto.SessionEndHookResponse{}, err
	}

	unscoredAgentIDs := set.NewHashSet[string]()
	for offset := uint(0); ; offset += eventsPageSize {
		events, err := s.repository.GetEvents(ctx, repository.GetEventsParams{
			SessionID: request.SessionID,
			Status:    repository.StatusEventProcessCompleted,
			Offset:    offset,
			Limit:     eventsPageSize,
		})
		if err != nil {
			return dto.SessionEndHookResponse{}, err
		}
		for _, event := range events {
			unscoredAgentIDs.Add(event.AgentID)
		}
		if len(events) < eventsPageSize {
			break
		}
	}

	rejectedScores := []string{}
	for _, agentID := range unscoredAgentIDs.Items() {
		rejected, err := s.saveEventScores(ctx, request.SessionID, agentID)
		if err != nil {
			return dto.SessionEndHookResponse{}, err
		}
		rejectedScores = append(rejectedScores, rejected...)
	}

	if err := s.repository.CompleteSessionInformation(ctx, request.SessionID); err != nil {
		return dto.SessionEndHookResponse{}, err
	}
	if err := s.publishScoredEvents(ctx, request.SessionID, nil); err != nil {
		return dto.SessionEndHookResponse{}, err
	}
	return dto.SessionEndHookResponse{RejectedScores: rejectedScores}, nil
}

func (s *service) ModelUsageHook(ctx context.Context, request dto.ModelUsageHookRequest) (dto.ModelUsageHookResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.ParentSessionID = normalization.Text(request.ParentSessionID)
	request.Directory = normalization.Directory(request.Directory)
	for i := range request.Answers {
		answer := &request.Answers[i]
		answer.AnswerID = normalization.Text(answer.AnswerID)
		answer.AgentID = normalization.Text(answer.AgentID)
		answer.TurnID = normalization.Text(answer.TurnID)
		answer.Model = normalization.Text(answer.Model)
		answer.Effort = normalization.Text(answer.Effort)
		answer.AnsweredAt = normalization.Timestamp(answer.AnsweredAt)
	}

	if vErr := validator.ValidateModelUsageHookRequest(request); vErr != nil {
		return dto.ModelUsageHookResponse{}, vErr
	}

	ctx = context.WithoutCancel(ctx)

	projectID, err := s.linkSessionToProject(ctx, request.SessionID)
	if err != nil {
		return dto.ModelUsageHookResponse{}, err
	}
	events := make([]repository.Event, 0, len(request.Answers))
	for _, answer := range request.Answers {
		events = append(events, repository.Event{
			SessionID:        request.SessionID,
			ParentSessionID:  request.ParentSessionID,
			Agent:            request.Agent,
			ProjectID:        projectID,
			WorkingDirectory: request.Directory,
			AgentID:          answer.AgentID,
			TurnID:           answer.TurnID,
			Type:             enums.ModelResponseType,
			ExternalID:       answer.AnswerID,
			Model:            answer.Model,
			Effort:           answer.Effort,
			InputTokens:      answer.InputTokens,
			OutputTokens:     answer.OutputTokens,
			CacheReadTokens:  answer.CacheReadTokens,
			CacheWriteTokens: answer.CacheWriteTokens,
			StartedAt:        answer.AnsweredAt,
		})
	}
	created, err := s.repository.CreateMissingEvents(ctx, events)
	if err != nil {
		return dto.ModelUsageHookResponse{}, err
	}
	if err := s.publishScoredEvents(ctx, request.SessionID, nil); err != nil {
		return dto.ModelUsageHookResponse{}, err
	}
	return dto.ModelUsageHookResponse{NewAnswers: created}, nil
}

func (s *service) GetEventByID(ctx context.Context, request dto.GetEventByIDRequest) (dto.GetEventByIDResponse, error) {
	request.EventID = normalization.Text(request.EventID)

	if vErr := validator.ValidateGetEventByIDRequest(request); vErr != nil {
		return dto.GetEventByIDResponse{}, vErr
	}

	event, err := s.repository.GetEventByID(ctx, request.EventID)
	if err != nil {
		return dto.GetEventByIDResponse{}, err
	}
	return dto.GetEventByIDResponse{
		EventID:              event.ID,
		SessionID:            event.SessionID,
		ParentSessionID:      event.ParentSessionID,
		Agent:                event.Agent,
		ProjectID:            event.ProjectID,
		WorkingDirectory:     event.WorkingDirectory,
		AgentID:              event.AgentID,
		TurnID:               event.TurnID,
		Type:                 event.Type,
		Name:                 event.Name,
		ExternalID:           event.ExternalID,
		Input:                event.Input,
		Output:               event.Output,
		TimeTakenMs:          event.TimeTakenMs,
		IsSuccessful:         event.IsSuccessful,
		InitialRemarks:       event.InitialRemarks,
		FinalRemarks:         event.FinalRemarks,
		UsefulnessPercentage: event.UsefulnessPercentage,
		Goal:                 event.Goal,
		Model:                event.Model,
		Effort:               event.Effort,
		InputTokens:          event.InputTokens,
		OutputTokens:         event.OutputTokens,
		CacheReadTokens:      event.CacheReadTokens,
		CacheWriteTokens:     event.CacheWriteTokens,
		CostUSD:              event.CostUSD,
		StartedAt:            event.StartedAt,
		CreatedAt:            event.CreatedAt,
		UpdatedAt:            event.UpdatedAt,
		Status:               string(event.Status),
	}, nil
}

func (s *service) GetEventsByIDs(ctx context.Context, request dto.GetEventsByIDsRequest) (dto.GetEventsByIDsResponse, error) {
	eventIDs := make([]string, 0, len(request.EventIDs))
	for _, eventID := range request.EventIDs {
		eventIDs = append(eventIDs, normalization.Text(eventID))
	}
	request.EventIDs = eventIDs

	if vErr := validator.ValidateGetEventsByIDsRequest(request); vErr != nil {
		return dto.GetEventsByIDsResponse{}, vErr
	}

	events, err := s.repository.GetPublishedEvents(ctx, repository.GetPublishedEventsParams{
		IDs:           request.EventIDs,
		WithoutOutput: request.WithoutOutput,
	})
	if err != nil {
		return dto.GetEventsByIDsResponse{}, err
	}

	published := make([]dto.PublishedEvent, 0, len(events))
	for _, event := range events {
		published = append(published, dto.PublishedEvent{
			ID:                   event.ID,
			SessionID:            event.SessionID,
			ParentSessionID:      event.ParentSessionID,
			Agent:                event.Agent,
			ProjectID:            event.ProjectID,
			WorkingDirectory:     event.WorkingDirectory,
			AgentID:              event.AgentID,
			TurnID:               event.TurnID,
			Type:                 event.Type,
			Name:                 event.Name,
			ExternalID:           event.ExternalID,
			Input:                event.Input,
			Output:               event.Output,
			TimeTakenMs:          event.TimeTakenMs,
			IsSuccessful:         event.IsSuccessful,
			InitialRemarks:       event.InitialRemarks,
			FinalRemarks:         event.FinalRemarks,
			UsefulnessPercentage: event.UsefulnessPercentage,
			Goal:                 event.Goal,
			Model:                event.Model,
			Effort:               event.Effort,
			InputTokens:          event.InputTokens,
			OutputTokens:         event.OutputTokens,
			CacheReadTokens:      event.CacheReadTokens,
			CacheWriteTokens:     event.CacheWriteTokens,
			CostUSD:              event.CostUSD,
			StartedAt:            event.StartedAt,
			CreatedAt:            event.CreatedAt,
			UpdatedAt:            event.UpdatedAt,
			Status:               string(event.Status),
		})
	}
	return dto.GetEventsByIDsResponse{Events: published}, nil
}

func (s *service) GetEventsBySessionID(ctx context.Context, request dto.GetEventsBySessionIDRequest) (dto.GetEventsBySessionIDResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)

	if vErr := validator.ValidateGetEventsBySessionIDRequest(request); vErr != nil {
		return dto.GetEventsBySessionIDResponse{}, vErr
	}

	events, err := s.repository.GetEvents(ctx, repository.GetEventsParams{
		SessionID: request.SessionID,
		Offset:    request.Offset,
		Limit:     request.Limit,
	})
	if err != nil {
		return dto.GetEventsBySessionIDResponse{}, err
	}

	summaries := make([]dto.EventSummary, 0, len(events))
	for _, event := range events {
		input, err := s.shortenInput(event.Input)
		if err != nil {
			return dto.GetEventsBySessionIDResponse{}, err
		}
		summaries = append(summaries, dto.EventSummary{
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
		})
	}
	return dto.GetEventsBySessionIDResponse{Events: summaries}, nil
}

func (s *service) Close() error {
	return errors.Join(s.analysisWingClient.Close(), s.intelligenceWingClient.Close(), s.l1Cache.Close(), s.l2Cache.Close(), s.repository.Close())
}
