package service

import (
	"context"

	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
)

func (s *service) SearchAnalysisCalls(ctx context.Context, request dto.SearchAnalysisCallsRequest) (dto.SearchAnalysisCallsResponse, error) {
	result, err := s.analysisWingClient.SearchCalls(ctx, analysisWingClient.SearchCallsRequest{Filter: analysisWingClient.CallFilter(request.Filter), Order: request.Order, Offset: request.Offset, Limit: request.Limit})
	if err != nil {
		return dto.SearchAnalysisCallsResponse{}, err
	}
	projectNames, err := s.projectNames(ctx)
	if err != nil {
		return dto.SearchAnalysisCallsResponse{}, err
	}
	response := dto.SearchAnalysisCallsResponse{Calls: make([]dto.AnalysisFact, 0, len(result.Calls)), Total: result.Total}
	for _, fact := range result.Calls {
		response.Calls = append(response.Calls, dto.AnalysisFact{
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

func (s *service) GetAnalysisFacets(ctx context.Context, request dto.GetAnalysisFacetsRequest) (dto.GetAnalysisFacetsResponse, error) {
	result, err := s.analysisWingClient.GetFacets(ctx, analysisWingClient.GetFacetsRequest{Filter: analysisWingClient.CallFilter(request.Filter), Fields: request.Fields})
	if err != nil {
		return dto.GetAnalysisFacetsResponse{}, err
	}
	response := dto.GetAnalysisFacetsResponse{Facets: make([]dto.AnalysisFacet, 0, len(result.Facets))}
	for _, facet := range result.Facets {
		values := make([]dto.AnalysisFacetValue, 0, len(facet.Values))
		for _, value := range facet.Values {
			values = append(values, dto.AnalysisFacetValue(value))
		}
		response.Facets = append(response.Facets, dto.AnalysisFacet{Field: facet.Field, Values: values})
	}
	return response, nil
}

func (s *service) GetAnalysisSummary(ctx context.Context, request dto.GetAnalysisSummaryRequest) (dto.GetAnalysisSummaryResponse, error) {
	result, err := s.analysisWingClient.GetSummary(ctx, analysisWingClient.GetSummaryRequest{Filter: analysisWingClient.CallFilter(request.Filter)})
	if err != nil {
		return dto.GetAnalysisSummaryResponse{}, err
	}
	response := dto.GetAnalysisSummaryResponse{Current: dto.AnalysisSummary{Sessions: result.Current.Sessions, Numbers: dto.AnalysisCallNumbers(result.Current.Numbers)}}
	if previous := result.Previous; previous != nil {
		response.Previous = &dto.AnalysisSummary{Sessions: previous.Sessions, Numbers: dto.AnalysisCallNumbers(previous.Numbers)}
	}
	return response, nil
}

func (s *service) GetAnalysisSeries(ctx context.Context, request dto.GetAnalysisSeriesRequest) (dto.GetAnalysisSeriesResponse, error) {
	result, err := s.analysisWingClient.GetSeries(ctx, analysisWingClient.GetSeriesRequest{Filter: analysisWingClient.CallFilter(request.Filter), GroupBy: request.GroupBy, Buckets: request.Buckets})
	if err != nil {
		return dto.GetAnalysisSeriesResponse{}, err
	}
	response := dto.GetAnalysisSeriesResponse{StartsAt: result.StartsAt, Series: make([]dto.AnalysisSeries, 0, len(result.Series))}
	for _, series := range result.Series {
		numbers := make([]dto.AnalysisCallNumbers, 0, len(series.Numbers))
		for _, number := range series.Numbers {
			numbers = append(numbers, dto.AnalysisCallNumbers(number))
		}
		response.Series = append(response.Series, dto.AnalysisSeries{Name: series.Name, IsOther: series.IsOther, Numbers: numbers})
	}
	return response, nil
}

func (s *service) GetAnalysisDurations(ctx context.Context, request dto.GetAnalysisDurationsRequest) (dto.GetAnalysisDurationsResponse, error) {
	result, err := s.analysisWingClient.GetDurations(ctx, analysisWingClient.GetDurationsRequest{Filter: analysisWingClient.CallFilter(request.Filter), Buckets: request.Buckets})
	if err != nil {
		return dto.GetAnalysisDurationsResponse{}, err
	}
	response := dto.GetAnalysisDurationsResponse{StartsAt: result.StartsAt, Durations: make([]*dto.AnalysisDuration, 0, len(result.Durations))}
	for _, duration := range result.Durations {
		response.Durations = append(response.Durations, (*dto.AnalysisDuration)(duration))
	}
	return response, nil
}

func (s *service) GetAnalysisHeatmap(ctx context.Context, request dto.GetAnalysisHeatmapRequest) (dto.GetAnalysisHeatmapResponse, error) {
	result, err := s.analysisWingClient.GetHeatmap(ctx, analysisWingClient.GetHeatmapRequest{Filter: analysisWingClient.CallFilter(request.Filter), Buckets: request.Buckets})
	if err != nil {
		return dto.GetAnalysisHeatmapResponse{}, err
	}
	return dto.GetAnalysisHeatmapResponse(result), nil
}

func (s *service) GetAnalysisTools(ctx context.Context, request dto.GetAnalysisToolsRequest) (dto.GetAnalysisToolsResponse, error) {
	result, err := s.analysisWingClient.GetTools(ctx, analysisWingClient.GetToolsRequest{Filter: analysisWingClient.CallFilter(request.Filter), ByTarget: request.ByTarget, WithoutDuration: request.WithoutDuration})
	if err != nil {
		return dto.GetAnalysisToolsResponse{}, err
	}
	response := dto.GetAnalysisToolsResponse{Tools: make([]dto.AnalysisToolNumbers, 0, len(result.Tools))}
	for _, tool := range result.Tools {
		response.Tools = append(response.Tools, dto.AnalysisToolNumbers{Tool: tool.Tool, Target: tool.Target, Numbers: dto.AnalysisCallNumbers(tool.Numbers), Duration: (*dto.AnalysisDuration)(tool.Duration)})
	}
	return response, nil
}

func (s *service) ComputeAnalysisFunnel(ctx context.Context, request dto.ComputeAnalysisFunnelRequest) (dto.ComputeAnalysisFunnelResponse, error) {
	steps := make([]analysisWingClient.FunnelStep, 0, len(request.Steps))
	for _, step := range request.Steps {
		steps = append(steps, analysisWingClient.FunnelStep(step))
	}
	result, err := s.analysisWingClient.ComputeFunnel(ctx, analysisWingClient.ComputeFunnelRequest{Filter: analysisWingClient.CallFilter(request.Filter), Steps: steps, Scope: request.Scope})
	if err != nil {
		return dto.ComputeAnalysisFunnelResponse{}, err
	}
	response := dto.ComputeAnalysisFunnelResponse{
		Considered:       result.Considered,
		IsLimited:        result.IsLimited,
		Steps:            make([]dto.AnalysisFunnelStepResult, 0, len(result.Steps)),
		FinishedExamples: make([]dto.AnalysisExample, 0, len(result.FinishedExamples)),
		Models:           make([]dto.AnalysisFunnelGroup, 0, len(result.Models)),
	}
	for _, step := range result.Steps {
		examples := make([]dto.AnalysisExample, 0, len(step.StoppedExamples))
		for _, example := range step.StoppedExamples {
			examples = append(examples, dto.AnalysisExample(example))
		}
		response.Steps = append(response.Steps, dto.AnalysisFunnelStepResult{
			Reached:              step.Reached,
			Stopped:              step.Stopped,
			MedianMsFromPrevious: step.MedianMsFromPrevious,
			P90MsFromPrevious:    step.P90MsFromPrevious,
			StoppedExamples:      examples,
		})
	}
	for _, example := range result.FinishedExamples {
		response.FinishedExamples = append(response.FinishedExamples, dto.AnalysisExample(example))
	}
	for _, model := range result.Models {
		response.Models = append(response.Models, dto.AnalysisFunnelGroup(model))
	}
	return response, nil
}

func (s *service) GetAnalysisFlow(ctx context.Context, request dto.GetAnalysisFlowRequest) (dto.GetAnalysisFlowResponse, error) {
	result, err := s.analysisWingClient.GetFlow(ctx, analysisWingClient.GetFlowRequest{Filter: analysisWingClient.CallFilter(request.Filter), StartCall: request.StartCall, Depth: request.Depth, KeepRepeats: request.KeepRepeats})
	if err != nil {
		return dto.GetAnalysisFlowResponse{}, err
	}
	response := dto.GetAnalysisFlowResponse{Tasks: result.Tasks, IsLimited: result.IsLimited, Nodes: make([]dto.AnalysisFlowNode, 0, len(result.Nodes)), Links: make([]dto.AnalysisFlowLink, 0, len(result.Links))}
	for _, node := range result.Nodes {
		response.Nodes = append(response.Nodes, dto.AnalysisFlowNode(node))
	}
	for _, link := range result.Links {
		examples := make([]dto.AnalysisExample, 0, len(link.Examples))
		for _, example := range link.Examples {
			examples = append(examples, dto.AnalysisExample(example))
		}
		response.Links = append(response.Links, dto.AnalysisFlowLink{Step: link.Step, From: link.From, To: link.To, Tasks: link.Tasks, Examples: examples})
	}
	return response, nil
}

func (s *service) SearchAnalysisSessions(ctx context.Context, request dto.SearchAnalysisSessionsRequest) (dto.SearchAnalysisSessionsResponse, error) {
	result, err := s.analysisWingClient.SearchSessions(ctx, analysisWingClient.SearchSessionsRequest{Filter: analysisWingClient.CallFilter(request.Filter), Order: request.Order, Offset: request.Offset, Limit: request.Limit})
	if err != nil {
		return dto.SearchAnalysisSessionsResponse{}, err
	}
	projectNames, err := s.projectNames(ctx)
	if err != nil {
		return dto.SearchAnalysisSessionsResponse{}, err
	}
	response := dto.SearchAnalysisSessionsResponse{Sessions: make([]dto.AnalysisFoundSession, 0, len(result.Sessions)), Total: result.Total}
	for _, session := range result.Sessions {
		projects := make([]dto.AnalysisProject, 0, len(session.ProjectIDs))
		for _, projectID := range session.ProjectIDs {
			projects = append(projects, dto.AnalysisProject{ID: projectID, Name: projectNames[projectID]})
		}
		response.Sessions = append(response.Sessions, dto.AnalysisFoundSession{
			SessionID: session.SessionID,
			Goal:      session.Goal,
			Projects:  projects,
			Models:    session.Models,
			Agents:    session.Agents,
			StartedAt: session.StartedAt,
			EndedAt:   session.EndedAt,
			Tasks:     session.Tasks,
			Numbers:   dto.AnalysisCallNumbers(session.Numbers),
		})
	}
	return response, nil
}

func (s *service) SearchAnalysisFindings(ctx context.Context, request dto.SearchAnalysisFindingsRequest) (dto.SearchAnalysisFindingsResponse, error) {
	result, err := s.analysisWingClient.SearchFindings(ctx, analysisWingClient.SearchFindingsRequest{Filter: analysisWingClient.CallFilter(request.Filter), Offset: request.Offset, Limit: request.Limit})
	if err != nil {
		return dto.SearchAnalysisFindingsResponse{}, err
	}
	projectNames, err := s.projectNames(ctx)
	if err != nil {
		return dto.SearchAnalysisFindingsResponse{}, err
	}
	response := dto.SearchAnalysisFindingsResponse{Findings: make([]dto.AnalysisFoundFinding, 0, len(result.Findings))}
	for _, finding := range result.Findings {
		response.Findings = append(response.Findings, dto.AnalysisFoundFinding{
			AnalysisFinding: dto.AnalysisFinding{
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
			},
			Agents: finding.Agents,
		})
	}
	return response, nil
}
