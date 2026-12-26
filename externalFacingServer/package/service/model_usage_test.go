package service

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/validator"
)

func answers(prefix string, count int) []dto.ModelAnswer {
	list := []dto.ModelAnswer{}
	for i := range count {
		list = append(list, dto.ModelAnswer{AnswerID: fmt.Sprintf("%s_%d", prefix, i), AgentID: strings.Repeat("sub", i%2), TurnID: "turn", Model: " claude-opus-5-6[1m] ", Effort: "high", InputTokens: 1, OutputTokens: 20, CacheReadTokens: 300, CacheWriteTokens: 4000, AnsweredAt: "2026-12-24T14:50:00.123Z"})
	}
	return list
}

func (s *testServer) usage(sessionID string, list []dto.ModelAnswer) uint {
	s.Helper()
	response, err := s.ModelUsageHook(s.Context(), dto.ModelUsageHookRequest{SessionID: sessionID, Agent: enums.ClaudeCode, Directory: "/work", Answers: list})
	if err != nil {
		s.Fatal(err)
	}
	return response.NewAnswers
}

func TestModelUsageIsCountedOnce(t *testing.T) {
	s := newTestServer(t)
	s.saveMapping(`{"s": {"project_name": "Demo"}, "fork": {"project_name": "Demo"}}`)
	call := s.call("s", "toolu_1", "")
	if created := s.usage("s", append(answers("a", 230), answers("a", 3)...)); created != 230 {
		t.Errorf("got %d new answers", created)
	}
	if created := s.usage("s", answers("a", 235)); created != 5 {
		t.Errorf("only the missing ones are new, got %d", created)
	}
	if created := s.usage("fork", answers("a", 240)); created != 5 {
		t.Errorf("answers copied from another session are not new, got %d", created)
	}
	if created := s.usage("s", nil); created != 0 {
		t.Errorf("got %d", created)
	}
	total := s.count(`SELECT SUM(output_tokens) FROM events WHERE type = 'MODEL_RESPONSE' AND status = 'PUBLISHED' AND project_id IS NOT NULL AND model = 'claude-opus-5-6[1m]' AND effort = 'high'`)
	if total != 240*20 {
		t.Errorf("got %d tokens", total)
	}
	if got := s.event(call); got.Status == "PUBLISHED" {
		t.Error("a call that waits for its score must not be published early")
	}
	stop, err := s.StopHook(t.Context(), dto.StopHookRequest{SessionID: "s"})
	if err != nil || len(stop.EventsToScore) != 1 {
		t.Errorf("answers are not scored, got %+v %v", stop.EventsToScore, err)
	}
}

func TestModelUsageWaitsForAProject(t *testing.T) {
	s := newTestServer(t)
	s.usage("s", answers("a", 3))
	if s.published() != 0 || s.count(`SELECT COUNT(*) FROM events WHERE project_id IS NULL`) != 3 {
		t.Fatal("without a project the answers must be kept, not published")
	}
	s.saveMapping(`{"s": {"project_name": "Demo"}}`)
	s.usage("s", nil)
	if s.published() != 3 {
		t.Errorf("got %d published", s.published())
	}
}

func TestParallelModelUsage(t *testing.T) {
	s := newTestServer(t)
	s.saveMapping(`{"s": {"project_name": "Demo"}}`)
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			if _, err := s.ModelUsageHook(t.Context(), dto.ModelUsageHookRequest{SessionID: "s", Agent: enums.ClaudeCode, Directory: "/work", Answers: answers("a", 60)}); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if total, published := s.count(`SELECT COUNT(*) FROM events`), s.published(); total != 60 || published != 60 {
		t.Errorf("got %d answers, %d published", total, published)
	}
}

func TestInvalidModelUsage(t *testing.T) {
	s := newTestServer(t)
	for name, change := range map[string]func(*dto.ModelUsageHookRequest){
		"session":   func(r *dto.ModelUsageHookRequest) { r.SessionID = " " },
		"agent":     func(r *dto.ModelUsageHookRequest) { r.Agent = "OTHER" },
		"directory": func(r *dto.ModelUsageHookRequest) { r.Directory = "work" },
		"id":        func(r *dto.ModelUsageHookRequest) { r.Answers[1].AnswerID = "" },
		"model":     func(r *dto.ModelUsageHookRequest) { r.Answers[1].Model = " " },
		"time":      func(r *dto.ModelUsageHookRequest) { r.Answers[1].AnsweredAt = "" },
		"tokens":    func(r *dto.ModelUsageHookRequest) { r.Answers[1].InputTokens = math.MaxUint64 },
		"too many":  func(r *dto.ModelUsageHookRequest) { r.Answers = answers("b", 1001) },
	} {
		request := dto.ModelUsageHookRequest{SessionID: "s", Agent: enums.ClaudeCode, Directory: "/work", Answers: answers("a", 2)}
		change(&request)
		if _, err := s.ModelUsageHook(t.Context(), request); !validator.IsValidationError(err) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if count := s.count(`SELECT COUNT(*) FROM events`); count != 0 {
		t.Errorf("%d answers of refused requests were saved", count)
	}
}

func TestEffortIsSaved(t *testing.T) {
	s := newTestServer(t)
	request := dto.PreToolUseHookRequest{SessionID: "s", Agent: enums.ClaudeCode, Directory: "/work", Model: "claude-opus-5-6", Effort: "xhigh", ToolName: "Read", ToolCallID: "1", Input: map[string]interface{}{}}
	started, err := s.PreToolUseHook(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.event(started.EventID); got.Model != "claude-opus-5-6" || got.Effort != "xhigh" {
		t.Errorf("got %+v", got)
	}
	request.ToolCallID = "2"
	completed, err := s.PostToolUseHook(t.Context(), dto.PostToolUseHookRequest{PreToolUseHookRequest: request, IsSuccessful: new(true)})
	if err != nil {
		t.Fatal(err)
	}
	if got := s.event(completed.EventID); got.Effort != "xhigh" {
		t.Errorf("got %+v", got)
	}
}
