package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/validator"
)

type recordingRepository struct {
	repository.Repository
	mutex    sync.Mutex
	rejected []repository.RejectedEvent
	saveFact func(fact repository.Fact) error
	before   func(function string, id string) error
}

func (r *recordingRepository) call(function string, id string) error {
	if r.before == nil {
		return nil
	}
	return r.before(function, id)
}

func (r *recordingRepository) GetSessionFacts(ctx context.Context, sessionID string) ([]repository.Fact, error) {
	facts, err := r.Repository.GetSessionFacts(ctx, sessionID)
	return facts, errors.Join(err, r.call("GetSessionFacts", sessionID))
}

func (r *recordingRepository) SaveProjectFindings(ctx context.Context, params repository.SaveProjectFindingsParams) error {
	if err := r.call("SaveProjectFindings", params.ProjectID); err != nil {
		return err
	}
	return r.Repository.SaveProjectFindings(ctx, params)
}

func (r *recordingRepository) SaveSessionAnalysis(ctx context.Context, params repository.SaveSessionAnalysisParams) (bool, error) {
	if err := r.call("SaveSessionAnalysis", params.Session.SessionID); err != nil {
		return false, err
	}
	return r.Repository.SaveSessionAnalysis(ctx, params)
}

func (r *recordingRepository) PostponeSession(ctx context.Context, params repository.PostponeSessionParams) error {
	if err := r.call("PostponeSession", params.SessionID); err != nil {
		return err
	}
	return r.Repository.PostponeSession(ctx, params)
}

func (r *recordingRepository) SaveFact(ctx context.Context, fact repository.Fact) error {
	if r.saveFact != nil {
		return r.saveFact(fact)
	}
	return r.Repository.SaveFact(ctx, fact)
}

func (r *recordingRepository) SaveRejectedEvent(ctx context.Context, event repository.RejectedEvent) error {
	r.mutex.Lock()
	r.rejected = append(r.rejected, event)
	r.mutex.Unlock()
	return r.Repository.SaveRejectedEvent(ctx, event)
}

func newTestService(t *testing.T) (Service, *recordingRepository) {
	t.Helper()
	database, err := repository.NewRepository(filepath.Join(t.TempDir(), "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}
	recorder := &recordingRepository{Repository: database}
	s := NewService(recorder, &fakeClient{})
	t.Cleanup(func() { _ = s.Close() })
	return s, recorder
}

func newMessage(id string, second int) []byte {
	return fmt.Appendf(nil, `{"id":%q,"session_id":" s ","agent":"CLAUDE_CODE","project_id":"p","working_directory":"/work/","type":"CLI_CALL","name":"Bash","external_id":"ignored","input":{"command":"cd x && npm test"},"output":{"stdout":"hunter2"},"time_taken_ms":12,"is_successful":false,"usefulness_percentage":null,"goal":" run \"tests\" ","started_at":"2026-12-26T10:00:%02d.5Z","status":"PUBLISHED"}`, id, second)
}

func getFacts(t *testing.T, s Service, request dto.GetSessionFactsRequest) []dto.Fact {
	t.Helper()
	response, err := s.GetSessionFacts(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	return response.Facts
}

func TestHandleEvent(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	for _, message := range [][]byte{newMessage("b", 2), newMessage("a", 1), newMessage("b", 2)} {
		if err := s.HandleEvent(t.Context(), message); err != nil {
			t.Fatal(err)
		}
	}
	facts := getFacts(t, s, dto.GetSessionFactsRequest{SessionID: " s"})
	if len(facts) != 2 || facts[0].EventID != "a" || facts[1].EventID != "b" || len(recorder.rejected) != 0 {
		t.Fatalf("got %+v and rejected %+v", facts, recorder.rejected)
	}
	timeTakenMs, isSuccessful := uint64(12), false
	want := dto.Fact{
		EventID: "a", SessionID: "s", Agent: "CLAUDE_CODE", ProjectID: "p", Tool: "Bash", Type: enums.CLICallType,
		Target: "npm test", InputHash: facts[1].InputHash, OutputHash: facts[1].OutputHash, StartedAt: "2026-12-26T10:00:01.5Z",
		TimeTakenMs: &timeTakenMs, IsSuccessful: &isSuccessful, Goal: `run "tests"`,
	}
	if !reflect.DeepEqual(facts[0], want) || len(want.InputHash) != 64 || len(want.OutputHash) != 64 {
		t.Fatalf("got  %+v\nwant %+v", facts[0], want)
	}
}

func TestEveryFieldIsMapped(t *testing.T) {
	t.Parallel()
	s, _ := newTestService(t)
	message := `{"id":"e","session_id":"s","parent_session_id":"parent","turn_id":"turn","agent":"CLAUDE_CODE","agent_id":"agent","project_id":"p","working_directory":"/work","type":"SUBAGENT_CALL","name":"Agent","input":{"subagent_type":"Explore"},"output":{"agentId":"started"},"time_taken_ms":1,"is_successful":true,"usefulness_percentage":5,"goal":"g","model":"us.anthropic.Claude-Opus-5-6-20260901-v1:0","effort":" HIGH ","input_tokens":1,"output_tokens":2,"cache_read_tokens":3,"cache_write_tokens":4,"started_at":"2026-12-26T10:00:00Z"}`
	if err := s.HandleEvent(t.Context(), []byte(message)); err != nil {
		t.Fatal(err)
	}
	facts := getFacts(t, s, dto.GetSessionFactsRequest{SessionID: "s"})
	if len(facts) != 1 {
		t.Fatalf("got %+v", facts)
	}
	fields := reflect.ValueOf(facts[0])
	for i := range fields.NumField() {
		if fields.Field(i).IsZero() && fields.Type().Field(i).Name != "OnlyReads" {
			t.Errorf("%s is empty", fields.Type().Field(i).Name)
		}
	}
	if facts[0].AgentID != "agent" || facts[0].StartedAgentID != "started" || facts[0].ParentSessionID != "parent" || facts[0].TurnID != "turn" || facts[0].Model != "claude-opus-5-6" || facts[0].Effort != "high" || facts[0].InputTokens != 1 || facts[0].OutputTokens != 2 || facts[0].CacheReadTokens != 3 || facts[0].CacheWriteTokens != 4 {
		t.Errorf("got %+v", facts[0])
	}
}

func TestBadEventsAreRejectedAndSkipped(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	bad := map[string]string{
		"":                                   "message is not a valid event",
		"{":                                  "message is not a valid event",
		"null":                               "id cannot be empty",
		`["hunter2"]`:                        "message is not a valid event",
		`{"id":"hunter2","input":"hunter2"}`: "message is not a valid event",
		`{"id":"x","session_id":" "}`:        "session_id cannot be empty",
		`{"id":"x","session_id":"s","project_id":"p","type":"T","started_at":"hunter2"}`:                             "started_at must be an RFC 3339 timestamp",
		strings.Replace(string(newMessage("x", 1)), `"time_taken_ms":12`, `"time_taken_ms":18446744073709551615`, 1): "time_taken_ms must be at most 31536000000, got 18446744073709551615",
		strings.Replace(string(newMessage("x", 1)), `"time_taken_ms":12`, `"time_taken_ms":-1`, 1):                   "message is not a valid event",
	}
	for message, reason := range bad {
		recorder.rejected = nil
		for range 2 {
			if err := s.HandleEvent(t.Context(), []byte(message)); err != nil {
				t.Fatalf("%s: %v", message, err)
			}
		}
		if len(recorder.rejected) != 2 || recorder.rejected[0] != recorder.rejected[1] || recorder.rejected[0].Reason != reason {
			t.Errorf("%s: got %+v", message, recorder.rejected)
		}
		if strings.Contains(recorder.rejected[0].Reason+recorder.rejected[0].EventID, "hunter2") {
			t.Errorf("%s: part of the message was saved: %+v", message, recorder.rejected[0])
		}
	}
	if err := s.HandleEvent(t.Context(), newMessage("good", 1)); err != nil {
		t.Fatal(err)
	}
	if facts := getFacts(t, s, dto.GetSessionFactsRequest{SessionID: "s"}); len(facts) != 1 {
		t.Fatalf("got %+v", facts)
	}
}

func TestDatabaseProblemsAreRetried(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	recorder.saveFact = func(repository.Fact) error { return errors.New("disk is full") }
	if err := s.HandleEvent(t.Context(), newMessage("a", 1)); err == nil {
		t.Fatal("want an error")
	}
	recorder.saveFact = func(repository.Fact) error { panic("driver bug") }
	if err := s.HandleEvent(t.Context(), newMessage("a", 1)); err == nil {
		t.Fatal("want an error")
	}
	recorder.saveFact = nil
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, message := range []string{string(newMessage("a", 1)), "{"} {
		if err := s.HandleEvent(t.Context(), []byte(message)); err == nil {
			t.Fatal("want an error when the database is closed")
		}
	}
	if len(recorder.rejected) != 1 {
		t.Fatalf("a good event was rejected: %+v", recorder.rejected)
	}
}

func TestReadingResults(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	for second := range 25 {
		if err := s.HandleEvent(t.Context(), newMessage(fmt.Sprintf("e%02d", second), second)); err != nil {
			t.Fatal(err)
		}
	}

	before, err := s.GetSessionByID(t.Context(), dto.GetSessionByIDRequest{SessionID: "s"})
	if err != nil || before.Session != nil || before.Findings == nil || len(before.Findings) != 0 {
		t.Fatalf("not analysed yet: got %+v %v", before, err)
	}
	pending, err := recorder.GetPendingSessions(t.Context(), 0)
	if err != nil || len(pending) != 1 {
		t.Fatalf("got %+v %v", pending, err)
	}
	average, slowest := 42.5, uint64(9)
	saved, err := recorder.SaveSessionAnalysis(t.Context(), repository.SaveSessionAnalysisParams{
		Version: pending[0].Version,
		Session: repository.Session{
			SessionID: "s", ProjectIDs: []string{"p"}, FirstStartedAtUs: 1_000_000, LastEndedAtUs: 2_500_000, Calls: 25, FailedCalls: 24, ScoredCalls: 23,
			AverageUsefulness: &average, ActiveMs: 22, WastedMs: 21, Subagents: 20, Tools: []repository.ToolStats{{Tool: "Bash", Calls: 25, SlowestMs: &slowest}}, Models: []repository.ModelStats{{Model: "m", Calls: 25, OutputTokens: 7}},
		},
		Findings: []repository.Finding{
			{Rule: "retry", ProjectID: "p", Subject: "npm test", Message: "m", Suggestion: "g", WastedMs: 5, EventIDs: []string{"e02", "e01"}, Models: []string{"m"}},
			{Rule: "waste", ProjectID: "p", Subject: "x"},
		},
	})
	if err != nil || !saved {
		t.Fatalf("got %v %v", saved, err)
	}

	wantSession := dto.Session{
		SessionID: "s", ProjectIDs: []string{"p"}, StartedAt: "1970-01-01T00:00:01Z", EndedAt: "1970-01-01T00:00:02.5Z", Calls: 25, FailedCalls: 24, ScoredCalls: 23,
		AverageUsefulness: &average, ActiveMs: 22, WastedMs: 21, Subagents: 20, Tools: []dto.ToolStats{{Tool: "Bash", Calls: 25, SlowestMs: &slowest}}, Models: []dto.ModelStats{{Model: "m", Calls: 25, OutputTokens: 7}},
	}
	after, err := s.GetSessionByID(t.Context(), dto.GetSessionByIDRequest{SessionID: " s "})
	if err != nil || !reflect.DeepEqual(after.Session, &wantSession) || len(after.Findings) != 2 {
		t.Fatalf("got %+v %v", after, err)
	}
	wantFinding := dto.Finding{
		FindingID: after.Findings[0].FindingID, Rule: "retry", SessionID: "s", ProjectID: "p", Subject: "npm test", Message: "m", Suggestion: "g",
		WastedMs: 5, EventIDs: []string{"e01", "e02"}, Models: []string{"m"},
	}
	if !reflect.DeepEqual(after.Findings[0], wantFinding) {
		t.Fatalf("got %+v", after.Findings[0])
	}
	for project, want := range map[string]int{"": 1, " p ": 1, "other": 0} {
		sessions, err := s.GetSessions(t.Context(), dto.GetSessionsRequest{ProjectID: project})
		if err != nil || sessions.Sessions == nil || len(sessions.Sessions) != want || (want == 1 && !reflect.DeepEqual(sessions.Sessions[0], wantSession)) {
			t.Fatalf("project %q: got %+v %v", project, sessions, err)
		}
	}

	for range 2 {
		if result, err := s.DismissFinding(t.Context(), dto.DismissFindingRequest{FindingID: wantFinding.FindingID}); err != nil || !result.Dismissed {
			t.Fatalf("got %+v %v", result, err)
		}
	}
	if result, err := s.DismissFinding(t.Context(), dto.DismissFindingRequest{FindingID: "gone"}); err != nil || result.Dismissed {
		t.Fatalf("got %+v %v", result, err)
	}
	wantFinding.IsDismissed = true
	for name, test := range map[string]struct {
		request dto.GetFindingsRequest
		want    int
	}{
		"visible":   {dto.GetFindingsRequest{SessionID: "s"}, 1},
		"dismissed": {dto.GetFindingsRequest{Rule: " retry ", ProjectID: "p", IncludeDismissed: true}, 1},
		"all":       {dto.GetFindingsRequest{IncludeDismissed: true}, 2},
		"none":      {dto.GetFindingsRequest{SessionID: "other"}, 0},
	} {
		response, err := s.GetFindings(t.Context(), test.request)
		if err != nil || response.Findings == nil || len(response.Findings) != test.want {
			t.Fatalf("%s: got %+v %v", name, response, err)
		}
		if name == "dismissed" && !reflect.DeepEqual(response.Findings[0], wantFinding) {
			t.Fatalf("got %+v", response.Findings[0])
		}
	}
}

func TestPages(t *testing.T) {
	t.Parallel()
	s, _ := newTestService(t)
	for second := range 25 {
		if err := s.HandleEvent(t.Context(), newMessage(fmt.Sprintf("e%02d", second), second)); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct{ offset, limit, want uint }{{0, 0, 20}, {20, 0, 5}, {0, 100, 25}, {24, 1, 1}, {25, 10, 0}, {1 << 30, 100, 0}} {
		facts := getFacts(t, s, dto.GetSessionFactsRequest{SessionID: "s", Offset: test.offset, Limit: test.limit})
		if facts == nil || uint(len(facts)) != test.want || (test.want > 0 && facts[0].EventID != fmt.Sprintf("e%02d", test.offset)) {
			t.Errorf("%+v: got %d facts", test, len(facts))
		}
	}
	if facts := getFacts(t, s, dto.GetSessionFactsRequest{SessionID: "unknown"}); facts == nil || len(facts) != 0 {
		t.Errorf("got %+v", facts)
	}
}

func TestInvalidRequests(t *testing.T) {
	t.Parallel()
	s, _ := newTestService(t)
	call := func(_ any, err error) error { return err }
	for name, err := range map[string]error{
		"sessions limit":  call(s.GetSessions(t.Context(), dto.GetSessionsRequest{Limit: 101})),
		"sessions offset": call(s.GetSessions(t.Context(), dto.GetSessionsRequest{Offset: 1 << 40})),
		"session id":      call(s.GetSessionByID(t.Context(), dto.GetSessionByIDRequest{SessionID: " "})),
		"facts id":        call(s.GetSessionFacts(t.Context(), dto.GetSessionFactsRequest{})),
		"facts limit":     call(s.GetSessionFacts(t.Context(), dto.GetSessionFactsRequest{SessionID: "s", Limit: 101})),
		"findings limit":  call(s.GetFindings(t.Context(), dto.GetFindingsRequest{Limit: 101})),
		"finding id":      call(s.DismissFinding(t.Context(), dto.DismissFindingRequest{})),
	} {
		if !validator.IsValidationError(err) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestManyEventsAndReads(t *testing.T) {
	t.Parallel()
	s, _ := newTestService(t)
	var group sync.WaitGroup
	for worker := range 8 {
		group.Go(func() {
			for number := range 50 {
				if err := s.HandleEvent(t.Context(), newMessage(fmt.Sprintf("%d-%d", worker, number%40), number)); err != nil {
					t.Error(err)
				}
				if _, err := s.GetSessionFacts(t.Context(), dto.GetSessionFactsRequest{SessionID: "s"}); err != nil {
					t.Error(err)
				}
				if _, err := s.GetSessionByID(t.Context(), dto.GetSessionByIDRequest{SessionID: "s"}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	group.Wait()
	total := 0
	for offset := uint(0); ; offset += 100 {
		facts := getFacts(t, s, dto.GetSessionFactsRequest{SessionID: "s", Offset: offset, Limit: 100})
		total += len(facts)
		if len(facts) < 100 {
			break
		}
	}
	if total != 8*40 {
		t.Fatalf("got %d facts", total)
	}
}
