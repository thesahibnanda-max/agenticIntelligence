package analysis

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

const (
	UnknownModel   = "unknown"
	minCallsForP95 = 20
)

func AnalyseSession(events []Event) Session {
	session := Session{Tools: toolStats(events)}
	projectIDs := map[string]struct{}{}
	agentIDs := map[string]struct{}{}
	totalUsefulness := uint(0)

	for i, event := range events {
		eventInterval := intervalOf(event)
		if i == 0 {
			session.FirstStartedAtUs = eventInterval.startUs
			session.LastEndedAtUs = eventInterval.endUs
		}
		session.FirstStartedAtUs = min(session.FirstStartedAtUs, eventInterval.startUs)
		session.LastEndedAtUs = max(session.LastEndedAtUs, eventInterval.endUs)
		if event.ProjectID != "" {
			projectIDs[event.ProjectID] = struct{}{}
		}
		for _, agentID := range []string{event.AgentID, event.StartedAgentID} {
			if agentID != "" {
				agentIDs[agentID] = struct{}{}
			}
		}

		if !event.IsCall() {
			continue
		}
		session.Calls++
		if event.HasFailed() {
			session.FailedCalls++
		}
		if event.UsefulnessPercentage != nil {
			session.ScoredCalls++
			totalUsefulness += *event.UsefulnessPercentage
		}
	}

	session.ProjectIDs = slices.AppendSeq(make([]string, 0, len(projectIDs)), maps.Keys(projectIDs))
	slices.Sort(session.ProjectIDs)
	session.Subagents = uint(len(agentIDs))
	session.ActiveMs = ActiveMs(events)
	if session.ScoredCalls > 0 {
		average := float64(totalUsefulness) / float64(session.ScoredCalls)
		session.AverageUsefulness = &average
	}
	return session
}

func ModelStatsOf(events []Event, wasted []Event) []ModelStats {
	byModel, wastedByModel := map[string][]Event{}, map[string][]Event{}
	for _, event := range events {
		if event.IsCall() || event.IsAnswer() {
			byModel[event.Model] = append(byModel[event.Model], event)
		}
	}
	for _, event := range wasted {
		wastedByModel[event.Model] = append(wastedByModel[event.Model], event)
	}

	models := make([]ModelStats, 0, len(byModel))
	for model, events := range byModel {
		stats := ModelStats{Model: cmp.Or(model, UnknownModel), ActiveMs: ActiveMs(events), WastedMs: ActiveMs(wastedByModel[model])}
		totalUsefulness := uint(0)
		for _, event := range events {
			stats.InputTokens += event.InputTokens
			stats.OutputTokens += event.OutputTokens
			stats.CacheReadTokens += event.CacheReadTokens
			stats.CacheWriteTokens += event.CacheWriteTokens
			if event.IsAnswer() {
				stats.Answers++
				continue
			}
			stats.Calls++
			if event.HasFailed() {
				stats.FailedCalls++
			}
			if event.UsefulnessPercentage != nil {
				stats.ScoredCalls++
				totalUsefulness += *event.UsefulnessPercentage
			}
		}
		if stats.ScoredCalls > 0 {
			average := float64(totalUsefulness) / float64(stats.ScoredCalls)
			stats.AverageUsefulness = &average
		}
		models = append(models, stats)
	}
	slices.SortFunc(models, func(a, b ModelStats) int {
		return cmp.Or(cmp.Compare(b.Calls, a.Calls), cmp.Compare(b.Answers, a.Answers), strings.Compare(a.Model, b.Model))
	})
	return models
}

func ActiveMs(events []Event) uint64 {
	intervals := make([]interval, 0, len(events))
	for _, event := range events {
		if event.IsCall() && !event.WaitsForUser() {
			intervals = append(intervals, intervalOf(event))
		}
	}
	return uint64(coveredUs(intervals) / 1000)
}

func SortedCalls(events []Event) []Event {
	calls := make([]Event, 0, len(events))
	for _, event := range events {
		if event.IsCall() {
			calls = append(calls, event)
		}
	}
	slices.SortFunc(calls, func(a, b Event) int {
		return cmp.Or(cmp.Compare(a.StartedAtUs, b.StartedAtUs), strings.Compare(a.EventID, b.EventID))
	})
	return calls
}

func BuildTrace(events []Event) Trace {
	callsByAgent := map[string][]Event{}
	startedBy := map[string]string{}
	agentIDs := []string{}

	for _, call := range SortedCalls(events) {
		if _, exists := callsByAgent[call.AgentID]; !exists && call.AgentID != "" {
			agentIDs = append(agentIDs, call.AgentID)
		}
		callsByAgent[call.AgentID] = append(callsByAgent[call.AgentID], call)
		if _, exists := startedBy[call.StartedAgentID]; !exists && call.StartedAgentID != "" {
			startedBy[call.StartedAgentID] = call.EventID
		}
	}

	builder := &traceBuilder{callsByAgent: callsByAgent, startedBy: startedBy, placed: map[string]bool{}}
	trace := Trace{Calls: builder.spans(""), UnlinkedAgents: []AgentTrace{}}
	for _, onlyWithoutStarter := range []bool{true, false} {
		for _, agentID := range agentIDs {
			if _, hasStarter := startedBy[agentID]; builder.placed[agentID] || (onlyWithoutStarter && hasStarter) {
				continue
			}
			trace.UnlinkedAgents = append(trace.UnlinkedAgents, AgentTrace{AgentID: agentID, Calls: builder.spans(agentID)})
		}
	}
	return trace
}
