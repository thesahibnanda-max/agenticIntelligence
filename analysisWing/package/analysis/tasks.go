package analysis

import (
	"cmp"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

const maxGapUs = 5 * 60 * 1_000_000

type taskKey struct {
	turnID  string
	agentID string
}

func SplitIntoTasks(events []Event) []Task {
	byTask := map[taskKey][]Event{}
	for _, event := range events {
		if event.TurnID != "" && (event.IsCall() || event.IsAnswer()) {
			key := taskKey{turnID: event.TurnID, agentID: event.AgentID}
			byTask[key] = append(byTask[key], event)
		}
	}

	tasks := make([]Task, 0, len(byTask))
	for key, events := range byTask {
		model, hasOneModel := onlyValue(events, func(event Event) string { return event.Model })
		effort, hasOneEffort := onlyValue(events, func(event Event) string { return event.Effort })
		projectID, hasOneProject := onlyValue(events, func(event Event) string { return event.ProjectID })
		if model == "" || projectID == "" || !hasOneModel || !hasOneEffort || !hasOneProject {
			continue
		}
		task := Task{TurnID: key.turnID, AgentID: key.agentID, ProjectID: projectID, Model: model, Effort: effort, Events: events}
		for i, event := range events {
			if i == 0 || event.StartedAtUs < task.StartedAtUs {
				task.StartedAtUs = event.StartedAtUs
			}
			task.InputTokens += event.InputTokens
			task.OutputTokens += event.OutputTokens
			task.CacheReadTokens += event.CacheReadTokens
			task.CacheWriteTokens += event.CacheWriteTokens
			if !event.IsCall() {
				continue
			}
			task.Calls++
			if event.HasFailed() {
				task.FailedCalls++
			}
			if event.UsefulnessPercentage != nil {
				task.ScoredCalls++
				task.TotalUsefulness += *event.UsefulnessPercentage
			}
		}
		task.TimeMs = workingMs(events)
		task.Kind = kindOf(SortedCalls(events))
		tasks = append(tasks, task)
	}
	slices.SortFunc(tasks, func(a, b Task) int {
		return cmp.Or(cmp.Compare(a.StartedAtUs, b.StartedAtUs), strings.Compare(a.TurnID, b.TurnID), strings.Compare(a.AgentID, b.AgentID))
	})
	return tasks
}

func onlyValue(events []Event, valueOf func(event Event) string) (value string, isOnly bool) {
	for _, event := range events {
		next := valueOf(event)
		if next == "" || next == value {
			continue
		}
		if value != "" {
			return "", false
		}
		value = next
	}
	return value, true
}

func workingMs(events []Event) uint64 {
	intervals := make([]interval, 0, len(events))
	for _, event := range events {
		intervals = append(intervals, intervalOf(event))
	}
	slices.SortFunc(intervals, func(a, b interval) int { return cmp.Compare(a.startUs, b.startUs) })

	gapsUs, endUs := int64(0), intervals[0].endUs
	for _, next := range intervals[1:] {
		if gap := next.startUs - endUs; gap > 0 {
			gapsUs += min(gap, maxGapUs)
		}
		endUs = max(endUs, next.endUs)
	}
	waiting := make([]interval, 0)
	for _, event := range events {
		if event.WaitsForUser() {
			waiting = append(waiting, intervalOf(event))
		}
	}
	return uint64(max(0, coveredUs(intervals)-coveredUs(waiting)+gapsUs) / 1000)
}

func kindOf(calls []Event) enums.TaskKind {
	if len(calls) == 0 {
		return enums.AnsweringTask
	}
	hasWritten, hasWebCall, hasCommand, hasRead := false, false, false, false
	for _, call := range calls {
		switch {
		case call.Type == enums.FileWriteType || call.Type == enums.DirectoryWriteType:
			hasWritten = hasWritten || !call.HasFailed()
		case call.OnlyReads:
			hasRead = true
		case call.Type == enums.WebCallType:
			hasWebCall = true
		case call.Type == enums.CLICallType:
			hasCommand = true
		}
	}
	switch {
	case hasWritten && hasRepaired(calls):
		return enums.FixingTask
	case hasWritten:
		return enums.BuildingTask
	case hasWebCall:
		return enums.ResearchingTask
	case hasCommand:
		return enums.RunningTask
	case hasRead:
		return enums.ExploringTask
	}
	return enums.OtherTask
}

func hasRepaired(calls []Event) bool {
	type attempt struct{ tool, target string }
	failed, changed := map[attempt]bool{}, map[attempt]bool{}
	for _, call := range calls {
		if call.Type == enums.FileWriteType || call.Type == enums.DirectoryWriteType {
			if !call.HasFailed() {
				for broken := range failed {
					changed[broken] = true
				}
			}
			continue
		}
		key := attempt{tool: call.Tool, target: call.Target}
		if call.Target == "" || call.IsSuccessful == nil || call.OnlyReads {
			continue
		}
		if call.HasFailed() {
			failed[key] = true
			continue
		}
		if changed[key] {
			return true
		}
		delete(failed, key)
	}
	return false
}
