package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/comparison"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/normalization"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/validator"
)

const (
	defaultLimit       = 20
	maxFindings        = 100
	maxPendingSessions = 1000
	failedSessionDelay = time.Minute
)

type Service interface {
	LoadEvents(ctx context.Context, messages [][]byte) ([][]byte, error)
	HandleEvent(ctx context.Context, message []byte) (err error)
	AnalysePending(ctx context.Context) error
	GetSessions(ctx context.Context, request dto.GetSessionsRequest) (dto.GetSessionsResponse, error)
	GetSessionByID(ctx context.Context, request dto.GetSessionByIDRequest) (dto.GetSessionByIDResponse, error)
	GetSessionFacts(ctx context.Context, request dto.GetSessionFactsRequest) (dto.GetSessionFactsResponse, error)
	GetFindings(ctx context.Context, request dto.GetFindingsRequest) (dto.GetFindingsResponse, error)
	DismissFinding(ctx context.Context, request dto.DismissFindingRequest) (dto.DismissFindingResponse, error)
	GetModels(ctx context.Context, request dto.GetModelsRequest) (dto.GetModelsResponse, error)
	CompareModels(ctx context.Context, request dto.CompareModelsRequest) (dto.CompareModelsResponse, error)
	SearchFindings(ctx context.Context, request dto.SearchFindingsRequest) (dto.SearchFindingsResponse, error)
	SearchSessions(ctx context.Context, request dto.SearchSessionsRequest) (dto.SearchSessionsResponse, error)
	SearchCalls(ctx context.Context, request dto.SearchCallsRequest) (dto.SearchCallsResponse, error)
	GetFacets(ctx context.Context, request dto.GetFacetsRequest) (dto.GetFacetsResponse, error)
	GetSummary(ctx context.Context, request dto.GetSummaryRequest) (dto.GetSummaryResponse, error)
	GetSeries(ctx context.Context, request dto.GetSeriesRequest) (dto.GetSeriesResponse, error)
	GetDurations(ctx context.Context, request dto.GetDurationsRequest) (dto.GetDurationsResponse, error)
	GetHeatmap(ctx context.Context, request dto.GetHeatmapRequest) (dto.GetHeatmapResponse, error)
	GetTools(ctx context.Context, request dto.GetToolsRequest) (dto.GetToolsResponse, error)
	ComputeFunnel(ctx context.Context, request dto.ComputeFunnelRequest) (dto.ComputeFunnelResponse, error)
	GetFlow(ctx context.Context, request dto.GetFlowRequest) (dto.GetFlowResponse, error)
	Close() error
}

type service struct {
	repository repository.Repository
	client     externalFacingServerClient.ExternalFacingServerClient
	analysing  sync.Mutex
}

func NewService(repository repository.Repository, client externalFacingServerClient.ExternalFacingServerClient) Service {
	return &service{repository: repository, client: client}
}

func (s *service) LoadEvents(ctx context.Context, messages [][]byte) ([][]byte, error) {
	eventIDs := make([]string, 0, len(messages))
	positions := map[string][]int{}
	for i, message := range messages {
		queued, err := utils.FromStringOrByteArrayToObject[dto.QueueMessage](message)
		eventID := normalization.Text(queued.EventID)
		if err != nil || eventID == "" {
			continue
		}
		if len(positions[eventID]) == 0 {
			eventIDs = append(eventIDs, eventID)
		}
		positions[eventID] = append(positions[eventID], i)
	}
	loaded := slices.Clone(messages)
	if len(eventIDs) == 0 {
		return loaded, nil
	}

	response, err := s.client.GetEventsByIDs(ctx, externalFacingServerClient.GetEventsByIDsRequest{EventIDs: eventIDs})
	if err != nil {
		return nil, err
	}
	for _, content := range response.Events {
		event, err := utils.FromStringOrByteArrayToObject[dto.EventID]([]byte(content))
		if err != nil {
			return nil, fmt.Errorf("read id of event: %w", err)
		}
		for _, position := range positions[event.ID] {
			loaded[position] = content
		}
	}
	return loaded, nil
}

func (s *service) HandleEvent(ctx context.Context, message []byte) (err error) {
	var event dto.Event
	isSaving := false
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}
		if isSaving {
			err = fmt.Errorf("save event %q: panic: %v", event.ID, recovered)
			return
		}
		log.Printf("service: event %q crashed and was rejected: %v\n%s", event.ID, recovered, debug.Stack())
		err = s.rejectEvent(ctx, message, event.ID, "event crashed the program")
	}()

	event, err = utils.FromStringOrByteArrayToObject[dto.Event](message)
	if err != nil {
		return s.rejectEvent(ctx, message, "", "message is not a valid event")
	}

	event.ID = normalization.Text(event.ID)
	event.SessionID = normalization.Text(event.SessionID)
	event.ParentSessionID = normalization.Text(event.ParentSessionID)
	event.TurnID = normalization.Text(event.TurnID)
	event.Agent = normalization.Text(event.Agent)
	event.AgentID = normalization.Text(event.AgentID)
	event.ProjectID = normalization.Text(event.ProjectID)
	event.WorkingDirectory = normalization.Path(event.WorkingDirectory, "")
	event.Type = enums.Type(normalization.Text(string(event.Type)))
	event.Name = normalization.Text(event.Name)
	event.Goal = normalization.Text(event.Goal)
	event.StartedAt = normalization.Text(event.StartedAt)
	event.Model = normalization.ModelName(event.Model)
	event.Effort = strings.ToLower(normalization.Text(event.Effort))

	if vErr := validator.ValidateEvent(event); vErr != nil {
		return s.rejectEvent(ctx, message, event.ID, vErr.Error())
	}
	startedAtUs, err := utils.TimestampToMicroseconds(event.StartedAt)
	if err != nil {
		return s.rejectEvent(ctx, message, event.ID, "started_at could not be read")
	}
	inputHash, err := normalization.InputHash(event.Type, event.Input, event.WorkingDirectory)
	if err != nil {
		return s.rejectEvent(ctx, message, event.ID, "input could not be hashed")
	}
	outputHash, err := normalization.OutputHash(event.Output)
	if err != nil {
		return s.rejectEvent(ctx, message, event.ID, "output could not be hashed")
	}

	fact := repository.Fact{
		EventID:              event.ID,
		SessionID:            event.SessionID,
		ParentSessionID:      event.ParentSessionID,
		TurnID:               event.TurnID,
		Agent:                event.Agent,
		AgentID:              event.AgentID,
		StartedAgentID:       normalization.StartedAgentID(event.Type, event.Output),
		ProjectID:            event.ProjectID,
		Tool:                 event.Name,
		Type:                 string(event.Type),
		Target:               normalization.Target(event.Type, event.Input, event.WorkingDirectory),
		InputHash:            inputHash,
		OutputHash:           outputHash,
		StartedAtUs:          startedAtUs,
		TimeTakenMs:          event.TimeTakenMs,
		IsSuccessful:         event.IsSuccessful,
		UsefulnessPercentage: event.UsefulnessPercentage,
		Goal:                 event.Goal,
		Model:                event.Model,
		Effort:               event.Effort,
		OnlyReads:            normalization.OnlyReads(event.Type, event.Input),
		InputTokens:          event.InputTokens,
		OutputTokens:         event.OutputTokens,
		CacheReadTokens:      event.CacheReadTokens,
		CacheWriteTokens:     event.CacheWriteTokens,
	}
	isSaving = true
	return s.repository.SaveFact(ctx, fact)
}

func (s *service) AnalysePending(ctx context.Context) error {
	s.analysing.Lock()
	defer s.analysing.Unlock()

	pendingSessions, err := s.repository.GetPendingSessions(ctx, maxPendingSessions)
	if err != nil {
		return err
	}

	var failures []error
	projectResults := map[string]error{}
	for _, analyse := range []func(pending repository.PendingSession) error{
		func(pending repository.PendingSession) error { return s.analyseTasks(ctx, pending) },
		func(pending repository.PendingSession) error { return s.analyseSession(ctx, pending, projectResults) },
	} {
		remaining := make([]repository.PendingSession, 0, len(pendingSessions))
		for _, pending := range pendingSessions {
			if ctx.Err() != nil {
				return errors.Join(failures...)
			}
			err := analyse(pending)
			if err == nil {
				remaining = append(remaining, pending)
				continue
			}
			if ctx.Err() != nil {
				return errors.Join(failures...)
			}
			failures = append(failures, fmt.Errorf("analyse session %q: %w", pending.SessionID, err))
			if err := s.repository.PostponeSession(ctx, repository.PostponeSessionParams{
				SessionID: pending.SessionID,
				Version:   pending.Version,
				Delay:     failedSessionDelay,
			}); err != nil {
				return errors.Join(append(failures, err)...)
			}
		}
		pendingSessions = remaining
	}
	return errors.Join(failures...)
}

func (s *service) GetSessions(ctx context.Context, request dto.GetSessionsRequest) (dto.GetSessionsResponse, error) {
	request.ProjectID = normalization.Text(request.ProjectID)
	request.Model = normalization.ModelName(request.Model)

	if vErr := validator.ValidateGetSessionsRequest(request); vErr != nil {
		return dto.GetSessionsResponse{}, vErr
	}

	sessions, err := s.repository.GetSessions(ctx, repository.GetSessionsParams{
		ProjectID: request.ProjectID,
		Model:     request.Model,
		Offset:    request.Offset,
		Limit:     request.Limit,
	})
	if err != nil {
		return dto.GetSessionsResponse{}, err
	}

	response := dto.GetSessionsResponse{Sessions: make([]dto.Session, 0, len(sessions))}
	for _, session := range sessions {
		tools := make([]dto.ToolStats, 0, len(session.Tools))
		for _, tool := range session.Tools {
			tools = append(tools, dto.ToolStats(tool))
		}
		models := make([]dto.ModelStats, 0, len(session.Models))
		for _, model := range session.Models {
			models = append(models, dto.ModelStats(model))
		}
		response.Sessions = append(response.Sessions, dto.Session{
			SessionID:         session.SessionID,
			ProjectIDs:        session.ProjectIDs,
			StartedAt:         utils.MicrosecondsToTimestamp(session.FirstStartedAtUs),
			EndedAt:           utils.MicrosecondsToTimestamp(session.LastEndedAtUs),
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

func (s *service) GetSessionByID(ctx context.Context, request dto.GetSessionByIDRequest) (dto.GetSessionByIDResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)

	if vErr := validator.ValidateGetSessionByIDRequest(request); vErr != nil {
		return dto.GetSessionByIDResponse{}, vErr
	}

	sessions, err := s.repository.GetSessions(ctx, repository.GetSessionsParams{SessionID: request.SessionID, Limit: 1})
	if err != nil {
		return dto.GetSessionByIDResponse{}, err
	}
	findings, err := s.repository.GetFindings(ctx, repository.GetFindingsParams{SessionID: request.SessionID, Limit: maxFindings})
	if err != nil {
		return dto.GetSessionByIDResponse{}, err
	}

	response := dto.GetSessionByIDResponse{Findings: make([]dto.Finding, 0, len(findings))}
	for _, session := range sessions {
		tools := make([]dto.ToolStats, 0, len(session.Tools))
		for _, tool := range session.Tools {
			tools = append(tools, dto.ToolStats(tool))
		}
		models := make([]dto.ModelStats, 0, len(session.Models))
		for _, model := range session.Models {
			models = append(models, dto.ModelStats(model))
		}
		response.Session = &dto.Session{
			SessionID:         session.SessionID,
			ProjectIDs:        session.ProjectIDs,
			StartedAt:         utils.MicrosecondsToTimestamp(session.FirstStartedAtUs),
			EndedAt:           utils.MicrosecondsToTimestamp(session.LastEndedAtUs),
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
	for _, finding := range findings {
		response.Findings = append(response.Findings, dto.Finding{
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
		})
	}
	return response, nil
}

func (s *service) GetSessionFacts(ctx context.Context, request dto.GetSessionFactsRequest) (dto.GetSessionFactsResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.Model = normalization.ModelName(request.Model)

	if vErr := validator.ValidateGetSessionFactsRequest(request); vErr != nil {
		return dto.GetSessionFactsResponse{}, vErr
	}
	if request.Limit == 0 {
		request.Limit = defaultLimit
	}

	facts, err := s.repository.GetSessionFacts(ctx, request.SessionID)
	if err != nil {
		return dto.GetSessionFactsResponse{}, err
	}
	if request.Model != "" {
		facts = slices.DeleteFunc(facts, func(fact repository.Fact) bool { return fact.Model != request.Model })
	}
	start := min(request.Offset, uint(len(facts)))
	end := min(start+request.Limit, uint(len(facts)))

	response := dto.GetSessionFactsResponse{Facts: make([]dto.Fact, 0, end-start)}
	for _, fact := range facts[start:end] {
		response.Facts = append(response.Facts, dto.Fact{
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

func (s *service) GetFindings(ctx context.Context, request dto.GetFindingsRequest) (dto.GetFindingsResponse, error) {
	request.SessionID = normalization.Text(request.SessionID)
	request.ProjectID = normalization.Text(request.ProjectID)
	request.Rule = normalization.Text(request.Rule)
	request.Model = normalization.ModelName(request.Model)

	if vErr := validator.ValidateGetFindingsRequest(request); vErr != nil {
		return dto.GetFindingsResponse{}, vErr
	}

	findings, err := s.repository.GetFindings(ctx, repository.GetFindingsParams{
		SessionID:        request.SessionID,
		ProjectID:        request.ProjectID,
		Rule:             request.Rule,
		Model:            request.Model,
		IncludeDismissed: request.IncludeDismissed,
		Offset:           request.Offset,
		Limit:            request.Limit,
	})
	if err != nil {
		return dto.GetFindingsResponse{}, err
	}

	response := dto.GetFindingsResponse{Findings: make([]dto.Finding, 0, len(findings))}
	for _, finding := range findings {
		response.Findings = append(response.Findings, dto.Finding{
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
		})
	}
	return response, nil
}

func (s *service) DismissFinding(ctx context.Context, request dto.DismissFindingRequest) (dto.DismissFindingResponse, error) {
	request.FindingID = normalization.Text(request.FindingID)

	if vErr := validator.ValidateDismissFindingRequest(request); vErr != nil {
		return dto.DismissFindingResponse{}, vErr
	}

	dismissed, err := s.repository.DismissFinding(ctx, request.FindingID)
	if err != nil {
		return dto.DismissFindingResponse{}, err
	}
	return dto.DismissFindingResponse{Dismissed: dismissed}, nil
}

func (s *service) GetModels(ctx context.Context, request dto.GetModelsRequest) (dto.GetModelsResponse, error) {
	request.ProjectID = normalization.Text(request.ProjectID)

	tasks, err := s.repository.GetTasks(ctx, repository.GetTasksParams{ProjectID: request.ProjectID})
	if err != nil {
		return dto.GetModelsResponse{}, err
	}
	compared := make([]comparison.Task, 0, len(tasks))
	for _, task := range tasks {
		compared = append(compared, comparison.Task{
			ProjectID:        task.ProjectID,
			Model:            task.Model,
			Effort:           task.Effort,
			Kind:             enums.TaskKind(task.Kind),
			IsSubagent:       task.AgentID != "",
			Calls:            task.Calls,
			FailedCalls:      task.FailedCalls,
			RepeatedCalls:    task.RepeatedCalls,
			ScoredCalls:      task.ScoredCalls,
			TotalUsefulness:  task.TotalUsefulness,
			TimeMs:           task.TimeMs,
			InputTokens:      task.InputTokens,
			OutputTokens:     task.OutputTokens,
			CacheReadTokens:  task.CacheReadTokens,
			CacheWriteTokens: task.CacheWriteTokens,
		})
	}

	response := dto.GetModelsResponse{Models: []dto.Model{}}
	for _, total := range comparison.Totals(compared) {
		groups := make([]dto.ModelGroup, 0, len(total.Groups))
		for _, group := range total.Groups {
			groups = append(groups, dto.ModelGroup{
				ProjectID:  group.ProjectID,
				Kind:       group.Kind,
				Effort:     group.Effort,
				IsSubagent: group.IsSubagent,
				Stats:      dto.TaskStats(group.Stats),
			})
		}
		response.Models = append(response.Models, dto.Model{
			Model:            total.Model,
			Tasks:            total.Tasks,
			Calls:            total.Calls,
			FailedCalls:      total.FailedCalls,
			RepeatedCalls:    total.RepeatedCalls,
			InputTokens:      total.InputTokens,
			OutputTokens:     total.OutputTokens,
			CacheReadTokens:  total.CacheReadTokens,
			CacheWriteTokens: total.CacheWriteTokens,
			Groups:           groups,
		})
	}
	return response, nil
}

func (s *service) CompareModels(ctx context.Context, request dto.CompareModelsRequest) (dto.CompareModelsResponse, error) {
	request.ProjectID = normalization.Text(request.ProjectID)
	request.FirstModel = normalization.ModelName(request.FirstModel)
	request.SecondModel = normalization.ModelName(request.SecondModel)

	if vErr := validator.ValidateCompareModelsRequest(request); vErr != nil {
		return dto.CompareModelsResponse{}, vErr
	}

	tasks, err := s.repository.GetTasks(ctx, repository.GetTasksParams{ProjectID: request.ProjectID, Models: []string{request.FirstModel, request.SecondModel}})
	if err != nil {
		return dto.CompareModelsResponse{}, err
	}
	compared := make([]comparison.Task, 0, len(tasks))
	for _, task := range tasks {
		compared = append(compared, comparison.Task{
			ProjectID:        task.ProjectID,
			Model:            task.Model,
			Effort:           task.Effort,
			Kind:             enums.TaskKind(task.Kind),
			IsSubagent:       task.AgentID != "",
			Calls:            task.Calls,
			FailedCalls:      task.FailedCalls,
			RepeatedCalls:    task.RepeatedCalls,
			ScoredCalls:      task.ScoredCalls,
			TotalUsefulness:  task.TotalUsefulness,
			TimeMs:           task.TimeMs,
			InputTokens:      task.InputTokens,
			OutputTokens:     task.OutputTokens,
			CacheReadTokens:  task.CacheReadTokens,
			CacheWriteTokens: task.CacheWriteTokens,
		})
	}

	response := dto.CompareModelsResponse{Comparisons: []dto.ModelComparison{}}
	for _, result := range comparison.Compare(compared, request.FirstModel, request.SecondModel) {
		measures := make([]dto.ModelMeasure, 0, len(result.Measures))
		for _, measure := range result.Measures {
			measures = append(measures, dto.ModelMeasure(measure))
		}
		response.Comparisons = append(response.Comparisons, dto.ModelComparison{
			Kind:        result.Kind,
			Effort:      result.Effort,
			IsSubagent:  result.IsSubagent,
			Result:      result.Result,
			BetterModel: result.BetterModel,
			First:       dto.TaskStats(result.First),
			Second:      dto.TaskStats(result.Second),
			Measures:    measures,
		})
	}
	return response, nil
}

func (s *service) Close() error {
	return errors.Join(s.client.Close(), s.repository.Close())
}
