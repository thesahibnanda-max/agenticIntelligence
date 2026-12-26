package repository

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestRepository(t *testing.T, fullPath string) *repository {
	t.Helper()
	repo, err := NewRepository(fullPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	return repo.(*repository)
}

func newFact(session string, number int) Fact {
	timeTakenMs, isSuccessful := uint64(number%50), number%7 != 0
	fact := Fact{
		EventID:      fmt.Sprintf("%s-%06d", session, number),
		SessionID:    session,
		Agent:        "CLAUDE_CODE",
		ProjectID:    fmt.Sprintf("project-%d", number%2),
		Tool:         "Read",
		Target:       fmt.Sprintf("/src/file-%d.go", number%5),
		StartedAtUs:  int64(1_000_000 + number/2),
		TimeTakenMs:  &timeTakenMs,
		IsSuccessful: &isSuccessful,
		Goal:         "read \"it\"\n🎯",
	}
	if number%3 == 0 {
		usefulness := uint(number % 101)
		fact.UsefulnessPercentage = &usefulness
	}
	return fact
}

func saveFacts(t *testing.T, repo Repository, facts ...Fact) {
	t.Helper()
	for _, fact := range facts {
		if err := repo.SaveFact(t.Context(), fact); err != nil {
			t.Fatal(err)
		}
	}
}

func analyse(facts []Fact) SaveSessionAnalysisParams {
	params := SaveSessionAnalysisParams{Session: Session{SessionID: facts[0].SessionID, ProjectIDs: []string{"project-0", "project-1"}, FirstStartedAtUs: facts[0].StartedAtUs}}
	failed := map[string][]string{}
	for _, fact := range facts {
		params.Session.Calls++
		params.Session.ActiveMs += *fact.TimeTakenMs
		if !*fact.IsSuccessful {
			params.Session.FailedCalls++
			failed[fact.Target] = append(failed[fact.Target], fact.EventID)
		}
	}
	params.Session.Tools = []ToolStats{{Tool: "Read", Calls: params.Session.Calls, MedianMs: &params.Session.ActiveMs}}
	for target, eventIDs := range failed {
		params.Findings = append(params.Findings, Finding{Rule: "failures", ProjectID: "project-0", Subject: target, WastedMs: uint64(len(eventIDs)), EventIDs: eventIDs})
	}
	return params
}

func analysePending(ctx context.Context, repo Repository) (int, error) {
	pending, err := repo.GetPendingSessions(ctx, 0)
	if err != nil {
		return 0, err
	}
	for _, session := range pending {
		facts, err := repo.GetSessionFacts(ctx, session.SessionID)
		if err != nil {
			return 0, err
		}
		params := analyse(facts)
		params.Version = session.Version
		if _, err := repo.SaveSessionAnalysis(ctx, params); err != nil {
			return 0, err
		}
	}
	return len(pending), nil
}

func analyseAll(t *testing.T, repo Repository) {
	t.Helper()
	for {
		count, err := analysePending(t.Context(), repo)
		if err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			return
		}
	}
}

func results(t *testing.T, repo Repository) ([]Session, []Finding) {
	t.Helper()
	sessions, err := repo.GetSessions(t.Context(), GetSessionsParams{Limit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	findings, err := repo.GetFindings(t.Context(), GetFindingsParams{Limit: 1000, IncludeDismissed: true})
	if err != nil {
		t.Fatal(err)
	}
	return sessions, findings
}

func TestSameFactsGiveSameResults(t *testing.T) {
	t.Parallel()
	var facts []Fact
	for _, session := range []string{"a", "b", "c"} {
		for number := range 120 {
			facts = append(facts, newFact(session, number))
		}
	}

	expected := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	saveFacts(t, expected, facts...)
	analyseAll(t, expected)
	expectedSessions, expectedFindings := results(t, expected)
	if len(expectedSessions) != 3 || len(expectedFindings) != 15 {
		t.Fatalf("got %d sessions and %d findings", len(expectedSessions), len(expectedFindings))
	}

	for range 3 {
		repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
		shuffled := append(append([]Fact{}, facts...), facts[:100]...)
		rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		for _, fact := range shuffled {
			saveFacts(t, repo, fact)
			if rand.IntN(30) == 0 {
				if _, err := analysePending(t.Context(), repo); err != nil {
					t.Fatal(err)
				}
			}
		}
		analyseAll(t, repo)
		sessions, findings := results(t, repo)
		if !reflect.DeepEqual(sessions, expectedSessions) || !reflect.DeepEqual(findings, expectedFindings) {
			t.Fatal("results depend on the order of the facts")
		}
	}
}

func TestFactKeepsUnknownValues(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	zero, no, none := uint64(0), false, uint(0)
	unknown := Fact{EventID: "2", SessionID: "s", StartedAtUs: 5}
	known := Fact{EventID: "1", SessionID: "s", StartedAtUs: 5, TimeTakenMs: &zero, IsSuccessful: &no, UsefulnessPercentage: &none, Goal: "नमस्ते", StartedAgentID: "agent"}
	saveFacts(t, repo, unknown, known)
	facts, err := repo.GetSessionFacts(t.Context(), "s")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(facts, []Fact{known, unknown}) {
		t.Fatalf("got %+v", facts)
	}
}

func TestInvalidInput(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	tooUseful := uint(101)
	for name, err := range map[string]error{
		"no event id":     repo.SaveFact(t.Context(), Fact{SessionID: "s"}),
		"no session id":   repo.SaveFact(t.Context(), Fact{EventID: "e"}),
		"usefulness":      repo.SaveFact(t.Context(), Fact{EventID: "e", SessionID: "s", UsefulnessPercentage: &tooUseful}),
		"no message hash": repo.SaveRejectedEvent(t.Context(), RejectedEvent{}),
		"no project id":   repo.SaveProjectFindings(t.Context(), SaveProjectFindingsParams{}),
	} {
		if err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if dismissed, err := repo.DismissFinding(t.Context(), "missing"); err != nil || dismissed {
		t.Fatalf("got %v %v", dismissed, err)
	}
	if pending, err := repo.GetPendingSessions(t.Context(), 0); err != nil || len(pending) != 0 {
		t.Fatalf("got %v %v", pending, err)
	}
	for range 2 {
		if err := repo.SaveRejectedEvent(t.Context(), RejectedEvent{MessageHash: "h", Reason: "no session id"}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLateFactKeepsSessionPending(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	saveFacts(t, repo, newFact("s", 1))
	pending, err := repo.GetPendingSessions(t.Context(), 0)
	if err != nil || len(pending) != 1 {
		t.Fatalf("got %v %v", pending, err)
	}
	old, err := repo.GetSessionFacts(t.Context(), "s")
	if err != nil {
		t.Fatal(err)
	}
	stale := analyse(old)
	stale.Version = pending[0].Version

	saveFacts(t, repo, newFact("s", 2))
	if saved, err := repo.SaveSessionAnalysis(t.Context(), stale); err != nil || saved {
		t.Fatalf("stale analysis: %v %v", saved, err)
	}
	analyseAll(t, repo)
	saveFacts(t, repo, newFact("s", 3))
	if saved, err := repo.SaveSessionAnalysis(t.Context(), stale); err != nil || saved {
		t.Fatalf("stale analysis after a finished one: %v %v", saved, err)
	}
	analyseAll(t, repo)
	if saved, err := repo.SaveSessionAnalysis(t.Context(), stale); err != nil || saved {
		t.Fatalf("stale analysis with nothing pending: %v %v", saved, err)
	}
	if sessions, _ := results(t, repo); len(sessions) != 1 || sessions[0].Calls != 3 {
		t.Fatalf("got %+v", sessions)
	}
}

func TestPostponeSession(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	saveFacts(t, repo, newFact("broken", 1), newFact("fine", 1))
	pending, err := repo.GetPendingSessions(t.Context(), 1)
	if err != nil || len(pending) != 1 || pending[0].SessionID != "broken" {
		t.Fatalf("got %v %v", pending, err)
	}
	postpone := PostponeSessionParams{SessionID: "broken", Version: pending[0].Version, Delay: time.Hour}
	if err := repo.PostponeSession(t.Context(), postpone); err != nil {
		t.Fatal(err)
	}
	if pending, _ := repo.GetPendingSessions(t.Context(), 0); len(pending) != 1 || pending[0].SessionID != "fine" {
		t.Fatalf("got %v", pending)
	}
	saveFacts(t, repo, newFact("broken", 2))
	if err := repo.PostponeSession(t.Context(), postpone); err != nil {
		t.Fatal(err)
	}
	if pending, _ := repo.GetPendingSessions(t.Context(), 0); len(pending) != 2 {
		t.Fatalf("a new fact should bring the session back, got %v", pending)
	}
}

func TestFindingsAreReplacedSeparately(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	saveFacts(t, repo, newFact("s", 0), newFact("s", 7), newFact("other", 0))
	analyseAll(t, repo)
	project := SaveProjectFindingsParams{ProjectID: "project-0", Findings: []Finding{{Rule: "recurring", Subject: "npm test", EventIDs: []string{"other-000000", "s-000000", "s-000000"}}}}
	for range 2 {
		if err := repo.SaveProjectFindings(t.Context(), project); err != nil {
			t.Fatal(err)
		}
	}
	_, before := results(t, repo)
	if len(before) != 4 {
		t.Fatalf("got %d findings", len(before))
	}

	recurring, err := repo.GetFindings(t.Context(), GetFindingsParams{ProjectID: "project-0", Rule: "recurring"})
	if err != nil || len(recurring) != 1 || !reflect.DeepEqual(recurring[0].EventIDs, []string{"other-000000", "s-000000"}) {
		t.Fatalf("got %+v %v", recurring, err)
	}
	for range 2 {
		if dismissed, err := repo.DismissFinding(t.Context(), recurring[0].ID); err != nil || !dismissed {
			t.Fatalf("got %v %v", dismissed, err)
		}
	}
	if err := repo.SaveProjectFindings(t.Context(), project); err != nil {
		t.Fatal(err)
	}
	saveFacts(t, repo, newFact("s", 1))
	analyseAll(t, repo)
	if visible, _ := repo.GetFindings(t.Context(), GetFindingsParams{}); len(visible) != 3 {
		t.Fatalf("dismissed finding came back: %+v", visible)
	}
	all, _ := repo.GetFindings(t.Context(), GetFindingsParams{Rule: "recurring", IncludeDismissed: true})
	if len(all) != 1 || !all[0].IsDismissed {
		t.Fatalf("got %+v", all)
	}

	if err := repo.SaveProjectFindings(t.Context(), SaveProjectFindingsParams{ProjectID: "project-0"}); err != nil {
		t.Fatal(err)
	}
	if _, after := results(t, repo); len(after) != 3 {
		t.Fatalf("clearing project findings touched session findings: %d left", len(after))
	}
}

func TestFailedSaveChangesNothing(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	saveFacts(t, repo, newFact("s", 0))
	analyseAll(t, repo)
	saveFacts(t, repo, newFact("s", 7))
	sessions, findings := results(t, repo)
	pending, _ := repo.GetPendingSessions(t.Context(), 0)

	same := Finding{Rule: "r", Subject: "x"}
	for name, bad := range map[string][]Finding{
		"two equal findings": {same, same},
		"unknown event":      {{Rule: "r", EventIDs: []string{"missing"}}},
		"no rule":            {{Subject: "x"}},
	} {
		if saved, err := repo.SaveSessionAnalysis(t.Context(), SaveSessionAnalysisParams{Version: pending[0].Version, Session: Session{SessionID: "s", Calls: 99}, Findings: bad}); err == nil || saved {
			t.Fatalf("%s: want an error", name)
		}
	}
	sessionsAfter, findingsAfter := results(t, repo)
	pendingAfter, _ := repo.GetPendingSessions(t.Context(), 0)
	if !reflect.DeepEqual(sessions, sessionsAfter) || !reflect.DeepEqual(findings, findingsAfter) || !reflect.DeepEqual(pending, pendingAfter) {
		t.Fatal("a failed save left changes behind")
	}
}

func TestGetSessions(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	for number := range 25 {
		fact := newFact(fmt.Sprintf("s%02d", number), number)
		fact.StartedAtUs = int64(number)
		saveFacts(t, repo, fact)
	}
	analyseAll(t, repo)
	first, err := repo.GetSessions(t.Context(), GetSessionsParams{})
	if err != nil || len(first) != defaultLimit || first[0].SessionID != "s24" {
		t.Fatalf("got %d sessions %v", len(first), err)
	}
	if rest, _ := repo.GetSessions(t.Context(), GetSessionsParams{Offset: defaultLimit}); len(rest) != 5 || rest[4].SessionID != "s00" {
		t.Fatalf("got %+v", rest)
	}
	if one, _ := repo.GetSessions(t.Context(), GetSessionsParams{ProjectID: "project-1", Limit: 100}); len(one) != 12 {
		t.Fatalf("got %d sessions of the project", len(one))
	}
	if one, _ := repo.GetSessions(t.Context(), GetSessionsParams{SessionID: "s03"}); len(one) != 1 || one[0].Tools[0].Calls != 1 || one[0].Tools[0].P95Ms != nil {
		t.Fatalf("got %+v", one)
	}
	if none, err := repo.GetSessions(t.Context(), GetSessionsParams{SessionID: "missing"}); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("got %v %v", none, err)
	}
}

func TestGetProjectFacts(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	for number := range 30 {
		fact := newFact(fmt.Sprintf("s%02d", number/2), number)
		fact.ProjectID = []string{"p", "other"}[number/2%2]
		fact.StartedAtUs = int64(1000 - number)
		saveFacts(t, repo, fact)
	}
	facts, err := repo.GetProjectFacts(t.Context(), GetProjectFactsParams{ProjectID: "p", Sessions: 3})
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, fact := range facts {
		ids = append(ids, fact.EventID)
	}
	if want := []string{"s04-000009", "s04-000008", "s02-000005", "s02-000004", "s00-000001", "s00-000000"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("got %v", ids)
	}
	if none, err := repo.GetProjectFacts(t.Context(), GetProjectFactsParams{ProjectID: "missing"}); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("got %v %v", none, err)
	}
}

func TestManyWritersAndReaders(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	const writers, factsPerWriter = 8, 150
	var writing, others sync.WaitGroup
	done := make(chan struct{})
	for writer := range writers {
		writing.Go(func() {
			for number := range factsPerWriter {
				if err := repo.SaveFact(t.Context(), newFact(fmt.Sprintf("s%d", number%3), writer*1000+number)); err != nil {
					t.Error(err)
				}
			}
		})
	}
	loop := func(work func() error) {
		others.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
					if err := work(); err != nil {
						t.Error(err)
						return
					}
				}
			}
		})
	}
	for range 2 {
		loop(func() error { _, err := analysePending(t.Context(), repo); return err })
	}
	for range 6 {
		loop(func() error {
			findings, err := repo.GetFindings(t.Context(), GetFindingsParams{Limit: 100})
			for _, finding := range findings {
				if uint64(len(finding.EventIDs)) != finding.WastedMs {
					return fmt.Errorf("finding has %d events, want %d", len(finding.EventIDs), finding.WastedMs)
				}
			}
			return err
		})
	}
	writing.Wait()
	close(done)
	others.Wait()

	analyseAll(t, repo)
	calls := uint(0)
	sessions, _ := results(t, repo)
	for _, session := range sessions {
		calls += session.Calls
	}
	if calls != writers*factsPerWriter {
		t.Fatalf("sessions have %d calls, want %d", calls, writers*factsPerWriter)
	}
}

func TestCancelledContext(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for number := range 20 {
		if err := repo.SaveFact(cancelled, newFact("s", number)); err == nil {
			t.Fatal("want an error")
		}
		if _, err := repo.GetFindings(cancelled, GetFindingsParams{}); err == nil {
			t.Fatal("want an error")
		}
	}
	saveFacts(t, repo, newFact("s", 1))
	if facts, err := repo.GetSessionFacts(t.Context(), "s"); err != nil || len(facts) != 1 {
		t.Fatalf("got %d facts %v", len(facts), err)
	}
}

func TestBigSession(t *testing.T) {
	t.Parallel()
	repo := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db"))
	facts := make([]Fact, 10_000)
	eventIDs := make([]string, len(facts))
	for number := range facts {
		facts[number] = newFact("big", number)
		eventIDs[number] = facts[number].EventID
	}
	if err := repo.writer.CreateInBatches(facts[1:], insertBatch).Error; err != nil {
		t.Fatal(err)
	}
	saveFacts(t, repo, facts[0])

	started := time.Now()
	pending, _ := repo.GetPendingSessions(t.Context(), 0)
	saved, err := repo.GetSessionFacts(t.Context(), "big")
	if err != nil || len(saved) != len(facts) {
		t.Fatalf("got %d facts %v", len(saved), err)
	}
	params := analyse(saved)
	params.Version = pending[0].Version
	params.Findings = append(params.Findings, Finding{Rule: "all", EventIDs: eventIDs})
	if ok, err := repo.SaveSessionAnalysis(t.Context(), params); err != nil || !ok {
		t.Fatalf("got %v %v", ok, err)
	}
	t.Logf("analysed 10000 calls in %s", time.Since(started).Round(time.Millisecond))
	all, err := repo.GetFindings(t.Context(), GetFindingsParams{Rule: "all"})
	if err != nil || len(all) != 1 || !reflect.DeepEqual(all[0].EventIDs, eventIDs) {
		t.Fatalf("got %d findings %v", len(all), err)
	}
}

func TestOpening(t *testing.T) {
	t.Parallel()
	directory := filepath.Join(t.TempDir(), "with space", "analysis")
	fullPath := filepath.Join(directory, "analysis.db")

	var opening sync.WaitGroup
	names := make([]string, 6)
	for i := range names {
		opening.Go(func() {
			repo, err := NewRepository(fullPath)
			if err != nil {
				t.Error(err)
				return
			}
			names[i] = repo.ConsumerName()
			for range 2 {
				if err := repo.Close(); err != nil {
					t.Error(err)
				}
			}
			if err := repo.SaveFact(context.Background(), newFact("s", 1)); err == nil {
				t.Error("want an error after close")
			}
		})
	}
	opening.Wait()
	for _, name := range names {
		if name != names[0] || !strings.HasPrefix(name, "analysisWing-") || len(name) < 30 {
			t.Fatalf("got names %v", names)
		}
	}
	if other := newTestRepository(t, filepath.Join(t.TempDir(), "analysis.db")); other.ConsumerName() == names[0] {
		t.Fatal("a new database needs a new consumer name")
	}

	repo := newTestRepository(t, fullPath)
	saveFacts(t, repo, newFact("s", 1))
	if runtime.GOOS != "windows" {
		for path, want := range map[string]os.FileMode{directory: 0o700, fullPath: 0o600, fullPath + "-wal": 0o600, fullPath + "-shm": 0o600} {
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
				t.Errorf("%s: got %v %v", path, info.Mode().Perm(), err)
			}
		}
	}
	var synchronous, foreignKeys int
	if err := repo.writer.Raw("PRAGMA synchronous").Scan(&synchronous).Error; err != nil || synchronous != 2 {
		t.Errorf("synchronous is %d %v", synchronous, err)
	}
	if err := repo.writer.Raw("PRAGMA foreign_keys").Scan(&foreignKeys).Error; err != nil || foreignKeys != 1 {
		t.Errorf("foreign keys are %d %v", foreignKeys, err)
	}
	if err := repo.reader.Exec("DELETE FROM facts").Error; err == nil {
		t.Error("the reader can write")
	}
}

func TestRefusesOtherFiles(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	for name, query := range map[string]string{
		"other.db": "CREATE TABLE events (id TEXT)",
		"newer.db": "PRAGMA user_version = 99",
	} {
		db, err := sql.Open("sqlite3", filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
		_ = db.Close()
	}
	if err := os.WriteFile(filepath.Join(directory, "tiny.db"), []byte(strings.Repeat(`{"_default": null}`, 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"other.db", "newer.db", "tiny.db", "."} {
		if _, err := NewRepository(filepath.Join(directory, name)); err == nil {
			t.Errorf("%s: want an error", name)
		} else {
			t.Logf("%s: %v", name, err)
		}
	}
}

func TestOlderDatabasesAreRebuilt(t *testing.T) {
	t.Parallel()
	fullPath := filepath.Join(t.TempDir(), "analysis.db")
	repo := newTestRepository(t, fullPath)
	facts := []Fact{}
	for number := range 30 {
		facts = append(facts, newFact("s", number))
	}
	saveFacts(t, repo, facts...)
	if _, err := analysePending(t.Context(), repo); err != nil {
		t.Fatal(err)
	}
	findings, err := repo.GetFindings(t.Context(), GetFindingsParams{})
	if err != nil || len(findings) < 2 {
		t.Fatalf("got %+v %v", findings, err)
	}
	if _, err := repo.DismissFinding(t.Context(), findings[0].ID); err != nil {
		t.Fatal(err)
	}
	oldName := repo.ConsumerName()
	for _, query := range []string{"DROP INDEX IF EXISTS idx_facts_exploration", "DROP TABLE tasks", "DROP TABLE pending_sessions", "ALTER TABLE facts DROP COLUMN model", "ALTER TABLE findings DROP COLUMN models", "PRAGMA user_version = 1"} {
		if err := repo.writer.Exec(query).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Close(); err != nil {
		t.Fatal(err)
	}

	var group sync.WaitGroup
	names := make([]string, 4)
	for i := range names {
		group.Go(func() {
			opened, err := NewRepository(fullPath)
			if err != nil {
				t.Error(err)
				return
			}
			names[i] = opened.ConsumerName()
			_ = opened.Close()
		})
	}
	group.Wait()
	rebuilt := newTestRepository(t, fullPath)
	for _, name := range names {
		if name == oldName || name != rebuilt.ConsumerName() {
			t.Errorf("a rebuilt database reads every event again under one new name, got %q, %q and %q", oldName, name, rebuilt.ConsumerName())
		}
	}
	if left, err := rebuilt.GetSessionFacts(t.Context(), "s"); err != nil || len(left) != 0 {
		t.Fatalf("got %d facts %v", len(left), err)
	}
	saveFacts(t, rebuilt, facts...)
	if _, err := analysePending(t.Context(), rebuilt); err != nil {
		t.Fatal(err)
	}
	visible, err := rebuilt.GetFindings(t.Context(), GetFindingsParams{})
	if err != nil || len(visible) != len(findings)-1 {
		t.Errorf("a dismissed finding must stay hidden, got %d of %d %v", len(visible), len(findings), err)
	}
}

func TestKillChild(t *testing.T) {
	fullPath := os.Getenv("ANALYSIS_KILL_PATH")
	if fullPath == "" {
		t.Skip("started by TestKill")
	}
	repo := newTestRepository(t, fullPath)
	facts, err := repo.GetSessionFacts(t.Context(), "s")
	if err != nil {
		t.Fatal(err)
	}
	for number := len(facts); ; number++ {
		saveFacts(t, repo, newFact("s", number))
		fmt.Printf("saved %d\n", number+1)
		if number%3 == 0 {
			if _, err := analysePending(t.Context(), repo); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestKill(t *testing.T) {
	t.Parallel()
	fullPath := filepath.Join(t.TempDir(), "analysis.db")
	confirmed := 0
	for round := range 12 {
		child := exec.Command(os.Args[0], "-test.run=^TestKillChild$")
		child.Env = append(os.Environ(), "ANALYSIS_KILL_PATH="+fullPath)
		output, err := child.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		lines, stopAt := bufio.NewScanner(output), confirmed+20+round
		for lines.Scan() {
			var number int
			if _, err := fmt.Sscanf(lines.Text(), "saved %d", &number); err != nil {
				continue
			}
			confirmed = number
			if number >= stopAt {
				_ = child.Process.Kill()
			}
		}
		readErr := lines.Err()
		_ = child.Process.Kill()
		_ = child.Wait()
		if readErr != nil {
			t.Fatal(readErr)
		}
		if confirmed < stopAt {
			t.Fatalf("child stopped by itself after %d facts, want %d", confirmed, stopAt)
		}

		repo, err := NewRepository(fullPath)
		if err != nil {
			t.Fatal(err)
		}
		var integrity string
		if err := repo.(*repository).writer.Raw("PRAGMA integrity_check").Scan(&integrity).Error; err != nil || integrity != "ok" {
			t.Fatalf("integrity: %q %v", integrity, err)
		}
		facts, err := repo.GetSessionFacts(t.Context(), "s")
		if err != nil || len(facts) < confirmed {
			t.Fatalf("lost facts: have %d, confirmed %d, %v", len(facts), confirmed, err)
		}
		pending, _ := repo.GetPendingSessions(t.Context(), 0)
		sessions, _ := results(t, repo)
		if len(pending) == 0 && (len(sessions) != 1 || sessions[0].Calls != uint(len(facts))) {
			t.Fatal("session is not pending but its analysis is old")
		}
		if err := repo.Close(); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("killed 12 times, all %d confirmed facts kept", confirmed)
}
