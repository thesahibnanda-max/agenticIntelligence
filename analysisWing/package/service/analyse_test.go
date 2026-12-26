package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
)

type testEvent struct {
	id, session, project, agent, tool, input, output string
	second, ms                                       int
	failed                                           bool
	score                                            string
}

func (e testEvent) message() []byte {
	types := map[string]string{"Read": "FILE_READ", "Edit": "FILE_WRITE", "Bash": "CLI_CALL", "Agent": "SUBAGENT_CALL"}
	inputs := map[string]string{"Read": "file_path", "Edit": "file_path", "Bash": "command", "Agent": "subagent_type"}
	score := e.score
	if score == "" {
		score = "null"
	}
	return fmt.Appendf(nil, `{"id":%q,"session_id":%q,"agent":"CLAUDE_CODE","agent_id":%q,"project_id":%q,"working_directory":"/work","type":%q,"name":%q,"input":{%q:%q},"output":{"agentId":%q},"time_taken_ms":%d,"is_successful":%t,"usefulness_percentage":%s,"goal":"g","started_at":"2026-12-26T%02d:%02d:%02dZ"}`,
		e.id, e.session, e.agent, e.project, types[e.tool], e.tool, inputs[e.tool], e.input, e.output, e.ms, !e.failed, score, e.second/3600, e.second/60%60, e.second%60)
}

func handle(t *testing.T, s Service, events ...testEvent) {
	t.Helper()
	for _, event := range events {
		if err := s.HandleEvent(t.Context(), event.message()); err != nil {
			t.Fatal(err)
		}
	}
}

func analyse(t *testing.T, s Service) {
	t.Helper()
	if err := s.AnalysePending(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func allResults(t *testing.T, s Service) ([]dto.Session, []dto.Finding) {
	t.Helper()
	sessions, err := s.GetSessions(t.Context(), dto.GetSessionsRequest{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	findings, err := s.GetFindings(t.Context(), dto.GetFindingsRequest{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	return sessions.Sessions, findings.Findings
}

func countPending(t *testing.T, repository *recordingRepository) int {
	t.Helper()
	pending, err := repository.GetPendingSessions(t.Context(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	return len(pending)
}

func TestAnalysePending(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	analyse(t, s)
	handle(t, s,
		testEvent{id: "1", session: "s", project: "p", tool: "Read", input: "/a", output: "x", second: 1, ms: 100, score: "80"},
		testEvent{id: "2", session: "s", project: "p", tool: "Read", input: "/a", output: "x", second: 2, ms: 200, score: "0"},
		testEvent{id: "3", session: "s", project: "p", tool: "Read", input: "/a", output: "x", second: 3, ms: 300, score: "10"},
		testEvent{id: "4", session: "s", project: "p", tool: "Read", input: "/b", output: "y", second: 4, ms: 400, score: "20"},
		testEvent{id: "5", session: "s", project: "q", tool: "Agent", input: "Explore", output: "sub", second: 5, ms: 5000},
		testEvent{id: "6", session: "s", project: "q", agent: "other", tool: "Bash", input: "cd x && npm test", second: 6, ms: 1000, failed: true},
	)
	analyse(t, s)

	response, err := s.GetSessionByID(t.Context(), dto.GetSessionByIDRequest{SessionID: "s"})
	if err != nil || response.Session == nil {
		t.Fatalf("got %+v %v", response, err)
	}
	session := *response.Session
	if session.Calls != 6 || session.FailedCalls != 1 || session.ScoredCalls != 4 || *session.AverageUsefulness != 27.5 || session.Subagents != 2 ||
		!reflect.DeepEqual(session.ProjectIDs, []string{"p", "q"}) || session.StartedAt != "2026-12-26T00:00:01Z" || session.EndedAt != "2026-12-26T00:00:10Z" ||
		session.ActiveMs != 6000 || len(session.Tools) != 3 || session.Tools[0].Tool != "Agent" {
		t.Errorf("got %+v", session)
	}
	if session.WastedMs != 900 {
		t.Errorf("calls wasted twice should count once: got %d ms", session.WastedMs)
	}
	if len(response.Findings) != 2 || response.Findings[0].Rule != "unhelpful_calls" || response.Findings[0].WastedMs != 900 ||
		response.Findings[1].Rule != "repeated_reads" || response.Findings[1].WastedMs != 500 || response.Findings[1].Subject != "Read /a" ||
		!reflect.DeepEqual(response.Findings[1].EventIDs, []string{"1", "2", "3"}) {
		t.Errorf("got %+v", response.Findings)
	}
	if countPending(t, recorder) != 0 {
		t.Error("the session is still pending")
	}
}

func TestFindingsAcrossSessions(t *testing.T) {
	t.Parallel()
	s, _ := newTestService(t)
	recurring := func() []dto.Finding {
		response, err := s.GetFindings(t.Context(), dto.GetFindingsRequest{ProjectID: "p", Rule: "recurring_failures"})
		if err != nil {
			t.Fatal(err)
		}
		return response.Findings
	}
	for number := range 3 {
		if len(recurring()) != 0 {
			t.Fatalf("too early after %d sessions", number)
		}
		handle(t, s, testEvent{id: fmt.Sprint(number), session: fmt.Sprintf("s%d", number), project: "p", tool: "Bash", input: "npm test", second: number, ms: 10, failed: true})
		analyse(t, s)
	}
	if got := recurring(); len(got) != 1 || got[0].SessionID != "" || got[0].Subject != "Bash npm test" || len(got[0].EventIDs) != 3 {
		t.Fatalf("got %+v", got)
	}
	for number := 3; number < 11; number++ {
		handle(t, s, testEvent{id: fmt.Sprint(number), session: fmt.Sprintf("s%d", number), project: "p", tool: "Read", input: "/a", second: number, ms: 10})
	}
	analyse(t, s)
	if got := recurring(); len(got) != 0 {
		t.Fatalf("only two of the last 10 sessions failed, got %+v", got)
	}
}

func TestResultsDoNotDependOnTiming(t *testing.T) {
	t.Parallel()
	var events []testEvent
	for number := range 400 {
		event := testEvent{
			id: fmt.Sprintf("e%03d", number), session: fmt.Sprintf("s%02d", rand.IntN(14)), project: fmt.Sprintf("p%d", rand.IntN(2)),
			tool: []string{"Read", "Edit", "Bash", "Agent"}[rand.IntN(4)], input: []string{"a", "b"}[rand.IntN(2)], output: []string{"", "x"}[rand.IntN(2)],
			second: rand.IntN(5000), ms: rand.IntN(3000), failed: rand.IntN(2) == 0,
		}
		if rand.IntN(2) == 0 {
			event.score = fmt.Sprint(rand.IntN(60))
		}
		if rand.IntN(4) == 0 {
			event.agent = "x"
		}
		events = append(events, event)
	}
	atOnce, _ := newTestService(t)
	handle(t, atOnce, events...)
	analyse(t, atOnce)
	wantSessions, wantFindings := allResults(t, atOnce)
	if len(wantSessions) != 14 || len(wantFindings) == 0 {
		t.Fatalf("got %d sessions and %d findings", len(wantSessions), len(wantFindings))
	}

	for range 2 {
		s, _ := newTestService(t)
		shuffled := slices.Clone(events)
		rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		var group sync.WaitGroup
		for part := range slices.Chunk(shuffled, 100) {
			group.Go(func() {
				for _, event := range part {
					if err := s.HandleEvent(t.Context(), event.message()); err != nil {
						t.Error(err)
					}
				}
			})
		}
		done := make(chan struct{})
		var analysing sync.WaitGroup
		for range 3 {
			analysing.Go(func() {
				for {
					select {
					case <-done:
						return
					default:
						if err := s.AnalysePending(t.Context()); err != nil {
							t.Error(err)
							return
						}
					}
				}
			})
		}
		group.Wait()
		close(done)
		analysing.Wait()
		analyse(t, s)
		sessions, findings := allResults(t, s)
		if !reflect.DeepEqual(sessions, wantSessions) || !reflect.DeepEqual(findings, wantFindings) {
			t.Fatal("results depend on when the events arrived")
		}
	}
}

func TestLateEventIsNotMissed(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	handle(t, s, testEvent{id: "1", session: "s", project: "p", tool: "Read", input: "/a", second: 1, ms: 1})
	recorder.before = func(function string, _ string) error {
		if function == "SaveSessionAnalysis" {
			recorder.before = nil
			handle(t, s, testEvent{id: "2", session: "s", project: "p", tool: "Read", input: "/b", second: 2, ms: 1})
		}
		return nil
	}
	analyse(t, s)
	if countPending(t, recorder) != 1 {
		t.Fatal("the late event was missed")
	}
	analyse(t, s)
	if sessions, _ := allResults(t, s); len(sessions) != 1 || sessions[0].Calls != 2 || countPending(t, recorder) != 0 {
		t.Fatalf("got %+v", sessions)
	}
}

func TestFailingSessionDoesNotBlockOthers(t *testing.T) {
	t.Parallel()
	for name, failure := range map[string]func() error{
		"error": func() error { return errors.New("broken") },
		"panic": func() error { panic("broken") },
	} {
		s, recorder := newTestService(t)
		for number, session := range []string{"a", "bad", "c"} {
			handle(t, s, testEvent{id: session, session: session, project: session, tool: "Read", input: "/a", second: number, ms: 1})
		}
		recorder.before = func(function string, id string) error {
			if id == "bad" && function != "PostponeSession" {
				return failure()
			}
			return nil
		}
		if err := s.AnalysePending(t.Context()); err == nil || !strings.Contains(err.Error(), `session "bad"`) || !strings.Contains(err.Error(), "broken") {
			t.Fatalf("%s: got %v", name, err)
		}
		if sessions, _ := allResults(t, s); len(sessions) != 2 {
			t.Fatalf("%s: got %+v", name, sessions)
		}
		analyse(t, s)
		recorder.before = nil
		handle(t, s, testEvent{id: "bad2", session: "bad", project: "bad", tool: "Read", input: "/a", second: 9, ms: 1})
		analyse(t, s)
		if sessions, _ := allResults(t, s); len(sessions) != 3 || countPending(t, recorder) != 0 {
			t.Fatalf("%s: a new event should bring the session back, got %+v", name, sessions)
		}
	}
}

func TestProjectFindingsAreSavedFirst(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	handle(t, s,
		testEvent{id: "1", session: "a", project: "p", tool: "Read", input: "/a", second: 1, ms: 1},
		testEvent{id: "2", session: "a", project: "q", tool: "Read", input: "/a", second: 2, ms: 1},
		testEvent{id: "3", session: "b", project: "p", tool: "Read", input: "/a", second: 3, ms: 1},
	)
	var calls []string
	recorder.before = func(function string, id string) error {
		if function != "GetSessionFacts" {
			calls = append(calls, function+" "+id)
		}
		return nil
	}
	analyse(t, s)
	if want := []string{"SaveProjectFindings p", "SaveProjectFindings q", "SaveSessionAnalysis a", "SaveSessionAnalysis b"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("got %v", calls)
	}

	handle(t, s, testEvent{id: "4", session: "a", project: "p", tool: "Read", input: "/a", second: 4, ms: 1}, testEvent{id: "5", session: "b", project: "p", tool: "Read", input: "/a", second: 5, ms: 1})
	calls = nil
	record := recorder.before
	recorder.before = func(function string, id string) error {
		_ = record(function, id)
		if function == "SaveProjectFindings" || function == "PostponeSession" {
			return errors.New("disk is full")
		}
		return nil
	}
	if err := s.AnalysePending(t.Context()); err == nil {
		t.Fatal("want an error")
	}
	if want := []string{"SaveProjectFindings p", "PostponeSession a"}; !reflect.DeepEqual(calls, want) || countPending(t, recorder) != 2 {
		t.Fatalf("it should stop when the database can't be written, got %v", calls)
	}
}

func TestOverlappingRunsKeepTheNewestFindings(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	failure := func(number int) testEvent {
		return testEvent{id: fmt.Sprint(number), session: fmt.Sprint(number), project: "p", tool: "Bash", input: "npm test", second: number, ms: 1, failed: true}
	}
	handle(t, s, failure(1), failure(2))

	secondRun := make(chan error, 1)
	var hasStarted atomic.Bool
	recorder.before = func(function string, _ string) error {
		if function != "SaveProjectFindings" || !hasStarted.CompareAndSwap(false, true) {
			return nil
		}
		handle(t, s, failure(3))
		finished := make(chan struct{})
		go func() {
			secondRun <- s.AnalysePending(context.Background())
			close(finished)
		}()
		select {
		case <-finished:
		case <-time.After(300 * time.Millisecond):
		}
		return nil
	}
	analyse(t, s)
	if err := <-secondRun; err != nil {
		t.Fatal(err)
	}
	if _, findings := allResults(t, s); len(findings) != 1 || len(findings[0].EventIDs) != 3 {
		t.Fatalf("an older run replaced newer findings: %+v", findings)
	}
}

func TestStoppingWhileAnalysing(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	for number := range 5 {
		handle(t, s, testEvent{id: fmt.Sprint(number), session: fmt.Sprint(number), project: "p", tool: "Read", input: "/a", second: number, ms: 1})
	}
	ctx, cancel := context.WithCancel(t.Context())
	recorder.before = func(function string, id string) error {
		if function == "SaveSessionAnalysis" && id == "2" {
			cancel()
		}
		if function == "PostponeSession" {
			t.Error("stopping is not a failure")
		}
		return nil
	}
	if err := s.AnalysePending(ctx); err != nil {
		t.Fatal(err)
	}
	if left := countPending(t, recorder); left != 3 {
		t.Fatalf("%d sessions left", left)
	}
	recorder.before = nil
	analyse(t, s)
	if sessions, _ := allResults(t, s); len(sessions) != 5 {
		t.Fatalf("got %d sessions", len(sessions))
	}
}
