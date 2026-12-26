package rules

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/analysis"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

type change func(event *analysis.Event)

func fails(event *analysis.Event) { *event.IsSuccessful = false }

func unknown(event *analysis.Event) { event.IsSuccessful = nil }

func returns(output string) change {
	return func(event *analysis.Event) { event.OutputHash = output }
}

func by(agentID string) change { return func(event *analysis.Event) { event.AgentID = agentID } }

func in(sessionID string) change { return func(event *analysis.Event) { event.SessionID = sessionID } }

func project(id string) change { return func(event *analysis.Event) { event.ProjectID = id } }

func scored(percentage uint) change {
	return func(event *analysis.Event) { event.UsefulnessPercentage = &percentage }
}

func takes(ms uint64) change { return func(event *analysis.Event) { event.TimeTakenMs = &ms } }

func newCall(eventType enums.Type, tool string, target string, changes ...change) analysis.Event {
	timeTakenMs, isSuccessful := uint64(10), true
	event := analysis.Event{SessionID: "s", ProjectID: "p", Tool: tool, Type: eventType, Target: target, InputHash: target, OutputHash: "same", TimeTakenMs: &timeTakenMs, IsSuccessful: &isSuccessful}
	for _, apply := range changes {
		apply(&event)
	}
	return event
}

func read(path string, changes ...change) analysis.Event {
	return newCall(enums.FileReadType, "Read", path, changes...)
}

func edit(path string, changes ...change) analysis.Event {
	return newCall(enums.FileWriteType, "Edit", path, changes...)
}

func run(command string, changes ...change) analysis.Event {
	return newCall(enums.CLICallType, "Bash", command, changes...)
}

func inOrder(events ...analysis.Event) []analysis.Event {
	for i := range events {
		events[i].EventID = fmt.Sprintf("e%03d", i)
		events[i].StartedAtUs = int64(i+1) * 1_000_000
	}
	return events
}

func summary(findings []Finding) string {
	lines := []string{}
	for _, finding := range findings {
		lines = append(lines, fmt.Sprintf("%s %s %s %dms %s wasted %s", finding.Rule, finding.ProjectID, finding.Subject, finding.WastedMs, strings.Join(finding.EventIDs, ","), strings.Join(finding.WastedEventIDs, ",")))
	}
	return strings.Join(lines, "\n")
}

func TestRepeatedReads(t *testing.T) {
	t.Parallel()
	otherPart := func(event *analysis.Event) { event.InputHash = "lines 50-90" }
	for name, test := range map[string]struct {
		events []analysis.Event
		want   string
	}{
		"three times":           {inOrder(read("/a"), read("/b"), read("/a"), run("ls"), read("/a")), "repeated_reads p Read /a 20ms e000,e002,e004 wasted e002,e004"},
		"only twice":            {inOrder(read("/a"), read("/a")), ""},
		"changed in between":    {inOrder(read("/a"), read("/a"), edit("/a"), read("/a", returns("new")), read("/a", returns("new"))), ""},
		"repeated, then new":    {inOrder(read("/a"), read("/a"), read("/a"), read("/a", returns("new"))), "repeated_reads p Read /a 20ms e000,e001,e002 wasted e001,e002"},
		"changed and back":      {inOrder(read("/a"), read("/a", returns("new")), read("/a"), read("/a", returns("new")), read("/a")), ""},
		"different agents":      {inOrder(read("/a"), read("/a", by("x")), read("/a", by("y")), read("/a", by("z"))), ""},
		"different parts":       {inOrder(read("/a"), read("/a", otherPart), read("/a"), read("/a", otherPart)), ""},
		"two parts, both often": {inOrder(read("/a"), read("/a"), read("/a"), read("/a", otherPart), read("/a", otherPart), read("/a", otherPart)), "repeated_reads p Read /a 40ms e000,e001,e002,e003,e004,e005 wasted e001,e002,e004,e005"},
		"failed reads":          {inOrder(read("/a", fails), read("/a", unknown), read("/a"), read("/a")), ""},
		"output not known":      {inOrder(read("/a", returns("")), read("/a", returns("")), read("/a", returns(""))), ""},
		"same command":          {inOrder(run("go test"), run("go test"), run("go test")), ""},
	} {
		if got := summary(FindInSession(test.events)); got != test.want {
			t.Errorf("%s:\ngot  %q\nwant %q", name, got, test.want)
		}
	}
}

func TestUnhelpfulCalls(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		events []analysis.Event
		want   string
	}{
		"three of one tool":  {inOrder(read("/a", scored(25)), read("/b", scored(0)), read("/c", scored(26)), read("/d", scored(10))), "unhelpful_calls p Read 30ms e000,e001,e003 wasted e000,e001,e003"},
		"three, mixed tools": {inOrder(read("/a", scored(0)), read("/b", scored(0)), run("ls", scored(0))), ""},
		"one, but long":      {inOrder(run("make", scored(5), takes(60_000))), "unhelpful_calls p Bash 60000ms e000 wasted e000"},
		"one, not so long":   {inOrder(run("make", scored(5), takes(59_999))), ""},
		"never scored":       {inOrder(read("/a"), read("/b"), read("/c"), read("/d", takes(100_000))), ""},
		"two projects":       {inOrder(read("/a", scored(0)), read("/b", scored(0)), read("/c", scored(0), project("q")), read("/d", scored(0), project("q"))), ""},
	} {
		if got := summary(FindInSession(test.events)); got != test.want {
			t.Errorf("%s:\ngot  %q\nwant %q", name, got, test.want)
		}
	}
	findings := FindInSession(inOrder(read("/a", scored(0)), read("/b", scored(90)), read("/c", scored(0)), read("/d"), read("/e", scored(0))))
	if len(findings) != 1 || findings[0].Message != "3 of 4 scored Read calls helped little or not at all." {
		t.Errorf("got %+v", findings)
	}
}

func TestRetryLoops(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		events []analysis.Event
		want   string
	}{
		"three in a row":        {inOrder(run("npm test", fails), run("npm test", fails), run("npm test", fails), run("npm test")), "retry_loops p Bash npm test 20ms e000,e001,e002 wasted e001,e002"},
		"reading in between":    {inOrder(run("npm test", fails), read("/a"), run("npm test", fails), read("/b"), run("npm test", fails)), "retry_loops p Bash npm test 20ms e000,e002,e004 wasted e002,e004"},
		"fixing in between":     {inOrder(run("npm test", fails), edit("/a"), run("npm test", fails), edit("/a"), run("npm test", fails)), ""},
		"another command":       {inOrder(run("npm test", fails), run("npm test", fails), run("npm install"), run("npm test", fails), run("npm test", fails)), ""},
		"another agent changes": {inOrder(run("npm test", fails), run("npm test", fails), edit("/a", by("x")), run("npm test", fails)), ""},
		"worked in between":     {inOrder(run("npm test", fails), run("npm test", fails), run("npm test"), run("npm test", fails)), ""},
		"result unknown":        {inOrder(run("npm test", fails), run("npm test", fails), run("npm test", unknown), run("npm test", fails)), ""},
		"missing file":          {inOrder(read("/no", fails), read("/no", fails), read("/a"), read("/no", fails)), "retry_loops p Read /no 20ms e000,e001,e003 wasted e001,e003"},
		"two loops, one name": {
			inOrder(run("npm test", fails), run("npm test", fails), run("npm test", fails), edit("/a"), run("npm test", fails), run("npm test", fails), run("npm test", fails)),
			"retry_loops p Bash npm test 40ms e000,e001,e002,e004,e005,e006 wasted e001,e002,e005,e006",
		},
		"different agents": {inOrder(read("/no", fails, by("x")), read("/no", fails, by("y")), read("/no", fails, by("z"))), ""},
	} {
		if got := summary(FindInSession(test.events)); got != test.want {
			t.Errorf("%s:\ngot  %q\nwant %q", name, got, test.want)
		}
	}
}

func TestRecurringFailures(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		events []analysis.Event
		want   string
	}{
		"three sessions":       {inOrder(run("npm test", fails, in("1")), run("npm test", fails, in("2")), run("npm test", fails, in("2")), run("npm test", fails, in("3")), run("ls", in("4"))), "recurring_failures p Bash npm test 40ms e000,e001,e002,e003 wasted e000,e001,e002,e003"},
		"two sessions":         {inOrder(run("npm test", fails, in("1")), run("npm test", fails, in("2")), run("npm test", fails, in("2"))), ""},
		"works in the end":     {inOrder(run("go test", fails, in("1")), run("go test", in("1")), run("go test", fails, in("2")), run("go test", fails, in("3"))), ""},
		"works elsewhere":      {inOrder(run("go test", in("0")), run("go test", fails, in("1")), run("go test", fails, in("2")), run("go test", fails, in("3"))), "recurring_failures p Bash go test 30ms e001,e002,e003 wasted e001,e002,e003"},
		"other projects":       {inOrder(run("x", fails, in("1")), run("x", fails, in("2"), project("q")), run("x", fails, in("3"), project("r"))), ""},
		"unknown results":      {inOrder(run("x", unknown, in("1")), run("x", unknown, in("2")), run("x", unknown, in("3"))), ""},
		"unreadable command":   {inOrder(run("", fails, in("1")), run("", fails, in("2")), run("", fails, in("3"))), ""},
		"cut off command name": {inOrder(run("a, b, ...", fails, in("1")), run("a, b, ...", fails, in("2")), run("a, b, ...", fails, in("3"))), ""},
		"tool without target":  {inOrder(newCall(enums.MCPCallType, "mcp__x", "", fails, in("1")), newCall(enums.MCPCallType, "mcp__x", "", fails, in("2")), newCall(enums.MCPCallType, "mcp__x", "", fails, in("3"))), "recurring_failures p mcp__x 30ms e000,e001,e002 wasted e000,e001,e002"},
	} {
		if got := summary(FindInProject(test.events)); got != test.want {
			t.Errorf("%s:\ngot  %q\nwant %q", name, got, test.want)
		}
	}
	atOnce := inOrder(run("x", fails, in("1")), run("x", fails, in("2")), run("x", fails, in("3")), run("y", in("4")))
	for i := range atOnce {
		atOnce[i].StartedAtUs = 5
	}
	findings := FindInProject(atOnce)
	if len(findings) != 1 || findings[0].WastedMs != 30 || findings[0].Message != "It failed in 3 of the last 4 sessions and never worked in those 3." {
		t.Errorf("got %+v", findings)
	}
}

func TestRandomEvents(t *testing.T) {
	t.Parallel()
	found := map[string]int{}
	for range 400 {
		events := make([]analysis.Event, 0, 60)
		for range rand.IntN(60) {
			target := []string{"a", "b"}[rand.IntN(2)]
			event := []analysis.Event{read(target), read(target), edit(target), run(target), run(target), {Type: enums.UserPromptType}}[rand.IntN(6)]
			event.SessionID, event.ProjectID = fmt.Sprint(rand.IntN(4)), fmt.Sprint(rand.IntN(2))
			if rand.IntN(3) == 0 {
				event.AgentID = "x"
			}
			if rand.IntN(2) == 0 && event.IsSuccessful != nil {
				fails(&event)
			}
			if rand.IntN(3) == 0 {
				event.UsefulnessPercentage = new(rand.UintN(60))
			}
			events = append(events, event)
		}
		events = inOrder(events...)
		original := slices.Clone(events)
		for name, find := range map[string]func([]analysis.Event) []Finding{"session": FindInSession, "project": FindInProject} {
			findings := find(events)
			seen := map[string]bool{}
			for _, finding := range findings {
				found[finding.Rule]++
				key := finding.Rule + "|" + finding.ProjectID + "|" + finding.Subject
				if seen[key] || finding.Message == "" || finding.Suggestion == "" || len(finding.WastedEventIDs) == 0 {
					t.Fatalf("%s: repeated or incomplete finding %+v", name, finding)
				}
				seen[key] = true
				if !slices.IsSorted(finding.EventIDs) || len(slices.Compact(slices.Clone(finding.EventIDs))) != len(finding.EventIDs) {
					t.Fatalf("%s: events are not in order: %v", name, finding.EventIDs)
				}
				for _, id := range finding.WastedEventIDs {
					if !slices.Contains(finding.EventIDs, id) {
						t.Fatalf("%s: wasted event %q is not part of the finding", name, id)
					}
				}
			}
			shuffled := slices.Clone(events)
			rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
			if !reflect.DeepEqual(find(shuffled), findings) || !reflect.DeepEqual(events, original) {
				t.Fatalf("%s: the result depends on the order, or the input was changed", name)
			}
		}
	}
	if len(found) != 4 {
		t.Fatalf("some rules never found anything: %v", found)
	}
	if findings := FindInSession(nil); findings == nil || len(findings) != 0 {
		t.Fatalf("got %+v", findings)
	}
}
