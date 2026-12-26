package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"runtime/debug"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/analysis"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/comparison"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/rules"
)

func (s *service) rejectEvent(ctx context.Context, message []byte, eventID string, reason string) error {
	hash := sha256.Sum256(message)
	return s.repository.SaveRejectedEvent(ctx, repository.RejectedEvent{
		MessageHash: hex.EncodeToString(hash[:]),
		EventID:     eventID,
		Reason:      reason,
	})
}

func (s *service) analyseTasks(ctx context.Context, pending repository.PendingSession) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic: %v\n%s", recovered, debug.Stack())
		}
	}()

	facts, err := s.repository.GetSessionFacts(ctx, pending.SessionID)
	if err != nil {
		return err
	}
	events := make([]analysis.Event, 0, len(facts))
	for _, fact := range facts {
		events = append(events, analysis.Event{
			EventID:              fact.EventID,
			SessionID:            fact.SessionID,
			TurnID:               fact.TurnID,
			AgentID:              fact.AgentID,
			StartedAgentID:       fact.StartedAgentID,
			ProjectID:            fact.ProjectID,
			Tool:                 fact.Tool,
			Type:                 enums.Type(fact.Type),
			Target:               fact.Target,
			OnlyReads:            fact.OnlyReads,
			InputHash:            fact.InputHash,
			OutputHash:           fact.OutputHash,
			Goal:                 fact.Goal,
			StartedAtUs:          fact.StartedAtUs,
			TimeTakenMs:          fact.TimeTakenMs,
			IsSuccessful:         fact.IsSuccessful,
			UsefulnessPercentage: fact.UsefulnessPercentage,
			Model:                fact.Model,
			Effort:               fact.Effort,
			InputTokens:          fact.InputTokens,
			OutputTokens:         fact.OutputTokens,
			CacheReadTokens:      fact.CacheReadTokens,
			CacheWriteTokens:     fact.CacheWriteTokens,
		})
	}

	tasks := []repository.Task{}
	for _, task := range analysis.SplitIntoTasks(events) {
		tasks = append(tasks, repository.Task{
			TurnID:           task.TurnID,
			AgentID:          task.AgentID,
			ProjectID:        task.ProjectID,
			Model:            task.Model,
			Effort:           task.Effort,
			Kind:             string(task.Kind),
			StartedAtUs:      task.StartedAtUs,
			Calls:            task.Calls,
			FailedCalls:      task.FailedCalls,
			RepeatedCalls:    rules.CountRepeatedCalls(task.Events),
			ScoredCalls:      task.ScoredCalls,
			TotalUsefulness:  task.TotalUsefulness,
			TimeMs:           task.TimeMs,
			InputTokens:      task.InputTokens,
			OutputTokens:     task.OutputTokens,
			CacheReadTokens:  task.CacheReadTokens,
			CacheWriteTokens: task.CacheWriteTokens,
		})
	}
	return s.repository.SaveSessionTasks(ctx, repository.SaveSessionTasksParams{SessionID: pending.SessionID, Tasks: tasks})
}

func (s *service) analyseSession(ctx context.Context, pending repository.PendingSession, projectResults map[string]error) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic: %v\n%s", recovered, debug.Stack())
		}
	}()

	facts, err := s.repository.GetSessionFacts(ctx, pending.SessionID)
	if err != nil {
		return err
	}
	events := make([]analysis.Event, 0, len(facts))
	for _, fact := range facts {
		events = append(events, analysis.Event{
			EventID:              fact.EventID,
			SessionID:            fact.SessionID,
			TurnID:               fact.TurnID,
			AgentID:              fact.AgentID,
			StartedAgentID:       fact.StartedAgentID,
			ProjectID:            fact.ProjectID,
			Tool:                 fact.Tool,
			Type:                 enums.Type(fact.Type),
			Target:               fact.Target,
			InputHash:            fact.InputHash,
			OutputHash:           fact.OutputHash,
			Goal:                 fact.Goal,
			StartedAtUs:          fact.StartedAtUs,
			TimeTakenMs:          fact.TimeTakenMs,
			IsSuccessful:         fact.IsSuccessful,
			UsefulnessPercentage: fact.UsefulnessPercentage,
			Model:                fact.Model,
			Effort:               fact.Effort,
			OnlyReads:            fact.OnlyReads,
			InputTokens:          fact.InputTokens,
			OutputTokens:         fact.OutputTokens,
			CacheReadTokens:      fact.CacheReadTokens,
			CacheWriteTokens:     fact.CacheWriteTokens,
		})
	}
	session := analysis.AnalyseSession(events)

	for _, projectID := range session.ProjectIDs {
		if _, isDone := projectResults[projectID]; !isDone {
			projectResults[projectID] = s.analyseProject(ctx, projectID)
		}
		if err := projectResults[projectID]; err != nil {
			return fmt.Errorf("analyse project %q: %w", projectID, err)
		}
	}

	wastedEventIDs := map[string]struct{}{}
	findings := []repository.Finding{}
	for _, finding := range rules.FindInSession(events) {
		for _, eventID := range finding.WastedEventIDs {
			wastedEventIDs[eventID] = struct{}{}
		}
		findings = append(findings, repository.Finding{
			Rule:       finding.Rule,
			ProjectID:  finding.ProjectID,
			Subject:    finding.Subject,
			Message:    finding.Message,
			Suggestion: finding.Suggestion,
			WastedMs:   finding.WastedMs,
			EventIDs:   finding.EventIDs,
			Models:     finding.Models,
		})
	}
	wastedEvents := make([]analysis.Event, 0, len(wastedEventIDs))
	for _, event := range events {
		if _, isWasted := wastedEventIDs[event.EventID]; isWasted {
			wastedEvents = append(wastedEvents, event)
		}
	}

	tools := make([]repository.ToolStats, 0, len(session.Tools))
	for _, tool := range session.Tools {
		tools = append(tools, repository.ToolStats(tool))
	}
	models := []repository.ModelStats{}
	for _, model := range analysis.ModelStatsOf(events, wastedEvents) {
		models = append(models, repository.ModelStats(model))
	}
	_, err = s.repository.SaveSessionAnalysis(ctx, repository.SaveSessionAnalysisParams{
		Version: pending.Version,
		Session: repository.Session{
			SessionID:         pending.SessionID,
			ProjectIDs:        session.ProjectIDs,
			FirstStartedAtUs:  session.FirstStartedAtUs,
			LastEndedAtUs:     session.LastEndedAtUs,
			Calls:             session.Calls,
			FailedCalls:       session.FailedCalls,
			ScoredCalls:       session.ScoredCalls,
			AverageUsefulness: session.AverageUsefulness,
			ActiveMs:          session.ActiveMs,
			WastedMs:          analysis.ActiveMs(wastedEvents),
			Subagents:         session.Subagents,
			Tools:             tools,
			Models:            models,
		},
		Findings: findings,
	})
	return err
}

func (s *service) analyseProject(ctx context.Context, projectID string) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic: %v\n%s", recovered, debug.Stack())
		}
	}()

	facts, err := s.repository.GetProjectFacts(ctx, repository.GetProjectFactsParams{ProjectID: projectID, Sessions: rules.ProjectSessions})
	if err != nil {
		return err
	}
	events := make([]analysis.Event, 0, len(facts))
	for _, fact := range facts {
		events = append(events, analysis.Event{
			EventID:              fact.EventID,
			SessionID:            fact.SessionID,
			TurnID:               fact.TurnID,
			AgentID:              fact.AgentID,
			StartedAgentID:       fact.StartedAgentID,
			ProjectID:            fact.ProjectID,
			Tool:                 fact.Tool,
			Type:                 enums.Type(fact.Type),
			Target:               fact.Target,
			InputHash:            fact.InputHash,
			OutputHash:           fact.OutputHash,
			Goal:                 fact.Goal,
			StartedAtUs:          fact.StartedAtUs,
			TimeTakenMs:          fact.TimeTakenMs,
			IsSuccessful:         fact.IsSuccessful,
			UsefulnessPercentage: fact.UsefulnessPercentage,
			Model:                fact.Model,
			Effort:               fact.Effort,
			OnlyReads:            fact.OnlyReads,
			InputTokens:          fact.InputTokens,
			OutputTokens:         fact.OutputTokens,
			CacheReadTokens:      fact.CacheReadTokens,
			CacheWriteTokens:     fact.CacheWriteTokens,
		})
	}

	tasks, err := s.repository.GetTasks(ctx, repository.GetTasksParams{ProjectID: projectID})
	if err != nil {
		return err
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

	findings := []repository.Finding{}
	for _, finding := range append(rules.FindInProject(events), rules.FindEqualModels(compared)...) {
		findings = append(findings, repository.Finding{
			Rule:       finding.Rule,
			Subject:    finding.Subject,
			Message:    finding.Message,
			Suggestion: finding.Suggestion,
			WastedMs:   finding.WastedMs,
			EventIDs:   finding.EventIDs,
			Models:     finding.Models,
		})
	}
	return s.repository.SaveProjectFindings(ctx, repository.SaveProjectFindingsParams{ProjectID: projectID, Findings: findings})
}
