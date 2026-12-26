package analysis

import (
	"cmp"
	"slices"
	"strings"
)

type traceBuilder struct {
	callsByAgent map[string][]Event
	startedBy    map[string]string
	placed       map[string]bool
}

func (b *traceBuilder) spans(agentID string) []Span {
	b.placed[agentID] = true
	spans := make([]Span, 0, len(b.callsByAgent[agentID]))
	for _, call := range b.callsByAgent[agentID] {
		span := Span{Event: call, Calls: []Span{}}
		started := call.StartedAgentID
		if started != "" && b.startedBy[started] == call.EventID && !b.placed[started] {
			span.Calls = b.spans(started)
		}
		span.OwnMs = ownMs(call, span.Calls)
		spans = append(spans, span)
	}
	return spans
}

func ownMs(call Event, children []Span) *uint64 {
	if call.TimeTakenMs == nil {
		return nil
	}
	parent := intervalOf(call)
	inside := make([]interval, 0, len(children))
	for _, child := range children {
		childInterval := intervalOf(child.Event)
		childInterval.startUs = max(childInterval.startUs, parent.startUs)
		childInterval.endUs = min(childInterval.endUs, parent.endUs)
		if childInterval.startUs < childInterval.endUs {
			inside = append(inside, childInterval)
		}
	}
	own := uint64((parent.endUs - parent.startUs - coveredUs(inside)) / 1000)
	return &own
}

func intervalOf(event Event) interval {
	result := interval{startUs: event.StartedAtUs, endUs: event.StartedAtUs}
	if event.TimeTakenMs != nil {
		result.endUs += int64(*event.TimeTakenMs) * 1000
	}
	return result
}

func coveredUs(intervals []interval) int64 {
	if len(intervals) == 0 {
		return 0
	}
	slices.SortFunc(intervals, func(a, b interval) int { return cmp.Compare(a.startUs, b.startUs) })
	covered, current := int64(0), intervals[0]
	for _, next := range intervals[1:] {
		if next.startUs > current.endUs {
			covered += current.endUs - current.startUs
			current = next
			continue
		}
		current.endUs = max(current.endUs, next.endUs)
	}
	return covered + current.endUs - current.startUs
}

func toolStats(events []Event) []ToolStats {
	statsByTool := map[string]*ToolStats{}
	timesByTool := map[string][]uint64{}
	for _, event := range events {
		if !event.IsCall() {
			continue
		}
		stats, exists := statsByTool[event.Tool]
		if !exists {
			stats = &ToolStats{Tool: event.Tool}
			statsByTool[event.Tool] = stats
		}
		stats.Calls++
		if event.HasFailed() {
			stats.FailedCalls++
		}
		if event.TimeTakenMs != nil {
			stats.TotalMs += *event.TimeTakenMs
			timesByTool[event.Tool] = append(timesByTool[event.Tool], *event.TimeTakenMs)
		}
	}

	tools := make([]ToolStats, 0, len(statsByTool))
	for tool, stats := range statsByTool {
		if times := timesByTool[tool]; len(times) > 0 {
			slices.Sort(times)
			count := uint64(len(times))
			average := (stats.TotalMs + count/2) / count
			median := (times[(count-1)/2] + times[count/2] + 1) / 2
			slowest := times[count-1]
			stats.AverageMs, stats.MedianMs, stats.SlowestMs = &average, &median, &slowest
			if count >= minCallsForP95 {
				p95 := times[(95*count+99)/100-1]
				stats.P95Ms = &p95
			}
		}
		tools = append(tools, *stats)
	}
	slices.SortFunc(tools, func(a, b ToolStats) int {
		return cmp.Or(cmp.Compare(b.TotalMs, a.TotalMs), strings.Compare(a.Tool, b.Tool))
	})
	return tools
}
