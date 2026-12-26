package agent

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/workspace"
)

type usageServer struct {
	mutex    sync.Mutex
	answers  map[string]externalFacingServerClient.ModelAnswer
	sessions map[string]string
	repeats  int
	requests int
	bodies   strings.Builder
	status   int
}

type usageTest struct {
	*testing.T
	agent  *claudeCodeAgent
	server *usageServer
	log    string
	count  int
}

func newUsageTest(t *testing.T) *usageTest {
	t.Helper()
	server := &usageServer{answers: map[string]externalFacingServerClient.ModelAnswer{}, sessions: map[string]string{}}
	listener := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		server.mutex.Lock()
		defer server.mutex.Unlock()
		server.bodies.Write(body)
		if request.URL.Path != "/hooks/model-usage" {
			_, _ = writer.Write([]byte(`{}`))
			return
		}
		server.requests++
		if server.status != 0 {
			writer.WriteHeader(server.status)
			_, _ = writer.Write([]byte(`{"error":"no"}`))
			return
		}
		var usage externalFacingServerClient.ModelUsageRequest
		if err := json.Unmarshal(body, &usage); err != nil {
			t.Error(err)
		}
		for _, answer := range usage.Answers {
			if _, isKnown := server.answers[answer.AnswerID]; isKnown {
				server.repeats++
				continue
			}
			server.answers[answer.AnswerID] = answer
			server.sessions[answer.AnswerID] = usage.SessionID
		}
		_, _ = writer.Write([]byte(`{}`))
	}))
	t.Cleanup(listener.Close)
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
	home := t.TempDir()
	u := &usageTest{T: t, server: server, agent: &claudeCodeAgent{homeDirectory: home, workspace: workspace.NewWorkspace(home), serverURL: listener.URL}}
	u.log = filepath.Join(home, ".claude", "projects", "work", "s.jsonl")
	return u
}

func (u *usageTest) write(path string, lines ...string) {
	u.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		u.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		u.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(strings.Join(lines, "")); err != nil {
		u.Fatal(err)
	}
}

func (u *usageTest) hook(event string, more ...string) {
	u.Helper()
	input := map[string]any{"hook_event_name": event, "session_id": "s", "transcript_path": u.log, "cwd": "/work"}
	for i := 0; i < len(more); i += 2 {
		input[more[i]] = more[i+1]
	}
	encoded, _ := json.Marshal(input)
	if _, err := u.agent.HandleHook(u.Context(), encoded); err != nil {
		u.Error(err)
	}
}

func (u *usageTest) want(name string, answers ...string) {
	u.Helper()
	u.server.mutex.Lock()
	defer u.server.mutex.Unlock()
	if len(u.server.answers) != len(answers) {
		u.Errorf("%s: want %v, got %v", name, answers, u.server.answers)
		return
	}
	for _, answer := range answers {
		if _, isThere := u.server.answers[answer]; !isThere {
			u.Errorf("%s: %s is missing", name, answer)
		}
	}
}

func (u *usageTest) problems() string {
	content, _ := os.ReadFile(u.agent.workspace.LogPath())
	return string(content)
}

func prompt(id string) string {
	return fmt.Sprintf(`{"type":"user","promptId":%q,"message":{"role":"user","content":"secret question"},"timestamp":%q}`+"\n", id, time.Now().UTC().Format(time.RFC3339Nano))
}

func answerAt(id string, at time.Time) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"effort":"high","message":{"id":%q,"model":"claude-opus-5-6","role":"assistant","content":[{"type":"text","text":"secret answer"}],"stop_reason":null,"usage":{"input_tokens":1,"output_tokens":20,"cache_read_input_tokens":300,"cache_creation_input_tokens":4000}}}`+"\n", at.UTC().Format("2006-01-02T15:04:05.000Z"), id)
}

func answer(id string) string {
	return answerAt(id, time.Now().Add(time.Second))
}

func TestTokensAreReadFromTheLog(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	u.write(u.log, `{"type":"mode"}`+"\n", prompt("p1"), answer("a1"), answer("a1"), prompt("p1"), answer("a1"), answer("a2"))
	u.write(filepath.Join(filepath.Dir(u.log), "s", "subagents", "agent-x1.jsonl"), prompt("p1"), strings.ReplaceAll(answer("b1"), "claude-opus-5-6", "claude-haiku-5-5"))
	u.hook("Stop")
	u.want("first turn", "a1", "a2", "b1")
	if got := u.server.answers["a1"]; got.Model != "claude-opus-5-6" || got.Effort != "high" || got.TurnID != "p1" || got.AgentID != "" || got.InputTokens != 1 || got.OutputTokens != 20 || got.CacheReadTokens != 300 || got.CacheWriteTokens != 4000 {
		t.Errorf("got %+v", got)
	}
	if got := u.server.answers["b1"]; got.Model != "claude-haiku-5-5" || got.AgentID != "x1" || got.TurnID != "p1" {
		t.Errorf("got %+v", got)
	}

	u.write(u.log, prompt("p2"))
	u.hook("Stop")
	u.write(u.log, answer("a3"))
	requests := u.server.requests
	u.hook("Stop")
	u.want("second turn", "a1", "a2", "a3", "b1")
	if u.server.answers["a3"].TurnID != "p2" || u.server.repeats != 0 || u.server.requests != requests+1 {
		t.Errorf("got %+v, %d repeats, %d requests", u.server.answers["a3"], u.server.repeats, u.server.requests)
	}
	u.hook("Stop")
	if u.server.requests != requests+1 {
		t.Error("nothing new must not be sent")
	}
}

func TestTheHighestNumbersOfAnAnswerCount(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	u.write(u.log, strings.Replace(answer("a1"), `"output_tokens":20`, `"output_tokens":3`, 1), answer("a1"), strings.Replace(answer("a1"), `"output_tokens":20`, `"output_tokens":7.0`, 1))
	u.hook("Stop")
	if got := u.server.answers["a1"].OutputTokens; got != 20 {
		t.Errorf("got %d", got)
	}
}

func TestNothingIsLostWhenTheServerFails(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	u.write(u.log, prompt("p1"), answer("a1"))
	u.server.status = 500
	u.hook("Stop")
	u.hook("Stop")
	u.want("server fails")
	u.server.status = 0
	u.write(u.log, answer("a2"))
	u.hook("Stop")
	u.want("server is back", "a1", "a2")
	if u.server.repeats != 0 || u.server.answers["a1"].TurnID != "p1" {
		t.Errorf("got %d repeats and %+v", u.server.repeats, u.server.answers["a1"])
	}

	u.server.status = 400
	u.write(u.log, answer("a3"))
	u.hook("Stop")
	u.server.status = 0
	u.write(u.log, answer("a4"))
	u.hook("Stop")
	u.want("a refused answer must not block the later ones", "a1", "a2", "a4")
	if !strings.Contains(u.problems(), "tokens of 1 answers were not saved") {
		t.Errorf("got %q", u.problems())
	}
}

func TestLateAnswersAtTheEndOfASession(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	late := answer("a2")
	u.write(u.log, prompt("p1"), answer("a1"), prompt("p1"), late[:50])
	time.AfterFunc(250*time.Millisecond, func() { u.write(u.log, late[50:]) })
	u.hook("SessionEnd")
	u.want("a half-written answer is waited for", "a1", "a2")

	started := time.Now()
	u.hook("SessionEnd")
	if took := time.Since(started); took > 200*time.Millisecond {
		t.Errorf("with every answer there it must not wait, took %s", took)
	}
	u.write(u.log, prompt("p2"))
	started = time.Now()
	u.hook("SessionEnd")
	if took := time.Since(started); took < 400*time.Millisecond || took > 1200*time.Millisecond {
		t.Errorf("an answer that never comes must not hold up the end, took %s", took)
	}
}

func TestKilledSessionsAreFinishedLater(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	u.write(u.log, prompt("p1"), answer("a1"))
	u.hook("Stop")
	u.write(u.log, prompt("p2"), answer("a2"))
	u.write(filepath.Join(filepath.Dir(u.log), "s", "subagents", "deeper", "agent-x1.jsonl"), prompt("p2"), answer("b1"))

	next := filepath.Join(filepath.Dir(u.log), "next.jsonl")
	u.hook("SessionStart", "session_id", "next", "transcript_path", next)
	u.want("killed session", "a1", "a2", "b1")
	if u.server.sessions["a2"] != "s" || u.server.sessions["b1"] != "s" || u.server.answers["a2"].TurnID != "p2" {
		t.Errorf("got %v %+v", u.server.sessions, u.server.answers["a2"])
	}

	if err := os.Remove(u.log); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(u.agent.workspace.UsageDirectory(), "*.json"))
	for _, file := range files {
		content, _ := os.ReadFile(file)
		var session map[string]any
		if err := json.Unmarshal(content, &session); err != nil {
			t.Fatal(err)
		}
		if session["session_id"] == "s" {
			session["updated_at"] = time.Now().Add(-25 * time.Hour)
		}
		content, _ = json.Marshal(session)
		if err := os.WriteFile(file, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	u.write(next, answer("n1"))
	u.hook("SessionStart", "session_id", "third", "transcript_path", filepath.Join(filepath.Dir(u.log), "third.jsonl"))
	files, _ = filepath.Glob(filepath.Join(u.agent.workspace.UsageDirectory(), "*.json"))
	if u.want("other session", "a1", "a2", "b1", "n1"); len(files) != 2 {
		t.Errorf("a session without a log should be forgotten, got %v", files)
	}
}

func TestSessionsOpenedAtTheSameTime(t *testing.T) {
	u := newUsageTest(t)
	second := filepath.Join(filepath.Dir(u.log), "second.jsonl")
	u.hook("SessionStart")
	u.hook("SessionStart", "session_id", "second", "transcript_path", second)
	u.write(u.log, prompt("p1"), answer("a1"))
	u.write(second, prompt("p2"), answer("b1"))
	u.hook("Stop")
	u.hook("Stop", "session_id", "second", "transcript_path", second)
	u.want("the first session has no log yet when the second starts", "a1", "b1")
}

func TestReplacedAndCopiedLogs(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	u.write(u.log, prompt("p1"), answer("a1"), answer("a2"))
	u.hook("Stop")
	if err := os.WriteFile(u.log, []byte(prompt("p1")+answer("a2")), 0o600); err != nil {
		t.Fatal(err)
	}
	u.write(u.log, answer("a3"))
	u.hook("Stop")
	u.want("replaced log", "a1", "a2", "a3")

	fork := filepath.Join(filepath.Dir(u.log), "fork.jsonl")
	u.hook("SessionStart", "session_id", "fork", "transcript_path", fork)
	old := time.Now().Add(-time.Hour)
	u.write(fork, answerAt("a1", old), answerAt("never-recorded", old), prompt("p9"), answer("f1"))
	u.hook("Stop", "session_id", "fork", "transcript_path", fork)
	u.want("copied answers are old", "a1", "a2", "a3", "f1")

	moved := filepath.Join(u.agent.configDirectory(), "projects", "other", "s.jsonl")
	u.write(u.log, answer("a4"))
	content, _ := os.ReadFile(u.log)
	u.write(moved, string(content), answer("a5"))
	u.hook("Stop", "transcript_path", moved)
	u.want("moved log", "a1", "a2", "a3", "a4", "a5", "f1")
}

func TestHooksAddedDuringASession(t *testing.T) {
	u := newUsageTest(t)
	u.write(u.log, prompt("p1"), answerAt("old1", time.Now().Add(-time.Minute)))
	u.write(filepath.Join(filepath.Dir(u.log), "s", "subagents", "agent-x1.jsonl"), answerAt("old2", time.Now().Add(-time.Minute)))
	u.hook("UserPromptSubmit", "prompt_id", "p2")
	u.write(u.log, answer("a1"))
	u.hook("Stop")
	u.want("only new answers", "a1")
	if u.server.answers["a1"].TurnID != "p2" {
		t.Errorf("got %+v", u.server.answers["a1"])
	}
}

func TestStrangeLines(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	u.write(u.log,
		"\n", "not json \"assistant\"\n", `{"type":"assistant"`+"\n", "\x00\xff\n",
		strings.Replace(answer("made-up"), "claude-opus-5-6", "<synthetic>", 1),
		strings.Replace(answer("no-usage"), `"usage"`, `"other"`, 1),
		strings.Replace(answer("text-tokens"), `"output_tokens":20`, `"output_tokens":"many"`, 1),
		strings.Replace(answer("object-effort"), `"effort":"high"`, `"effort":{"level":"low"}`, 1),
		strings.Replace(answer("no-effort"), `"effort":"high",`, ``, 1),
		strings.Replace(strings.Replace(answer("odd-numbers"), `"output_tokens":20`, `"output_tokens":-5`, 1), `"input_tokens":1`, `"input_tokens":1e300`, 1),
		`{"type":"user","promptId":"p1","message":{"content":[{"type":"assistant","message":{"id":"nested"}}]}}`+"\n",
		`{"type":"assistant","text":"`+strings.Repeat("x", 9<<20)+`"}`+"\n",
		answer("last"))
	u.hook("Stop")
	u.want("strange lines", "object-effort", "no-effort", "odd-numbers", "last")
	if got := u.server.answers; got["object-effort"].Effort != "low" || got["no-effort"].Effort != "" || got["odd-numbers"].OutputTokens != 0 || got["odd-numbers"].InputTokens != maxTokens || got["last"].TurnID != "p1" {
		t.Errorf("got %+v", got)
	}
	if problems := u.problems(); problems != "" {
		t.Errorf("a few odd lines are not a new format, got %q", problems)
	}
}

func TestANewLogFormatIsReportedOnce(t *testing.T) {
	for name, line := range map[string]string{
		"answers look different": strings.Replace(answer("a"), `"message"`, `"reply"`, 1),
		"nothing is recognised":  `{"kind":"reply","tokens":5}` + "\n",
	} {
		u := newUsageTest(t)
		u.hook("SessionStart")
		for range 6 {
			u.write(u.log, line)
			u.hook("Stop")
		}
		if u.want(name); strings.Count(u.problems(), "has a format this version does not know") != 1 {
			t.Errorf("%s: got %q", name, u.problems())
		}
	}
}

func TestManyHooksAtOnce(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	want := []string{}
	for i := range 40 {
		id := fmt.Sprintf("b%d", i)
		want = append(want, id)
		u.write(filepath.Join(filepath.Dir(u.log), "s", "subagents", fmt.Sprintf("agent-%d.jsonl", i)), prompt("p1"), answer(id))
	}
	var group sync.WaitGroup
	for i := range 12 {
		group.Go(func() { u.hook("SubagentStop", "agent_id", fmt.Sprint(i), "agent_type", "Explore") })
	}
	group.Wait()
	u.hook("SessionEnd")
	if u.want("parallel hooks", want...); u.server.repeats != 0 {
		t.Errorf("%d answers were sent twice", u.server.repeats)
	}
}

func TestIgnoredFoldersAreNeverOpened(t *testing.T) {
	u := newUsageTest(t)
	if err := os.MkdirAll(u.agent.workspace.Directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u.agent.workspace.IgnorePath(), []byte(`{"directories": ["/work"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	u.write(u.log, answer("a1"))
	for _, event := range []string{"SessionStart", "UserPromptSubmit", "Stop", "SubagentStop", "SessionEnd"} {
		u.hook(event)
	}
	if _, err := os.Stat(u.agent.workspace.UsageDirectory()); err == nil || u.server.requests != 0 {
		t.Errorf("an ignored folder was read, %d requests", u.server.requests)
	}

	later := newUsageTest(t)
	later.hook("SessionStart")
	later.write(later.log, answer("a1"))
	if err := os.WriteFile(later.agent.workspace.IgnorePath(), []byte(`{"directories": ["/work"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	later.hook("SessionStart", "session_id", "next", "cwd", "/elsewhere", "transcript_path", filepath.Join(filepath.Dir(later.log), "next.jsonl"))
	later.want("a folder that was ignored later")
}

func TestOnlyClaudesOwnLogsAreOpened(t *testing.T) {
	u := newUsageTest(t)
	projects := filepath.Dir(filepath.Dir(u.log))
	outside := filepath.Join(u.agent.homeDirectory, "private.jsonl")
	u.write(outside, prompt("p"))
	link := filepath.Join(projects, "link.jsonl")
	if err := os.MkdirAll(projects, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, link); err != nil {
		t.Skip("needs links")
	}
	for _, path := range []string{outside, link, projects + "/../../private.jsonl", "relative.jsonl", "", filepath.Join(projects, "notes.txt")} {
		if u.agent.isClaudeLog(path) {
			t.Errorf("%q must not be opened", path)
		}
		u.hook("SessionStart", "transcript_path", path)
		u.write(outside, answer("stolen"))
		u.hook("Stop", "transcript_path", path)
	}
	u.want("other files")

	real := filepath.Join(u.agent.homeDirectory, "elsewhere")
	if err := os.MkdirAll(filepath.Join(real, "projects"), 0o700); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(u.agent.homeDirectory, "linked")
	if err := os.Symlink(real, linked); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", linked)
	u.log = filepath.Join(linked, "projects", "work", "s.jsonl")
	u.hook("SessionStart")
	u.write(u.log, answer("a1"))
	u.hook("Stop")
	u.want("a linked Claude folder", "a1")
}

func TestTextNeverLeavesTheHook(t *testing.T) {
	u := newUsageTest(t)
	u.hook("SessionStart")
	u.write(u.log, prompt("p1"), answer("a1"), `{"type":"assistant","secret`+"\n", strings.Replace(answer("a2"), `"usage":{`, `"usage":{"secret":"secret",`, 1), `{"type":"assistant","message":"secret"}`+"\n")
	u.hook("Stop")
	u.server.status = 500
	u.write(u.log, prompt("p2"), answer("a3"))
	u.hook("Stop")
	u.want("answers", "a1", "a2")
	if strings.Contains(u.server.bodies.String(), "secret") {
		t.Error("text was sent to the server")
	}
	_ = filepath.WalkDir(u.agent.workspace.Directory, func(path string, entry os.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			if content, _ := os.ReadFile(path); strings.Contains(string(content), "secret") {
				t.Errorf("text was written to %s", path)
			}
		}
		return nil
	})
}

func TestToolCallsHaveAnEffort(t *testing.T) {
	server := &fakeServer{response: `{}`}
	agent := newAgent(t, server)
	for input, want := range map[string]any{`"effort":{"level":"xhigh"}`: "xhigh", `"effort":"low"`: "low", `"effort":null`: nil, `"effort":7`: nil, `"x":1`: nil} {
		handle(t, agent, `{"hook_event_name":"PreToolUse","session_id":"s","cwd":"/work","tool_name":"X","tool_use_id":"1","tool_input":{},`+input+`}`)
		if got := server.request["effort"]; got != want {
			t.Errorf("%s: got %v", input, got)
		}
	}
}
