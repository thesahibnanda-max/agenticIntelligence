package service

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/api_ctx"
	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	intelligenceWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/intelligenceWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	staticCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/static_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

type testServer struct {
	*testing.T
	Service
	home     string
	database *sql.DB
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	home := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, home)
	}
	path := filepath.Join(home, "data.db")
	database, err := repository.NewRepository(path)
	if err != nil {
		t.Fatal(err)
	}
	static, err := staticCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	api, err := apiCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(database, static, api, analysisWingClient.NewAnalysisWingClient(api), intelligenceWingClient.NewIntelligenceWingClient(api))
	if err != nil {
		t.Fatal(err)
	}
	reader, err := sql.Open("sqlite3", path+"?mode=ro&_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = reader.Close()
		_ = s.Close()
	})
	return &testServer{T: t, Service: s, home: home, database: reader}
}

func (s *testServer) saveMapping(content string) {
	s.Helper()
	if err := os.WriteFile(filepath.Join(s.home, "agenticIntelligence", "session-project-mapping.json"), []byte(content), 0o600); err != nil {
		s.Fatal(err)
	}
}

func (s *testServer) call(sessionID string, callID string, agentID string) string {
	s.Helper()
	before := dto.PreToolUseHookRequest{SessionID: sessionID, Agent: enums.ClaudeCode, Directory: "/work", AgentID: agentID, ToolName: "Read", ToolCallID: callID, Input: map[string]interface{}{"file_path": "/work/" + callID}}
	started, err := s.PreToolUseHook(s.Context(), before)
	if err != nil {
		s.Fatalf("%s: %v", callID, err)
	}
	completed, err := s.PostToolUseHook(s.Context(), dto.PostToolUseHookRequest{SessionID: sessionID, Agent: enums.ClaudeCode, Directory: "/work", AgentID: agentID, ToolName: "Read", ToolCallID: callID, Input: before.Input, Output: "x", IsSuccessful: new(true)})
	if err != nil {
		s.Fatalf("%s: %v", callID, err)
	}
	if started.EventID == "" || started.EventID != completed.EventID {
		s.Fatalf("%s: got events %q and %q", callID, started.EventID, completed.EventID)
	}
	return started.EventID
}

func (s *testServer) event(id string) dto.GetEventByIDResponse {
	s.Helper()
	event, err := s.GetEventByID(s.Context(), dto.GetEventByIDRequest{EventID: id})
	if err != nil {
		s.Fatal(err)
	}
	return event
}

func (s *testServer) count(query string) int {
	s.Helper()
	count := 0
	if err := s.database.QueryRow(query).Scan(&count); err != nil {
		s.Fatal(err)
	}
	return count
}

func (s *testServer) published() int {
	return s.count(`SELECT COUNT(*) FROM events WHERE status = 'PUBLISHED'`)
}

func (s *testServer) score(sessionID string, eventIDs ...string) {
	s.Helper()
	scores := map[string]any{}
	for _, id := range eventIDs {
		scores[id] = map[string]any{"goal": "g", "usefulness_percentage": 40, "final_remarks": "r"}
	}
	content, err := utils.FromObjectToStringOrByteArray[map[string]any, []byte](scores)
	if err != nil {
		s.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.home, "agenticIntelligence", "scores", sessionID+".json"), content, 0o600); err != nil {
		s.Fatal(err)
	}
}

func TestCallsBeforeTheProjectAreAddedToIt(t *testing.T) {
	s := newTestServer(t)
	first := s.call("s", "1", "")
	s.saveMapping(`{"s": {"project_na`)
	second := s.call("s", "2", "")
	s.saveMapping(`{"other": {"project_name": "Other"}}`)
	third := s.call("s", "3", "sub")
	elsewhere := s.call("unlinked", "4", "")
	for _, id := range []string{first, second, third, elsewhere} {
		if event := s.event(id); event.ProjectID != nil || event.Status != string(repository.StatusEventProcessCompleted) {
			t.Fatalf("want a held event, got project %v and status %s", event.ProjectID, event.Status)
		}
	}

	s.saveMapping(`{"s": {"project_name": "Demo"}}`)
	last := s.call("s", "5", "")
	project := s.event(last).ProjectID
	if project == nil {
		t.Fatal("the session has a project now")
	}
	for _, id := range []string{first, second, third} {
		if got := s.event(id).ProjectID; got == nil || *got != *project {
			t.Errorf("want project %s, got %v", *project, got)
		}
	}
	if got := s.event(elsewhere).ProjectID; got != nil {
		t.Errorf("a call of another session was moved to %s", *got)
	}

	s.saveMapping(`{"s": {"project_name": "Second"}}`)
	if moved := s.event(s.call("s", "6", "")).ProjectID; moved == nil || *moved == *project {
		t.Error("new calls belong to the new project")
	}
	if got := s.event(first).ProjectID; *got != *project {
		t.Error("calls that have a project must keep it")
	}
}

func TestHeldCallsAreScoredButPublishedOnlyWithAProject(t *testing.T) {
	s := newTestServer(t)
	first, second := s.call("s", "1", ""), s.call("s", "2", "")
	asked, err := s.StopHook(t.Context(), dto.StopHookRequest{SessionID: "s"})
	if err != nil || len(asked.EventsToScore) != 2 || asked.EventDirective == "" {
		t.Fatalf("got %+v %v", asked, err)
	}
	s.score("s", first, second)
	if answer, err := s.StopHook(t.Context(), dto.StopHookRequest{SessionID: "s", StopHookActive: true}); err != nil || len(answer.RejectedScores) != 0 {
		t.Fatalf("got %+v %v", answer, err)
	}
	if event := s.event(first); event.Goal != "g" || s.published() != 0 {
		t.Fatalf("want a saved score and nothing published, got %+v", event)
	}

	s.saveMapping(`{"s": {"project_name": "Demo"}}`)
	if again, err := s.StopHook(t.Context(), dto.StopHookRequest{SessionID: "s"}); err != nil || again.EventDirective != "" {
		t.Fatalf("got %+v %v", again, err)
	}
	if s.published() != 2 {
		t.Errorf("got %d published", s.published())
	}
	if missing := s.count(`SELECT COUNT(*) FROM events WHERE status = 'PUBLISHED' AND project_id IS NULL`); missing != 0 {
		t.Errorf("%d were published without a project", missing)
	}
}

func TestSessionEndKeepsCallsUntilThereIsAProject(t *testing.T) {
	s := newTestServer(t)
	ids := []string{}
	for i := range 130 {
		ids = append(ids, s.call("s", fmt.Sprint(i), strings.Repeat("sub", i%2)))
	}
	if _, err := s.SessionEndHook(t.Context(), dto.SessionEndHookRequest{SessionID: "s"}); err != nil {
		t.Fatal(err)
	}
	if s.published() != 0 || s.event(ids[0]).ProjectID != nil {
		t.Fatal("without a project the calls must be kept, not published")
	}
	s.saveMapping(`{"s": {"project_name": "Demo"}}`)
	for range 2 {
		if _, err := s.SessionEndHook(t.Context(), dto.SessionEndHookRequest{SessionID: "s"}); err != nil {
			t.Fatal(err)
		}
	}
	if s.published() != 130 {
		t.Errorf("want each call published once, got %d", s.published())
	}
}

func TestParallelCallsWhileTheProjectIsSaved(t *testing.T) {
	s := newTestServer(t)
	var group sync.WaitGroup
	for i := range 40 {
		group.Go(func() {
			if i == 20 {
				s.saveMapping(`{"s": {"project_name": "Demo"}}`)
			}
			request := dto.PostToolUseHookRequest{SessionID: "s", Agent: enums.ClaudeCode, Directory: "/work", ToolName: "Read", ToolCallID: fmt.Sprint(i), Input: map[string]interface{}{"file_path": "/work/a"}, Output: "x", IsSuccessful: new(true)}
			if _, err := s.PostToolUseHook(t.Context(), request); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if _, err := s.SessionEndHook(t.Context(), dto.SessionEndHookRequest{SessionID: "s"}); err != nil {
		t.Fatal(err)
	}
	if s.published() != 40 || s.count(`SELECT COUNT(*) FROM projects`) != 1 {
		t.Errorf("got %d published calls and %d projects", s.published(), s.count(`SELECT COUNT(*) FROM projects`))
	}
}
