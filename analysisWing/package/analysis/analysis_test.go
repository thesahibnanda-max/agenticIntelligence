package analysis

import (
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

func newCall(id string, startMs int64, timeTakenMs uint64, change ...func(event *Event)) Event {
	isSuccessful := true
	event := Event{EventID: id, ProjectID: "p", Tool: "Bash", Type: enums.CLICallType, StartedAtUs: startMs * 1000, TimeTakenMs: &timeTakenMs, IsSuccessful: &isSuccessful}
	for _, apply := range change {
		apply(&event)
	}
	return event
}

func tool(name string) func(event *Event) { return func(event *Event) { event.Tool = name } }

func agent(id string) func(event *Event) { return func(event *Event) { event.AgentID = id } }

func starts(id string) func(event *Event) {
	return func(event *Event) { event.Tool, event.Type, event.StartedAgentID = "Agent", enums.SubagentCallType, id }
}

func score(percentage uint) func(event *Event) {
	return func(event *Event) { event.UsefulnessPercentage = &percentage }
}

func failed(event *Event) { *event.IsSuccessful = false }

func unknown(event *Event) {
	event.TimeTakenMs, event.IsSuccessful, event.UsefulnessPercentage = nil, nil, nil
}

func pointer[T any](value T) *T { return &value }

func randomEvents(count int) []Event {
	events := make([]Event, 0, count)
	for i := range count {
		event := newCall(fmt.Sprintf("e%05d", i), rand.Int64N(2000), rand.Uint64N(300), tool([]string{"Read", "Bash", "Edit"}[rand.IntN(3)]))
		event.ProjectID = fmt.Sprintf("p%d", rand.IntN(3))
		if rand.IntN(4) == 0 {
			event.AgentID = fmt.Sprintf("a%d", rand.IntN(4))
		}
		if rand.IntN(3) == 0 {
			event.UsefulnessPercentage = pointer(rand.UintN(101))
		}
		switch rand.IntN(12) {
		case 0:
			starts(fmt.Sprintf("a%d", rand.IntN(5)))(&event)
		case 1:
			unknown(&event)
		case 2:
			failed(&event)
		case 3:
			event.Tool, event.Type = "", enums.UserPromptType
		}
		events = append(events, event)
	}
	return events
}

func TestAnalyseSession(t *testing.T) {
	t.Parallel()
	prompt := Event{EventID: "prompt", ProjectID: "p0", Type: enums.UserPromptType, StartedAtUs: 500_000}
	got := AnalyseSession([]Event{
		newCall("3", 4000, 1000, tool("Read"), score(0)),
		newCall("1", 1000, 2000, failed, score(75)),
		newCall("2", 2000, 500, tool("Read"), agent("sub")),
		newCall("4", 9000, 0, unknown, starts("")),
		newCall("5", 9500, 100, starts("sub")),
		prompt,
	})
	want := Session{
		ProjectIDs: []string{"p", "p0"}, FirstStartedAtUs: 500_000, LastEndedAtUs: 9_600_000, Calls: 5, FailedCalls: 1, ScoredCalls: 2,
		AverageUsefulness: pointer(37.5), ActiveMs: 3100, Subagents: 1,
		Tools: []ToolStats{
			{Tool: "Bash", Calls: 1, FailedCalls: 1, TotalMs: 2000, AverageMs: pointer(uint64(2000)), MedianMs: pointer(uint64(2000)), SlowestMs: pointer(uint64(2000))},
			{Tool: "Read", Calls: 2, TotalMs: 1500, AverageMs: pointer(uint64(750)), MedianMs: pointer(uint64(750)), SlowestMs: pointer(uint64(1000))},
			{Tool: "Agent", Calls: 2, TotalMs: 100, AverageMs: pointer(uint64(100)), MedianMs: pointer(uint64(100)), SlowestMs: pointer(uint64(100))},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestNothingKnown(t *testing.T) {
	t.Parallel()
	for name, events := range map[string][]Event{"empty": nil, "only a prompt": {{EventID: "x", Type: enums.UserPromptType, StartedAtUs: 5}}} {
		session, trace := AnalyseSession(events), BuildTrace(events)
		if session.Calls != 0 || session.AverageUsefulness != nil || session.ActiveMs != 0 || session.ProjectIDs == nil || session.Tools == nil {
			t.Errorf("%s: got %+v", name, session)
		}
		if trace.Calls == nil || trace.UnlinkedAgents == nil || len(trace.Calls)+len(trace.UnlinkedAgents) != 0 {
			t.Errorf("%s: got %+v", name, trace)
		}
	}
	session := AnalyseSession([]Event{newCall("1", 5, 0, unknown)})
	if session.Calls != 1 || session.FailedCalls != 0 || session.Tools[0].AverageMs != nil || session.Tools[0].SlowestMs != nil {
		t.Errorf("got %+v", session)
	}
}

func TestActiveTimeIsNotCountedTwice(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		events []Event
		want   uint64
	}{
		"one after another":    {[]Event{newCall("1", 0, 100), newCall("2", 200, 100)}, 200},
		"touching":             {[]Event{newCall("1", 0, 100), newCall("2", 100, 100)}, 200},
		"at the same time":     {[]Event{newCall("1", 0, 100), newCall("2", 0, 100), newCall("3", 50, 100)}, 150},
		"inside another":       {[]Event{newCall("1", 0, 1000, starts("a")), newCall("2", 100, 200, agent("a")), newCall("3", 900, 50, agent("a"))}, 1000},
		"waiting for the user": {[]Event{newCall("1", 0, 100), newCall("2", 50, 9000, tool("AskUserQuestion")), newCall("3", 9050, 500, tool("ExitPlanMode"))}, 100},
		"after the long one":   {[]Event{newCall("3", 1500, 10), newCall("2", 100, 200), newCall("1", 0, 1000)}, 1010},
	} {
		if got := ActiveMs(test.events); got != test.want {
			t.Errorf("%s: got %d, want %d", name, got, test.want)
		}
	}
}

func TestPercentiles(t *testing.T) {
	t.Parallel()
	for _, count := range []int{1, 2, 3, 19, 20, 21, 100, 137} {
		events := make([]Event, 0, count)
		for i := range count {
			events = append(events, newCall(fmt.Sprint(i), 0, uint64(i+1)))
		}
		rand.Shuffle(count, func(i, j int) { events[i], events[j] = events[j], events[i] })
		stats := AnalyseSession(events).Tools[0]
		if want := uint64(math.Round(float64(count+1) / 2)); *stats.MedianMs != want || *stats.AverageMs != want || *stats.SlowestMs != uint64(count) {
			t.Errorf("%d calls: got median %d, average %d, slowest %d", count, *stats.MedianMs, *stats.AverageMs, *stats.SlowestMs)
		}
		if count < minCallsForP95 {
			if stats.P95Ms != nil {
				t.Errorf("%d calls are too few for a p95", count)
			}
		} else if want := uint64(math.Ceil(0.95 * float64(count))); *stats.P95Ms != want {
			t.Errorf("%d calls: got p95 %d, want %d", count, *stats.P95Ms, want)
		}
	}
}

func TestRandomSessions(t *testing.T) {
	t.Parallel()
	for range 300 {
		events := randomEvents(rand.IntN(60))
		original := slices.Clone(events)
		session, trace := AnalyseSession(events), BuildTrace(events)

		active := map[int64]bool{}
		calls := map[string]bool{}
		for _, event := range events {
			if event.Type == enums.UserPromptType {
				continue
			}
			calls[event.EventID] = true
			if event.TimeTakenMs != nil {
				for ms := range int64(*event.TimeTakenMs) {
					active[event.StartedAtUs/1000+ms] = true
				}
			}
		}
		if session.ActiveMs != uint64(len(active)) || session.Calls != uint(len(calls)) {
			t.Fatalf("got %d ms and %d calls, want %d and %d", session.ActiveMs, session.Calls, len(active), len(calls))
		}
		toolCalls := uint(0)
		for _, stats := range session.Tools {
			toolCalls += stats.Calls
		}
		if toolCalls != session.Calls {
			t.Fatalf("tools have %d calls, want %d", toolCalls, session.Calls)
		}

		var visit func(spans []Span, agentID string)
		visit = func(spans []Span, agentID string) {
			for i, span := range spans {
				if !calls[span.EventID] || span.AgentID != agentID {
					t.Fatalf("call %q is missing, repeated or under the wrong agent", span.EventID)
				}
				delete(calls, span.EventID)
				if i > 0 && spans[i-1].StartedAtUs > span.StartedAtUs {
					t.Fatal("calls are not in time order")
				}
				if (span.OwnMs == nil) != (span.TimeTakenMs == nil) || (span.OwnMs != nil && *span.OwnMs > *span.TimeTakenMs) {
					t.Fatalf("call %q has a wrong own time", span.EventID)
				}
				if len(span.Calls) > 0 {
					visit(span.Calls, span.StartedAgentID)
				}
			}
		}
		visit(trace.Calls, "")
		for _, agentTrace := range trace.UnlinkedAgents {
			visit(agentTrace.Calls, agentTrace.AgentID)
		}
		if len(calls) != 0 {
			t.Fatalf("calls missing from the trace: %v", calls)
		}

		if !reflect.DeepEqual(events, original) {
			t.Fatal("the input was changed")
		}
		rand.Shuffle(len(events), func(i, j int) { events[i], events[j] = events[j], events[i] })
		if !reflect.DeepEqual(AnalyseSession(events), session) || !reflect.DeepEqual(BuildTrace(events), trace) {
			t.Fatal("the result depends on the order of the events")
		}
	}
}

func shape(spans []Span) string {
	text := ""
	for _, span := range spans {
		text += span.EventID
		if span.OwnMs != nil {
			text += fmt.Sprintf(":%d", *span.OwnMs)
		}
		if len(span.Calls) > 0 {
			text += "(" + shape(span.Calls) + ")"
		}
		text += " "
	}
	return text
}

func TestBuildTrace(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		events   []Event
		want     string
		unlinked string
	}{
		"subagent": {
			[]Event{newCall("sub1", 110, 200, agent("a")), newCall("main1", 0, 50), newCall("sub2", 250, 100, agent("a")), newCall("start", 100, 1000, starts("a")), newCall("main2", 1200, 5)},
			"main1:50 start:760(sub1:200 sub2:100 ) main2:5 ", "",
		},
		"two subagents at once": {
			[]Event{newCall("s1", 0, 100, starts("a")), newCall("s2", 0, 100, starts("b")), newCall("x", 10, 10, agent("a")), newCall("y", 10, 90, agent("b"))},
			"s1:90(x:10 ) s2:10(y:90 ) ", "",
		},
		"in the background": {
			[]Event{newCall("s", 0, 10, starts("a")), newCall("x", 5, 100, agent("a")), newCall("y", 200, 100, agent("a"))},
			"s:5(x:100 y:100 ) ", "",
		},
		"continued later": {
			[]Event{newCall("s", 0, 100, starts("a")), newCall("again", 500, 100, starts("a")), newCall("x", 10, 10, agent("a")), newCall("y", 510, 10, agent("a"))},
			"s:90(x:10 y:10 ) again:100 ", "",
		},
		"nested": {
			[]Event{newCall("s", 0, 100, starts("a")), newCall("t", 10, 50, agent("a"), starts("b")), newCall("x", 20, 10, agent("b"))},
			"s:50(t:40(x:10 ) ) ", "",
		},
		"starter unknown": {
			[]Event{newCall("m", 0, 10), newCall("x", 5, 5, agent("lost")), newCall("t", 6, 50, agent("lost"), starts("b")), newCall("y", 7, 10, agent("b"))},
			"m:10 ", "lost[x:5 t:40(y:10 ) ]",
		},
		"started each other": {
			[]Event{newCall("x", 0, 10, agent("a"), starts("b")), newCall("y", 1, 5, agent("b"), starts("a"))},
			"", "a[x:5(y:5 ) ]",
		},
		"started itself": {
			[]Event{newCall("x", 0, 10, agent("a"), starts("a"))},
			"", "a[x:10 ]",
		},
		"unknown time": {
			[]Event{newCall("s", 0, 0, starts("a"), unknown), newCall("x", 5, 5, agent("a"))},
			"s(x:5 ) ", "",
		},
	} {
		trace := BuildTrace(test.events)
		unlinked := ""
		for _, agentTrace := range trace.UnlinkedAgents {
			unlinked += agentTrace.AgentID + "[" + shape(agentTrace.Calls) + "]"
		}
		if got := shape(trace.Calls); got != test.want || unlinked != test.unlinked {
			t.Errorf("%s: got %q and %q, want %q and %q", name, got, unlinked, test.want, test.unlinked)
		}
	}
}

func TestBigSession(t *testing.T) {
	t.Parallel()
	events := make([]Event, 0, 20_000)
	for i := range 10_000 {
		events = append(events, newCall(fmt.Sprintf("m%05d", i), int64(i), 50, starts(fmt.Sprintf("a%d", i+1)), agent(fmt.Sprintf("a%d", i))))
		events = append(events, newCall(fmt.Sprintf("n%05d", i), int64(i), 50))
	}
	started := time.Now()
	session, trace := AnalyseSession(events), BuildTrace(events)
	if took := time.Since(started); took > 5*time.Second {
		t.Errorf("took %s", took)
	} else {
		t.Logf("analysed 20000 calls with 10000 nested agents in %s", took.Round(time.Millisecond))
	}
	if session.Calls != 20_000 || len(trace.Calls) != 10_000 || len(trace.UnlinkedAgents) != 1 {
		t.Errorf("got %d calls, %d main calls, %d unlinked agents", session.Calls, len(trace.Calls), len(trace.UnlinkedAgents))
	}
}
