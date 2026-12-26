package service

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/exploration"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/normalization"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/validator"
)

const (
	maxFacetValues   = 20
	maxSeries        = 7
	maxOrderedCalls  = 300_000
	defaultFlowDepth = 5
)

var (
	facetFields  = []enums.CallField{enums.ResultField, enums.ToolField, enums.TargetField, enums.TypeField, enums.ModelField, enums.EffortField, enums.ProjectField, enums.AgentField}
	heatmapLimit = []uint64{10, 30, 100, 300, 1_000, 3_000, 10_000, 30_000, 60_000, 300_000}
)

func (s *service) SearchCalls(ctx context.Context, request dto.SearchCallsRequest) (dto.SearchCallsResponse, error) {
	if vErr := validator.ValidateSearchCallsRequest(request); vErr != nil {
		return dto.SearchCallsResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.SearchCallsResponse{}, err
	}
	total, err := s.repository.CountCalls(ctx, filter)
	if err != nil {
		return dto.SearchCallsResponse{}, err
	}
	facts, err := s.repository.SearchCalls(ctx, repository.SearchCallsParams{Filter: filter, Order: request.Order, Offset: request.Offset, Limit: request.Limit})
	if err != nil {
		return dto.SearchCallsResponse{}, err
	}

	response := dto.SearchCallsResponse{Calls: make([]dto.Fact, 0, len(facts)), Total: total}
	for _, fact := range facts {
		response.Calls = append(response.Calls, dto.Fact{
			EventID:              fact.EventID,
			SessionID:            fact.SessionID,
			ParentSessionID:      fact.ParentSessionID,
			TurnID:               fact.TurnID,
			Agent:                fact.Agent,
			AgentID:              fact.AgentID,
			StartedAgentID:       fact.StartedAgentID,
			ProjectID:            fact.ProjectID,
			Tool:                 fact.Tool,
			Type:                 enums.Type(fact.Type),
			Target:               fact.Target,
			InputHash:            fact.InputHash,
			OutputHash:           fact.OutputHash,
			StartedAt:            utils.MicrosecondsToTimestamp(fact.StartedAtUs),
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

func (s *service) GetFacets(ctx context.Context, request dto.GetFacetsRequest) (dto.GetFacetsResponse, error) {
	if vErr := validator.ValidateGetFacetsRequest(request); vErr != nil {
		return dto.GetFacetsResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.GetFacetsResponse{}, err
	}

	fields := request.Fields
	if len(fields) == 0 {
		fields = facetFields
	}
	facets, problems := make([]dto.Facet, len(fields)), make([]error, len(fields))
	var loading sync.WaitGroup
	for i, field := range fields {
		loading.Go(func() {
			values, err := s.repository.GetFacet(ctx, repository.GetFacetParams{Filter: filter, Field: field, Limit: maxFacetValues})
			problems[i] = err
			facets[i] = dto.Facet{Field: field, Values: make([]dto.FacetValue, 0, len(values))}
			for _, value := range values {
				facets[i].Values = append(facets[i].Values, dto.FacetValue(value))
			}
		})
	}
	loading.Wait()
	for _, err := range problems {
		if err != nil {
			return dto.GetFacetsResponse{}, err
		}
	}
	return dto.GetFacetsResponse{Facets: facets}, nil
}

func (s *service) GetSummary(ctx context.Context, request dto.GetSummaryRequest) (dto.GetSummaryResponse, error) {
	if vErr := validator.ValidateGetSummaryRequest(request); vErr != nil {
		return dto.GetSummaryResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.GetSummaryResponse{}, err
	}
	filters := []repository.CallFilter{filter}
	if filter.FromUs > 0 && filter.ToUs > 0 {
		previous := filter
		previous.FromUs, previous.ToUs = max(2*filter.FromUs-filter.ToUs, 1), filter.FromUs
		filters = append(filters, previous)
	}
	summaries, problems := make([]dto.Summary, len(filters)), make([]error, len(filters))
	var loading sync.WaitGroup
	for i, filter := range filters {
		loading.Go(func() {
			numbers, err := s.repository.GetNumbers(ctx, filter)
			problems[i] = err
			summaries[i] = dto.Summary{Sessions: numbers.Sessions, Numbers: dto.CallNumbers(numbers.CallNumbers)}
		})
	}
	loading.Wait()
	if err := errors.Join(problems...); err != nil {
		return dto.GetSummaryResponse{}, err
	}
	response := dto.GetSummaryResponse{Current: summaries[0]}
	if len(summaries) == 2 {
		response.Previous = &summaries[1]
	}
	return response, nil
}

func (s *service) GetSeries(ctx context.Context, request dto.GetSeriesRequest) (dto.GetSeriesResponse, error) {
	if vErr := validator.ValidateGetSeriesRequest(request); vErr != nil {
		return dto.GetSeriesResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.GetSeriesResponse{}, err
	}
	bucketUs, startsAt := s.splitTime(filter, request.Buckets)
	rows, err := s.repository.GetSeries(ctx, repository.GetSeriesParams{Filter: filter, GroupBy: request.GroupBy, BucketUs: bucketUs})
	if err != nil {
		return dto.GetSeriesResponse{}, err
	}

	totals := map[string]uint64{}
	for _, row := range rows {
		totals[row.Name] += row.Calls
	}
	names := make([]string, 0, len(totals))
	for name := range totals {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(totals[b], totals[a]), strings.Compare(a, b))
	})
	if len(names) == 0 && request.GroupBy == "" {
		names = append(names, "")
	}

	response := dto.GetSeriesResponse{StartsAt: startsAt, Series: []dto.Series{}}
	positions := map[string]int{}
	for i, name := range names {
		position := min(i, maxSeries)
		positions[name] = position
		if position == len(response.Series) {
			response.Series = append(response.Series, dto.Series{Name: name, Numbers: make([]dto.CallNumbers, len(startsAt))})
		}
		if position == maxSeries {
			response.Series[position].Name, response.Series[position].IsOther = "", true
		}
	}
	for _, row := range rows {
		sum := &response.Series[positions[row.Name]].Numbers[row.Bucket]
		sum.Calls += row.Calls
		sum.FailedCalls += row.FailedCalls
		sum.ScoredCalls += row.ScoredCalls
		sum.UnhelpfulCalls += row.UnhelpfulCalls
		sum.TotalUsefulness += row.TotalUsefulness
		sum.TotalMs += row.TotalMs
		sum.WastedMs += row.WastedMs
		sum.InputTokens += row.InputTokens
		sum.OutputTokens += row.OutputTokens
		sum.CacheReadTokens += row.CacheReadTokens
		sum.CacheWriteTokens += row.CacheWriteTokens
	}
	return response, nil
}

func (s *service) GetDurations(ctx context.Context, request dto.GetDurationsRequest) (dto.GetDurationsResponse, error) {
	if vErr := validator.ValidateGetDurationsRequest(request); vErr != nil {
		return dto.GetDurationsResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.GetDurationsResponse{}, err
	}
	bucketUs, startsAt := s.splitTime(filter, request.Buckets)
	rows, err := s.repository.GetDurations(ctx, repository.GetSeriesParams{Filter: filter, BucketUs: bucketUs})
	if err != nil {
		return dto.GetDurationsResponse{}, err
	}
	response := dto.GetDurationsResponse{StartsAt: startsAt, Durations: make([]*dto.Duration, len(startsAt))}
	for _, row := range rows {
		response.Durations[row.Bucket] = &dto.Duration{Calls: row.Calls, P50Ms: row.P50Ms, P75Ms: row.P75Ms, P95Ms: row.P95Ms, P99Ms: row.P99Ms, MaxMs: row.MaxMs}
	}
	return response, nil
}

func (s *service) GetHeatmap(ctx context.Context, request dto.GetHeatmapRequest) (dto.GetHeatmapResponse, error) {
	if vErr := validator.ValidateGetHeatmapRequest(request); vErr != nil {
		return dto.GetHeatmapResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.GetHeatmapResponse{}, err
	}
	bucketUs, startsAt := s.splitTime(filter, request.Buckets)
	rows, err := s.repository.GetHeatmap(ctx, repository.GetHeatmapParams{Filter: filter, BucketUs: bucketUs, BandsMs: heatmapLimit})
	if err != nil {
		return dto.GetHeatmapResponse{}, err
	}
	response := dto.GetHeatmapResponse{StartsAt: startsAt, LimitsMs: heatmapLimit, Calls: make([][]uint64, len(startsAt))}
	for i := range response.Calls {
		response.Calls[i] = make([]uint64, len(heatmapLimit)+1)
	}
	for _, row := range rows {
		response.Calls[row.Bucket][row.Band] = row.Calls
	}
	return response, nil
}

func (s *service) GetTools(ctx context.Context, request dto.GetToolsRequest) (dto.GetToolsResponse, error) {
	if vErr := validator.ValidateGetToolsRequest(request); vErr != nil {
		return dto.GetToolsResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.GetToolsResponse{}, err
	}
	params := repository.GetToolNumbersParams{Filter: filter, ByTarget: request.ByTarget}
	var numbers []repository.ToolRow
	var times []repository.ToolTime
	var numbersErr, timesErr error
	var loading sync.WaitGroup
	loading.Go(func() { numbers, numbersErr = s.repository.GetToolNumbers(ctx, params) })
	if !request.WithoutDuration {
		loading.Go(func() { times, timesErr = s.repository.GetToolTimes(ctx, params) })
	}
	loading.Wait()
	if err := errors.Join(numbersErr, timesErr); err != nil {
		return dto.GetToolsResponse{}, err
	}

	type key struct{ tool, target string }
	timesOf := map[key][]uint64{}
	for _, time := range times {
		timesOf[key{time.Tool, time.Target}] = append(timesOf[key{time.Tool, time.Target}], time.TimeTakenMs)
	}
	response := dto.GetToolsResponse{Tools: make([]dto.ToolNumbers, 0, len(numbers))}
	for _, row := range numbers {
		response.Tools = append(response.Tools, dto.ToolNumbers{
			Tool:     row.Tool,
			Target:   row.Target,
			Numbers:  dto.CallNumbers(row.CallNumbers),
			Duration: s.durationOf(timesOf[key{row.Tool, row.Target}]),
		})
	}
	return response, nil
}

func (s *service) ComputeFunnel(ctx context.Context, request dto.ComputeFunnelRequest) (dto.ComputeFunnelResponse, error) {
	for i, step := range request.Steps {
		request.Steps[i].Tool = normalization.Text(step.Tool)
		request.Steps[i].Target = normalization.Text(step.Target)
		request.Steps[i].Type = normalization.Text(step.Type)
	}
	if vErr := validator.ValidateComputeFunnelRequest(request); vErr != nil {
		return dto.ComputeFunnelResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.ComputeFunnelResponse{}, err
	}
	ordered, err := s.repository.GetOrderedCalls(ctx, repository.GetOrderedCallsParams{Filter: filter, Limit: maxOrderedCalls + 1})
	if err != nil {
		return dto.ComputeFunnelResponse{}, err
	}
	calls, isLimited := s.readCalls(ordered)
	steps := make([]exploration.FunnelStep, 0, len(request.Steps))
	for _, step := range request.Steps {
		steps = append(steps, exploration.FunnelStep(step))
	}
	result := exploration.ComputeFunnel(exploration.FunnelParams{Calls: calls, Steps: steps, Scope: cmp.Or(request.Scope, enums.TaskScope)})

	response := dto.ComputeFunnelResponse{
		Considered:       result.Considered,
		IsLimited:        isLimited,
		Steps:            make([]dto.FunnelStepResult, 0, len(result.Steps)),
		FinishedExamples: s.toExamples(result.FinishedExamples),
		Models:           make([]dto.FunnelGroup, 0, len(result.Models)),
	}
	for _, step := range result.Steps {
		response.Steps = append(response.Steps, dto.FunnelStepResult{
			Reached:              step.Reached,
			Stopped:              step.Stopped,
			MedianMsFromPrevious: step.MedianMsFromPrevious,
			P90MsFromPrevious:    step.P90MsFromPrevious,
			StoppedExamples:      s.toExamples(step.StoppedExamples),
		})
	}
	for _, model := range result.Models {
		response.Models = append(response.Models, dto.FunnelGroup(model))
	}
	return response, nil
}

func (s *service) GetFlow(ctx context.Context, request dto.GetFlowRequest) (dto.GetFlowResponse, error) {
	request.StartCall = normalization.Text(request.StartCall)
	if vErr := validator.ValidateGetFlowRequest(request); vErr != nil {
		return dto.GetFlowResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.GetFlowResponse{}, err
	}
	ordered, err := s.repository.GetOrderedCalls(ctx, repository.GetOrderedCallsParams{Filter: filter, Limit: maxOrderedCalls + 1})
	if err != nil {
		return dto.GetFlowResponse{}, err
	}
	calls, isLimited := s.readCalls(ordered)
	result := exploration.ComputeFlow(exploration.FlowParams{Calls: calls, StartCall: request.StartCall, Depth: int(cmp.Or(request.Depth, defaultFlowDepth)), KeepRepeats: request.KeepRepeats})

	response := dto.GetFlowResponse{Tasks: result.Tasks, IsLimited: isLimited, Nodes: make([]dto.FlowNode, 0, len(result.Nodes)), Links: make([]dto.FlowLink, 0, len(result.Links))}
	for _, node := range result.Nodes {
		response.Nodes = append(response.Nodes, dto.FlowNode(node))
	}
	for _, link := range result.Links {
		response.Links = append(response.Links, dto.FlowLink{Step: link.Step, From: link.From, To: link.To, Tasks: link.Tasks, Examples: s.toExamples(link.Examples)})
	}
	return response, nil
}

func (s *service) SearchSessions(ctx context.Context, request dto.SearchSessionsRequest) (dto.SearchSessionsResponse, error) {
	if vErr := validator.ValidateSearchSessionsRequest(request); vErr != nil {
		return dto.SearchSessionsResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.SearchSessionsResponse{}, err
	}
	sessions, total, err := s.repository.SearchSessions(ctx, repository.SearchSessionsParams{Filter: filter, Order: request.Order, Offset: request.Offset, Limit: request.Limit})
	if err != nil {
		return dto.SearchSessionsResponse{}, err
	}
	response := dto.SearchSessionsResponse{Sessions: make([]dto.FoundSession, 0, len(sessions)), Total: total}
	for _, session := range sessions {
		response.Sessions = append(response.Sessions, dto.FoundSession{
			SessionID:  session.SessionID,
			Goal:       session.Goal,
			ProjectIDs: session.ProjectIDs,
			Models:     slices.DeleteFunc(session.Models, func(model string) bool { return model == "" }),
			Agents:     session.Agents,
			StartedAt:  utils.MicrosecondsToTimestamp(session.StartedAtUs),
			EndedAt:    utils.MicrosecondsToTimestamp(session.EndedAtUs),
			Tasks:      session.Tasks,
			Numbers:    dto.CallNumbers(session.CallNumbers),
		})
	}
	return response, nil
}

func (s *service) SearchFindings(ctx context.Context, request dto.SearchFindingsRequest) (dto.SearchFindingsResponse, error) {
	if vErr := validator.ValidateSearchFindingsRequest(request); vErr != nil {
		return dto.SearchFindingsResponse{}, vErr
	}
	filter, err := s.readFilter(request.Filter)
	if err != nil {
		return dto.SearchFindingsResponse{}, err
	}
	findings, err := s.repository.SearchFindings(ctx, repository.SearchFindingsParams{Filter: filter, Offset: request.Offset, Limit: request.Limit})
	if err != nil {
		return dto.SearchFindingsResponse{}, err
	}
	findingIDs := make([]string, 0, len(findings))
	for _, finding := range findings {
		findingIDs = append(findingIDs, finding.ID)
	}
	found, err := s.repository.GetFindingAgents(ctx, findingIDs)
	if err != nil {
		return dto.SearchFindingsResponse{}, err
	}
	agents := map[string][]string{}
	for _, agent := range found {
		agents[agent.FindingID] = append(agents[agent.FindingID], agent.Agent)
	}
	response := dto.SearchFindingsResponse{Findings: make([]dto.FoundFinding, 0, len(findings))}
	for _, finding := range findings {
		response.Findings = append(response.Findings, dto.FoundFinding{
			Finding: dto.Finding{
				FindingID:   finding.ID,
				Rule:        finding.Rule,
				SessionID:   finding.SessionID,
				ProjectID:   finding.ProjectID,
				Subject:     finding.Subject,
				Message:     finding.Message,
				Suggestion:  finding.Suggestion,
				WastedMs:    finding.WastedMs,
				EventIDs:    finding.EventIDs,
				Models:      finding.Models,
				IsDismissed: finding.IsDismissed,
			},
			Agents: append([]string{}, agents[finding.ID]...),
		})
	}
	return response, nil
}
