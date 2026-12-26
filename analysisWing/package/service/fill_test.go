package service

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
)

func fillQuickly(t *testing.T, path string, facts []repository.Fact) {
	t.Helper()
	database, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	tx, err := database.Begin()
	if err != nil {
		t.Fatal(err)
	}
	insert, err := tx.Prepare(`INSERT INTO facts (event_id, session_id, parent_session_id, turn_id, agent, agent_id, started_agent_id, project_id, tool, type, target, input_hash, output_hash, started_at_us, time_taken_ms, is_successful, usefulness_percentage, goal, model, effort, only_reads, input_tokens, output_tokens, cache_read_tokens, cache_write_tokens)
		VALUES (?, ?, '', ?, ?, ?, '', ?, ?, ?, ?, 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, 0, 0)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range facts {
		if _, err := insert.Exec(fact.EventID, fact.SessionID, fact.TurnID, fact.Agent, fact.AgentID, fact.ProjectID, fact.Tool, fact.Type, fact.Target, fact.StartedAtUs, fact.TimeTakenMs, fact.IsSuccessful, fact.UsefulnessPercentage, fact.Goal, fact.Model, fact.Effort, fact.InputTokens, fact.OutputTokens); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}
