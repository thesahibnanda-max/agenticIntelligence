package analysis

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

type step struct {
	kind     enums.Type
	target   string
	failed   bool
	onlyRead bool
}

func taskOf(t *testing.T, steps ...step) Task {
	t.Helper()
	events := []Event{{EventID: "z", TurnID: "t", ProjectID: "p", Model: "m", Type: enums.ModelResponseType, OutputTokens: 5}}
	for i, s := range steps {
		events = append(events, Event{EventID: string(rune('a' + i)), TurnID: "t", ProjectID: "p", Model: "m", Tool: "Tool", Type: s.kind, Target: s.target, OnlyReads: s.onlyRead, StartedAtUs: int64(i) * 1_000_000, IsSuccessful: new(!s.failed), TimeTakenMs: new(uint64(10))})
	}
	rand.Shuffle(len(events), func(i, j int) { events[i], events[j] = events[j], events[i] })
	tasks := SplitIntoTasks(events)
	if len(tasks) != 1 {
		t.Fatalf("got %+v", tasks)
	}
	return tasks[0]
}

func TestKindsOfTasks(t *testing.T) {
	t.Parallel()
	read, look := step{kind: enums.FileReadType, target: "a", onlyRead: true}, step{kind: enums.CLICallType, target: "grep", onlyRead: true}
	write, brokenWrite := step{kind: enums.FileWriteType, target: "a"}, step{kind: enums.FileWriteType, target: "a", failed: true}
	test, brokenTest := step{kind: enums.CLICallType, target: "npm test"}, step{kind: enums.CLICallType, target: "npm test", failed: true}
	web, tool := step{kind: enums.WebCallType, target: "x"}, step{kind: enums.MCPCallType}
	for name, c := range map[string]struct {
		steps []step
		want  enums.TaskKind
	}{
		"only answers":                 {nil, enums.AnsweringTask},
		"reads":                        {[]step{read, look}, enums.ExploringTask},
		"reads and a failed read":      {[]step{read, {kind: enums.CLICallType, target: "cat", failed: true, onlyRead: true}}, enums.ExploringTask},
		"commands":                     {[]step{read, test}, enums.RunningTask},
		"failing command":              {[]step{brokenTest, test}, enums.RunningTask},
		"web":                          {[]step{read, web, test}, enums.ResearchingTask},
		"writes":                       {[]step{read, web, write, test}, enums.BuildingTask},
		"writes, then a failure":       {[]step{write, brokenTest}, enums.BuildingTask},
		"fails, works without changes": {[]step{brokenTest, test, write}, enums.BuildingTask},
		"fails, changes, still fails":  {[]step{brokenTest, write, brokenTest}, enums.BuildingTask},
		"fails, changes, works":        {[]step{read, brokenTest, read, write, test}, enums.FixingTask},
		"fails, broken change, works":  {[]step{brokenTest, brokenWrite, test, write}, enums.BuildingTask},
		"another command works":        {[]step{brokenTest, write, {kind: enums.CLICallType, target: "ls"}}, enums.BuildingTask},
		"a failed read is not a bug":   {[]step{{kind: enums.FileReadType, target: "a", failed: true, onlyRead: true}, write, read}, enums.BuildingTask},
		"only a failed write":          {[]step{brokenWrite}, enums.OtherTask},
		"other tools":                  {[]step{tool}, enums.OtherTask},
	} {
		if got := taskOf(t, c.steps...); got.Kind != c.want || got.Calls != uint(len(c.steps)) || got.OutputTokens != 5 {
			t.Errorf("%s: got %s with %d calls", name, got.Kind, got.Calls)
		}
	}
}

func TestSplitIntoTasks(t *testing.T) {
	t.Parallel()
	call := func(id string, change func(*Event)) Event {
		event := Event{EventID: id, TurnID: "t1", ProjectID: "p", Model: "m", Effort: "high", Tool: "Read", Type: enums.FileReadType, IsSuccessful: new(true), StartedAtUs: 1}
		change(&event)
		return event
	}
	events := []Event{
		call("1", func(*Event) {}),
		call("2", func(e *Event) { e.IsSuccessful, e.UsefulnessPercentage = new(false), new(uint(30)) }),
		call("3", func(e *Event) { e.Model, e.Effort = "", "" }),
		call("4", func(e *Event) { e.AgentID, e.Model, e.StartedAtUs = "sub", "small", 5 }),
		call("5", func(e *Event) { e.TurnID, e.StartedAtUs = "t2", 9 }),
		call("no turn", func(e *Event) { e.TurnID = "" }),
		call("6", func(e *Event) { e.TurnID = "switched model" }), call("7", func(e *Event) { e.TurnID, e.Model = "switched model", "other" }),
		call("8", func(e *Event) { e.TurnID = "switched effort" }), call("9", func(e *Event) { e.TurnID, e.Effort = "switched effort", "low" }),
		call("10", func(e *Event) { e.TurnID = "switched project" }), call("11", func(e *Event) { e.TurnID, e.ProjectID = "switched project", "q" }),
		call("12", func(e *Event) { e.TurnID, e.Model = "unknown model", "" }),
		{EventID: "13", TurnID: "t1", ProjectID: "p", Model: "m", Effort: "high", Type: enums.ModelResponseType, InputTokens: 1, OutputTokens: 2, CacheReadTokens: 3, CacheWriteTokens: 4},
		{EventID: "14", TurnID: "prompt", ProjectID: "p", Model: "m", Type: enums.UserPromptType},
	}
	tasks := SplitIntoTasks(events)
	if len(tasks) != 3 {
		t.Fatalf("got %d tasks: %+v", len(tasks), tasks)
	}
	first := tasks[0]
	if first.TurnID != "t1" || first.AgentID != "" || first.Model != "m" || first.Effort != "high" || first.Calls != 3 || first.FailedCalls != 1 || first.ScoredCalls != 1 || first.TotalUsefulness != 30 || first.InputTokens != 1 || first.OutputTokens != 2 || first.CacheReadTokens != 3 || first.CacheWriteTokens != 4 || len(first.Events) != 4 {
		t.Errorf("got %+v", first)
	}
	if tasks[1].AgentID != "sub" || tasks[1].Model != "small" || tasks[2].TurnID != "t2" {
		t.Errorf("got %+v", tasks[1:])
	}
	if tasks := SplitIntoTasks(nil); tasks == nil || len(tasks) != 0 {
		t.Errorf("got %+v", tasks)
	}
}

func TestWorkingTime(t *testing.T) {
	t.Parallel()
	const second = int64(1_000_000)
	at := func(start int64, ms uint64, tool string) Event {
		return Event{Tool: tool, Type: enums.ToolCallType, StartedAtUs: start * second, TimeTakenMs: &ms}
	}
	for name, test := range map[string]struct {
		events []Event
		want   uint64
	}{
		"one call":                  {[]Event{at(10, 2000, "Bash")}, 2000},
		"thinking in between":       {[]Event{at(0, 1000, "Bash"), at(11, 1000, "Bash")}, 12_000},
		"calls at the same time":    {[]Event{at(0, 5000, "Bash"), at(1, 2000, "Bash"), at(6, 0, "Bash")}, 6000},
		"a long break counts as 5m": {[]Event{at(0, 1000, "Bash"), at(7201, 1000, "Bash")}, 302_000},
		"waiting for the user":      {[]Event{at(0, 1000, "Bash"), at(2, 60_000, "AskUserQuestion"), at(63, 1000, "Bash")}, 4000},
		"answers have no length":    {[]Event{{Type: enums.ModelResponseType, StartedAtUs: 0}, {Type: enums.ModelResponseType, StartedAtUs: 3 * second}}, 3000},
		"only waiting":              {[]Event{at(0, 9000, "ExitPlanMode")}, 0},
	} {
		if got := workingMs(test.events); got != test.want {
			t.Errorf("%s: got %d, want %d", name, got, test.want)
		}
	}
}

func TestModelStats(t *testing.T) {
	t.Parallel()
	call := func(model string, start int64, failed bool) Event {
		return Event{EventID: "x", Tool: "Bash", Type: enums.CLICallType, Model: model, StartedAtUs: start * 1000, TimeTakenMs: new(uint64(10)), IsSuccessful: new(!failed)}
	}
	scored := call("big", 0, false)
	scored.UsefulnessPercentage = new(uint(50))
	events := []Event{scored, call("big", 100, true), call("small", 5, true), call("", 7, false),
		{Type: enums.ModelResponseType, Model: "big", InputTokens: 1, OutputTokens: 2, CacheReadTokens: 3, CacheWriteTokens: 4}, {Type: enums.ModelResponseType, Model: "big", OutputTokens: 5},
		{Type: enums.ModelResponseType, Model: "tiny", OutputTokens: 9}, {Type: enums.UserPromptType, Model: "ignored"}}
	average := 50.0
	want := []ModelStats{
		{Model: "big", Calls: 2, FailedCalls: 1, ScoredCalls: 1, AverageUsefulness: &average, ActiveMs: 20, WastedMs: 10, Answers: 2, InputTokens: 1, OutputTokens: 7, CacheReadTokens: 3, CacheWriteTokens: 4},
		{Model: "small", Calls: 1, FailedCalls: 1, ActiveMs: 10},
		{Model: UnknownModel, Calls: 1, ActiveMs: 10},
		{Model: "tiny", Answers: 1, OutputTokens: 9},
	}
	if got := ModelStatsOf(events, events[1:2]); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
