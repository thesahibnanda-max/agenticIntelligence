package service

import (
	"context"

	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/normalization"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/validator"
)

func (s *service) GetAnalysisSessions(ctx context.Context, request dto.GetAnalysisSessionsRequest) (dto.GetAnalysisSessionsResponse, error) {
	request.ProjectID = normalization.Text(request.ProjectID)
	request.Model = normalization.Text(request.Model)

	if vErr := validator.ValidateGetAnalysisSessionsRequest(request); vErr != nil {
		return dto.GetAnalysisSessionsResponse{}, vErr
	}

	result, err := s.analysisWingClient.GetSessions(ctx, analysisWingClient.GetSessionsRequest{
		ProjectID: request.ProjectID,
		Model:     request.Model,
		Offset:    request.Offset,
		Limit:     request.Limit,
	})
	if err != nil {
		return dto.GetAnalysisSessionsResponse{}, err
	}
	projectNames, err := s.projectNames(ctx)
	if err != nil {
		return dto.GetAnalysisSessionsResponse{}, err
	}

	response := dto.GetAnalysisSessionsResponse{Sessions: make([]dto.AnalysisSession, 0, len(result.Sessions))}
	for _, session := range result.Sessions {
		projects := make([]dto.AnalysisProject, 0, len(session.ProjectIDs))
		for _, projectID := range session.ProjectIDs {
			projects = append(projects, dto.AnalysisProject{ID: projectID, Name: projectNames[projectID]})
		}
		models := make([]dto.AnalysisModelStats, 0, len(session.Models))
		for _, model := range session.Models {
			models = append(models, dto.AnalysisModelStats(model))
		}
		tools := make([]dto.AnalysisToolStats, 0, len(session.Tools))
		for _, tool := range session.Tools {
			tools = append(tools, dto.AnalysisToolStats(tool))
		}
		response.Sessions = append(response.Sessions, dto.AnalysisSession{
			SessionID:         session.SessionID,
			Projects:          projects,
			StartedAt:         session.StartedAt,
			EndedAt:           session.EndedAt,
			Calls:             session.Calls,
			FailedCalls:       session.FailedCalls,
			ScoredCalls:       session.ScoredCalls,
			AverageUsefulness: session.AverageUsefulness,
			ActiveMs:          session.ActiveMs,
			WastedMs:          session.WastedMs,
			Subagents:         session.Subagents,
			Tools:             tools,
			Models:            models,
		})
	}
	return response, nil
}

func (s *service) GetAnalysisSessionByID(ctx context.Context, request dto.GetAnalysisSessionByIDRequest) (dto.GetAnalysisSessionByIDResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)

	if vErr := validator.ValidateGetAnalysisSessionByIDRequest(request); vErr != nil {
		return dto.GetAnalysisSessionByIDResponse{}, vErr
	}

	result, err := s.analysisWingClient.GetSessionByID(ctx, analysisWingClient.GetSessionByIDRequest{SessionID: request.SessionID})
	if err != nil {
		return dto.GetAnalysisSessionByIDResponse{}, err
	}
	projectNames, err := s.projectNames(ctx)
	if err != nil {
		return dto.GetAnalysisSessionByIDResponse{}, err
	}

	response := dto.GetAnalysisSessionByIDResponse{Findings: make([]dto.AnalysisFinding, 0, len(result.Findings))}
	if session := result.Session; session != nil {
		projects := make([]dto.AnalysisProject, 0, len(session.ProjectIDs))
		for _, projectID := range session.ProjectIDs {
			projects = append(projects, dto.AnalysisProject{ID: projectID, Name: projectNames[projectID]})
		}
		models := make([]dto.AnalysisModelStats, 0, len(session.Models))
		for _, model := range session.Models {
			models = append(models, dto.AnalysisModelStats(model))
		}
		tools := make([]dto.AnalysisToolStats, 0, len(session.Tools))
		for _, tool := range session.Tools {
			tools = append(tools, dto.AnalysisToolStats(tool))
		}
		response.Session = &dto.AnalysisSession{
			SessionID:         session.SessionID,
			Projects:          projects,
			StartedAt:         session.StartedAt,
			EndedAt:           session.EndedAt,
			Calls:             session.Calls,
			FailedCalls:       session.FailedCalls,
			ScoredCalls:       session.ScoredCalls,
			AverageUsefulness: session.AverageUsefulness,
			ActiveMs:          session.ActiveMs,
			WastedMs:          session.WastedMs,
			Subagents:         session.Subagents,
			Tools:             tools,
			Models:            models,
		}
	}
	for _, finding := range result.Findings {
		response.Findings = append(response.Findings, dto.AnalysisFinding{
			FindingID:   finding.FindingID,
			Rule:        finding.Rule,
			SessionID:   finding.SessionID,
			ProjectID:   finding.ProjectID,
			ProjectName: projectNames[finding.ProjectID],
			Subject:     finding.Subject,
			Message:     finding.Message,
			Suggestion:  finding.Suggestion,
			WastedMs:    finding.WastedMs,
			EventIDs:    finding.EventIDs,
			Models:      finding.Models,
			IsDismissed: finding.IsDismissed,
		})
	}
	return response, nil
}

func (s *service) GetAnalysisSessionFacts(ctx context.Context, request dto.GetAnalysisSessionFactsRequest) (dto.GetAnalysisSessionFactsResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.Model = normalization.Text(request.Model)

	if vErr := validator.ValidateGetAnalysisSessionFactsRequest(request); vErr != nil {
		return dto.GetAnalysisSessionFactsResponse{}, vErr
	}

	result, err := s.analysisWingClient.GetSessionFacts(ctx, analysisWingClient.GetSessionFactsRequest{
		SessionID: request.SessionID,
		Model:     request.Model,
		Offset:    request.Offset,
		Limit:     request.Limit,
	})
	if err != nil {
		return dto.GetAnalysisSessionFactsResponse{}, err
	}
	projectNames, err := s.projectNames(ctx)
	if err != nil {
		return dto.GetAnalysisSessionFactsResponse{}, err
	}

	response := dto.GetAnalysisSessionFactsResponse{Facts: make([]dto.AnalysisFact, 0, len(result.Facts))}
	for _, fact := range result.Facts {
		response.Facts = append(response.Facts, dto.AnalysisFact{
			EventID:              fact.EventID,
			SessionID:            fact.SessionID,
			ParentSessionID:      fact.ParentSessionID,
			TurnID:               fact.TurnID,
			Agent:                fact.Agent,
			AgentID:              fact.AgentID,
			StartedAgentID:       fact.StartedAgentID,
			ProjectID:            fact.ProjectID,
			ProjectName:          projectNames[fact.ProjectID],
			Tool:                 fact.Tool,
			Type:                 enums.Type(fact.Type),
			Target:               fact.Target,
			InputHash:            fact.InputHash,
			OutputHash:           fact.OutputHash,
			StartedAt:            fact.StartedAt,
			TimeTakenMs:          fact.TimeTakenMs,
			IsSuccessful:         fact.IsSuccessful,
			UsefulnessPercentage: fact.UsefulnessPercentage,
			Goal:                 fact.Goal,
			Model:                fact.Model,
			Effort:               fact.Effort,
			OnlyReads:            fact.OnlyReads,
			InputTokens:          fact.InputTokens,
			OutputTokens:         fact.OutputTokens,
			CacheReadTokens:      fact.CacheReadTokens,
			CacheWriteTokens:     fact.CacheWriteTokens,
		})
	}
	return response, nil
}

func (s *service) GetAnalysisFindings(ctx context.Context, request dto.GetAnalysisFindingsRequest) (dto.GetAnalysisFindingsResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.ProjectID = normalization.Text(request.ProjectID)
	request.Rule = normalization.Text(request.Rule)
	request.Model = normalization.Text(request.Model)

	if vErr := validator.ValidateGetAnalysisFindingsRequest(request); vErr != nil {
		return dto.GetAnalysisFindingsResponse{}, vErr
	}

	result, err := s.analysisWingClient.GetFindings(ctx, analysisWingClient.GetFindingsRequest{
		SessionID:        request.SessionID,
		ProjectID:        request.ProjectID,
		Rule:             request.Rule,
		Model:            request.Model,
		IncludeDismissed: request.IncludeDismissed,
		Offset:           request.Offset,
		Limit:            request.Limit,
	})
	if err != nil {
		return dto.GetAnalysisFindingsResponse{}, err
	}
	projectNames, err := s.projectNames(ctx)
	if err != nil {
		return dto.GetAnalysisFindingsResponse{}, err
	}

	response := dto.GetAnalysisFindingsResponse{Findings: make([]dto.AnalysisFinding, 0, len(result.Findings))}
	for _, finding := range result.Findings {
		response.Findings = append(response.Findings, dto.AnalysisFinding{
			FindingID:   finding.FindingID,
			Rule:        finding.Rule,
			SessionID:   finding.SessionID,
			ProjectID:   finding.ProjectID,
			ProjectName: projectNames[finding.ProjectID],
			Subject:     finding.Subject,
			Message:     finding.Message,
			Suggestion:  finding.Suggestion,
			WastedMs:    finding.WastedMs,
			EventIDs:    finding.EventIDs,
			Models:      finding.Models,
			IsDismissed: finding.IsDismissed,
		})
	}
	return response, nil
}

func (s *service) DismissAnalysisFinding(ctx context.Context, request dto.DismissAnalysisFindingRequest) (dto.DismissAnalysisFindingResponse, error) {
	request.FindingID = normalization.Text(request.FindingID)

	if vErr := validator.ValidateDismissAnalysisFindingRequest(request); vErr != nil {
		return dto.DismissAnalysisFindingResponse{}, vErr
	}

	result, err := s.analysisWingClient.DismissFinding(ctx, analysisWingClient.DismissFindingRequest{FindingID: request.FindingID})
	if err != nil {
		return dto.DismissAnalysisFindingResponse{}, err
	}
	return dto.DismissAnalysisFindingResponse{Dismissed: result.Dismissed}, nil
}

func (s *service) GetAnalysisModels(ctx context.Context, request dto.GetAnalysisModelsRequest) (dto.GetAnalysisModelsResponse, error) {
	request.ProjectID = normalization.Text(request.ProjectID)

	if vErr := validator.ValidateGetAnalysisModelsRequest(request); vErr != nil {
		return dto.GetAnalysisModelsResponse{}, vErr
	}

	result, err := s.analysisWingClient.GetModels(ctx, analysisWingClient.GetModelsRequest{ProjectID: request.ProjectID})
	if err != nil {
		return dto.GetAnalysisModelsResponse{}, err
	}
	projectNames, err := s.projectNames(ctx)
	if err != nil {
		return dto.GetAnalysisModelsResponse{}, err
	}

	response := dto.GetAnalysisModelsResponse{Models: make([]dto.AnalysisModel, 0, len(result.Models))}
	for _, model := range result.Models {
		groups := make([]dto.AnalysisModelGroup, 0, len(model.Groups))
		for _, group := range model.Groups {
			groups = append(groups, dto.AnalysisModelGroup{
				ProjectID:   group.ProjectID,
				ProjectName: projectNames[group.ProjectID],
				Kind:        group.Kind,
				Effort:      group.Effort,
				IsSubagent:  group.IsSubagent,
				Stats:       dto.AnalysisTaskStats(group.Stats),
			})
		}
		response.Models = append(response.Models, dto.AnalysisModel{
			Model:            model.Model,
			Tasks:            model.Tasks,
			Calls:            model.Calls,
			FailedCalls:      model.FailedCalls,
			RepeatedCalls:    model.RepeatedCalls,
			InputTokens:      model.InputTokens,
			OutputTokens:     model.OutputTokens,
			CacheReadTokens:  model.CacheReadTokens,
			CacheWriteTokens: model.CacheWriteTokens,
			Groups:           groups,
		})
	}
	return response, nil
}

func (s *service) CompareAnalysisModels(ctx context.Context, request dto.CompareAnalysisModelsRequest) (dto.CompareAnalysisModelsResponse, error) {
	request.ProjectID = normalization.Text(request.ProjectID)
	request.FirstModel = normalization.Text(request.FirstModel)
	request.SecondModel = normalization.Text(request.SecondModel)

	if vErr := validator.ValidateCompareAnalysisModelsRequest(request); vErr != nil {
		return dto.CompareAnalysisModelsResponse{}, vErr
	}

	result, err := s.analysisWingClient.CompareModels(ctx, analysisWingClient.CompareModelsRequest{
		ProjectID:   request.ProjectID,
		FirstModel:  request.FirstModel,
		SecondModel: request.SecondModel,
	})
	if err != nil {
		return dto.CompareAnalysisModelsResponse{}, err
	}

	response := dto.CompareAnalysisModelsResponse{Comparisons: make([]dto.AnalysisModelComparison, 0, len(result.Comparisons))}
	for _, comparison := range result.Comparisons {
		measures := make([]dto.AnalysisModelMeasure, 0, len(comparison.Measures))
		for _, measure := range comparison.Measures {
			measures = append(measures, dto.AnalysisModelMeasure(measure))
		}
		response.Comparisons = append(response.Comparisons, dto.AnalysisModelComparison{
			Kind:        comparison.Kind,
			Effort:      comparison.Effort,
			IsSubagent:  comparison.IsSubagent,
			Result:      comparison.Result,
			BetterModel: comparison.BetterModel,
			First:       dto.AnalysisTaskStats(comparison.First),
			Second:      dto.AnalysisTaskStats(comparison.Second),
			Measures:    measures,
		})
	}
	return response, nil
}
