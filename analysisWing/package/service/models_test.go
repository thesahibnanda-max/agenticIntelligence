package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/validator"
)

type modelTask struct {
	session, turn, agent, model, effort, project string
	reads, failures                              int
	hour                                         int
}

func (m modelTask) handle(t *testing.T, s Service) {
	t.Helper()
	send := func(id string, second int, more map[string]any) {
		event := map[string]any{
			"id": strings.Join([]string{m.session, m.turn, m.agent, id}, "/"), "session_id": m.session, "turn_id": m.turn, "agent_id": m.agent, "agent": "CLAUDE_CODE", "project_id": m.project, "working_directory": "/work",
			"model": m.model, "effort": m.effort, "started_at": time.Date(2026, 12, 1, m.hour, 0, second, 0, time.UTC).Format(time.RFC3339), "goal": "g",
		}
		for key, value := range more {
			event[key] = value
		}
		message, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.HandleEvent(t.Context(), message); err != nil {
			t.Fatal(err)
		}
	}
	for i := range m.reads {
		send(fmt.Sprint("read", i), i, map[string]any{"type": "FILE_READ", "name": "Read", "input": map[string]any{"file_path": fmt.Sprint("/work/", i)}, "output": i, "time_taken_ms": 100, "is_successful": i >= m.failures})
	}
	send("answer", m.reads, map[string]any{"type": "MODEL_RESPONSE", "input": map[string]any{}, "input_tokens": 1, "output_tokens": 10, "cache_read_tokens": 100, "cache_write_tokens": 1000})
}

func TestModelsAreCompared(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	for i := range 60 {
		big := modelTask{session: fmt.Sprint("s", i%6), turn: fmt.Sprint("t", i), model: "claude-big-5[1m]", effort: "high", project: "p", reads: 4, hour: i}
		small, bad := big, big
		small.agent, small.model = "", "claude-small-5-20260101"
		small.session = "small" + small.session
		bad.model, bad.failures, bad.session = "claude-bad-5", 3, "bad"+bad.session
		for _, task := range []modelTask{big, small, bad} {
			task.handle(t, s)
		}
	}
	modelTask{session: "s0", turn: "t0", agent: "sub", model: "claude-small-5", effort: "high", project: "p", reads: 1}.handle(t, s)
	analyse(t, s)

	models, err := s.GetModels(t.Context(), dto.GetModelsRequest{ProjectID: " p "})
	if err != nil || len(models.Models) != 3 || models.Models[0].Model != "claude-small-5" || models.Models[0].Tasks != 61 || len(models.Models[0].Groups) != 2 || models.Models[0].OutputTokens != 610 || models.Models[0].Calls != 241 {
		t.Fatalf("got %+v %v", models, err)
	}
	if other, err := s.GetModels(t.Context(), dto.GetModelsRequest{ProjectID: "q"}); err != nil || other.Models == nil || len(other.Models) != 0 {
		t.Errorf("got %+v %v", other, err)
	}

	compare := func(first string, second string) dto.ModelComparison {
		t.Helper()
		result, err := s.CompareModels(t.Context(), dto.CompareModelsRequest{ProjectID: "p", FirstModel: first, SecondModel: second})
		if err != nil || len(result.Comparisons) == 0 {
			t.Fatalf("got %+v %v", result, err)
		}
		return result.Comparisons[0]
	}
	if got := compare("claude-big-5", "Claude-Small-5[1m]"); got.Result != enums.EqualResult || got.Kind != enums.ExploringTask || got.Effort != "high" || got.IsSubagent || got.First.Tasks != 60 || got.Second.Model != "claude-small-5" || got.First.MedianOutputTokens != 10 || got.First.MedianCacheWriteTokens != 1000 || len(got.Measures) != 3 {
		t.Errorf("got %+v", got)
	}
	if got := compare("claude-bad-5", "claude-big-5"); got.Result != enums.BetterResult || got.BetterModel != "claude-big-5" || got.First.FailedCalls != 180 {
		t.Errorf("got %+v", got)
	}
	if got := compare("claude-new-5", "claude-big-5"); got.Result != enums.NotEnoughDataResult || got.First.Tasks != 0 || got.Second.Tasks != 60 || got.Measures == nil {
		t.Errorf("got %+v", got)
	}

	findings, err := s.GetFindings(t.Context(), dto.GetFindingsRequest{ProjectID: "p", Rule: "equal_model"})
	if err != nil || len(findings.Findings) != 1 {
		t.Fatalf("got %+v %v", findings, err)
	}
	if got := findings.Findings[0]; got.Subject != "claude-big-5 and claude-small-5 for exploring tasks at high effort" || got.SessionID != "" || fmt.Sprint(got.Models) != "[claude-big-5 claude-small-5]" || !strings.Contains(got.Message, "60 and 60 tasks") || strings.Contains(strings.ToLower(got.Message+got.Suggestion), "cheaper") {
		t.Errorf("got %+v", got)
	}

	for range 2 {
		modelTask{session: "s0", turn: "late", model: "claude-big-5", effort: "high", project: "p", reads: 2}.handle(t, s)
		analyse(t, s)
	}
	tasks, err := recorder.GetTasks(t.Context(), repository.GetTasksParams{ProjectID: "p"})
	if err != nil || len(tasks) != 182 {
		t.Errorf("analysing again must not count tasks twice, got %d %v", len(tasks), err)
	}
}

func TestRepeatedCallsOfATask(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	send := func(id string, turn string, kind string, input string, isSuccessful bool, score string) {
		message := fmt.Appendf(nil, `{"id":%q,"session_id":"s","turn_id":%q,"agent":"CLAUDE_CODE","project_id":"p","working_directory":"/w","type":%q,"name":%q,"model":"m","input":%s,"output":"same","time_taken_ms":5,"is_successful":%t,"usefulness_percentage":%s,"goal":"g","started_at":"2026-12-26T10:00:%sZ"}`, id, turn, kind, kind, input, isSuccessful, score, id)
		if err := s.HandleEvent(t.Context(), message); err != nil {
			t.Fatal(err)
		}
	}
	read, test := `{"file_path":"/a"}`, `{"command":"npm test"}`
	for second := range 4 {
		send(fmt.Sprint(10+second), "loops", "FILE_READ", read, true, "null")
		send(fmt.Sprint(20+second), "loops", "CLI_CALL", test, false, "null")
	}
	for second := range 4 {
		send(fmt.Sprint(30+second), "low scores", "CLI_CALL", fmt.Sprintf(`{"command":"make %d"}`, second), true, "0")
	}
	send("40", "across turns", "FILE_READ", read, true, "null")
	analyse(t, s)
	tasks, err := recorder.GetTasks(t.Context(), repository.GetTasksParams{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]uint{}
	for _, task := range tasks {
		got[task.TurnID] = task.RepeatedCalls
	}
	if len(got) != 3 || got["loops"] != 6 || got["low scores"] != 0 || got["across turns"] != 0 {
		t.Errorf("got %v", got)
	}
}

func TestEverythingCanBeFilteredByModel(t *testing.T) {
	t.Parallel()
	s, _ := newTestService(t)
	loop := func(id string, model string, session string, second int) {
		message := fmt.Appendf(nil, `{"id":%q,"session_id":%q,"turn_id":"t","agent":"CLAUDE_CODE","project_id":"p","working_directory":"/w","type":"CLI_CALL","name":"Bash","model":%q,"input":{"command":"npm test"},"output":"x","time_taken_ms":5,"is_successful":false,"goal":"g","started_at":"2026-12-26T10:00:%02dZ"}`, id, session, model, second)
		if err := s.HandleEvent(t.Context(), message); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 4 {
		loop(fmt.Sprint("a", i), "claude-big-5", "a", i)
		loop(fmt.Sprint("b", i), "claude-small-5[1m]", "b", i)
	}
	loop("a9", "claude-small-5", "a", 40)
	analyse(t, s)

	for model, want := range map[string][3]int{"": {2, 5, 2}, "claude-big-5": {1, 4, 1}, "claude-small-5-20260101": {2, 1, 2}, "claude-none": {0, 0, 0}} {
		sessions, err := s.GetSessions(t.Context(), dto.GetSessionsRequest{Model: model})
		if err != nil {
			t.Fatal(err)
		}
		facts := getFacts(t, s, dto.GetSessionFactsRequest{SessionID: "a", Model: model})
		findings, err := s.GetFindings(t.Context(), dto.GetFindingsRequest{Model: model, Rule: "retry_loops"})
		if err != nil {
			t.Fatal(err)
		}
		if got := [3]int{len(sessions.Sessions), len(facts), len(findings.Findings)}; got != want {
			t.Errorf("%q: got %v sessions, facts and findings, want %v", model, got, want)
		}
	}
	session, err := s.GetSessionByID(t.Context(), dto.GetSessionByIDRequest{SessionID: "a"})
	if err != nil || len(session.Session.Models) != 2 || session.Session.Models[0].Model != "claude-big-5" || session.Session.Models[0].Calls != 4 || session.Session.Models[0].FailedCalls != 4 || session.Session.Models[0].WastedMs != 15 || session.Session.Models[1].WastedMs != 5 {
		t.Fatalf("got %+v %v", session.Session, err)
	}
	if got := session.Findings[0]; fmt.Sprint(got.Models) != "[claude-big-5 claude-small-5]" || !strings.HasSuffix(got.Message, "Done by claude-big-5 and claude-small-5.") {
		t.Errorf("got %+v", got)
	}
}

func TestCompareRequests(t *testing.T) {
	t.Parallel()
	s, _ := newTestService(t)
	for name, request := range map[string]dto.CompareModelsRequest{
		"project":     {FirstModel: "a", SecondModel: "b"},
		"first":       {ProjectID: "p", SecondModel: "b"},
		"second":      {ProjectID: "p", FirstModel: "a", SecondModel: " "},
		"same":        {ProjectID: "p", FirstModel: "claude-x-5", SecondModel: "Claude-X-5[1m]"},
		"not a model": {ProjectID: "p", FirstModel: "<synthetic>", SecondModel: "b"},
	} {
		if _, err := s.CompareModels(t.Context(), request); !validator.IsValidationError(err) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestTokenCountsThatDoNotFitAreRejected(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	message := `{"id":"e","session_id":"s","agent":"CLAUDE_CODE","project_id":"p","type":"MODEL_RESPONSE","output_tokens":18446744073709551615,"started_at":"2026-12-26T10:00:00Z"}`
	if err := s.HandleEvent(t.Context(), []byte(message)); err != nil || len(recorder.rejected) != 1 {
		t.Errorf("an event that can never be saved must not be retried forever, got %v and %+v", err, recorder.rejected)
	}
}

func TestTasksThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	modelTask{session: "a", turn: "t", model: "m", project: "p", reads: 1}.handle(t, s)
	modelTask{session: "b", turn: "t", model: "m", project: "p", reads: 1}.handle(t, s)
	recorder.before = func(function string, id string) error {
		if function == "GetSessionFacts" && id == "a" {
			return errors.New("broken")
		}
		return nil
	}
	if err := s.AnalysePending(t.Context()); err == nil || !strings.Contains(err.Error(), `analyse session "a"`) || strings.Count(err.Error(), "broken") != 1 {
		t.Errorf("got %v", err)
	}
	if sessions, _ := allResults(t, s); len(sessions) != 1 || sessions[0].SessionID != "b" || countPending(t, recorder) != 0 {
		t.Errorf("got %+v", sessions)
	}
}
