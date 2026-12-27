package agent

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/workspace"
)

type introductionTest struct {
	*testing.T
	agent      *claudeCodeAgent
	directive  string
	samples    string
	projects   string
	padding    int
	isStartBad bool
	starts     int
	running    string
}

func newIntroductionTest(t *testing.T) *introductionTest {
	t.Helper()
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
	i := &introductionTest{T: t, samples: "sample"}
	listener := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = io.ReadAll(request.Body)
		switch request.URL.Path {
		case "/hooks/session-start":
			i.starts++
			if i.isStartBad {
				writer.WriteHeader(http.StatusInternalServerError)
				_, _ = writer.Write([]byte(`{"error":"no"}`))
				return
			}
			_, _ = writer.Write([]byte(`{"system_directive":"# Duties` + strings.Repeat("!", i.padding) + `","curl_commands":{"x":{"sample_curl":"curl 'x'","sample_responses":{"200":"` + i.samples + `"},"description":"d"}}}`))
		case "/hooks/user-prompt-submit":
			_, _ = writer.Write([]byte(`{"project_directive":"` + i.directive + `","suggested_projects":[],"other_projects":[` + i.projects + `]}`))
		default:
			_, _ = writer.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(listener.Close)
	home := t.TempDir()
	i.running = listener.URL
	i.agent = &claudeCodeAgent{homeDirectory: home, workspace: workspace.NewWorkspace(home), serverURL: listener.URL}
	return i
}

func (i *introductionTest) hook(event string, more ...string) string {
	i.Helper()
	input := map[string]any{"hook_event_name": event, "session_id": "s", "cwd": "/work", "transcript_path": filepath.Join(i.agent.homeDirectory, ".claude", "projects", "work", "s.jsonl")}
	for position := 0; position < len(more); position += 2 {
		input[more[position]] = more[position+1]
	}
	encoded, _ := json.Marshal(input)
	output, _ := i.agent.HandleHook(i.Context(), encoded)
	if len(output) == 0 {
		return ""
	}
	var result map[string]any
	if err := json.Unmarshal(output, &result); err != nil {
		i.Fatal(err)
	}
	return contextOf(result)
}

func (i *introductionTest) stopServer() { i.agent.serverURL = "http://127.0.0.1:1" }

func (i *introductionTest) startServer() { i.agent.serverURL = i.running }

func (i *introductionTest) wantDuties(name string, text string, isWanted bool) {
	i.Helper()
	if hasDuties := strings.Contains(text, "# Duties") && strings.Contains(text, "curl 'x'"); hasDuties != isWanted {
		i.Errorf("%s: duties given %t, want %t in %q", name, hasDuties, isWanted, text)
	}
}

func TestEveryKindOfStartIsAnswered(t *testing.T) {
	i := newIntroductionTest(t)
	for _, source := range []string{"startup", "resume", "clear", "compact", "fork"} {
		i.wantDuties(source, i.hook("SessionStart", "source", source), true)
		i.wantDuties("first prompt after "+source, i.hook("UserPromptSubmit"), false)
	}
	if i.starts != 5 {
		t.Errorf("asked %d times", i.starts)
	}
}

func TestMissedStartIsMadeUpWithTheNextPrompt(t *testing.T) {
	for _, source := range []string{"startup", "resume", "compact"} {
		i := newIntroductionTest(t)
		if source != "startup" {
			i.wantDuties("first start", i.hook("SessionStart", "source", "startup"), true)
			i.hook("SessionEnd", "reason", "prompt_input_exit")
		}
		i.stopServer()
		i.wantDuties(source+" without the server", i.hook("SessionStart", "source", source), false)
		i.wantDuties("prompt without the server", i.hook("UserPromptSubmit"), false)
		i.startServer()
		i.wantDuties("next prompt after "+source, i.hook("UserPromptSubmit"), true)
		i.wantDuties("later prompt after "+source, i.hook("UserPromptSubmit"), false)
	}
}

func TestMissedStartComesWithTheProjectQuestion(t *testing.T) {
	i := newIntroductionTest(t)
	i.directive, i.samples = "# Choose"+strings.Repeat("d", 3500), strings.Repeat("🎯", 3000)
	text := i.hook("UserPromptSubmit")
	i.wantDuties("both", text, true)
	if !strings.HasPrefix(text, "# Duties") || !strings.Contains(text, "\n\n# Choose") || !strings.Contains(text, "`other_projects`") || strings.Contains(text, "🎯") || i.agent.length(text) > maxContextLength {
		t.Errorf("got %d characters: %q", i.agent.length(text), text)
	}
	text = i.hook("UserPromptSubmit")
	if !strings.HasPrefix(text, "# Choose") {
		t.Errorf("got %q", text)
	}
}

func TestAMissedStartNeverPushesProjectsOut(t *testing.T) {
	i := newIntroductionTest(t)
	i.directive, i.padding = "# Choose", 3500
	projects := []string{}
	for range 40 {
		projects = append(projects, `{"name":"shop","description":"`+strings.Repeat("d", 300)+`"}`)
	}
	i.projects = strings.Join(projects, ",")
	text := i.hook("UserPromptSubmit")
	i.wantDuties("a long list", text, false)
	if !strings.HasPrefix(text, "# Choose") || strings.Count(text, `"name":"shop"`) < 15 {
		t.Errorf("got %d projects in full", strings.Count(text, `"name":"shop"`))
	}
	i.directive = ""
	i.wantDuties("once the project is saved", i.hook("UserPromptSubmit"), true)
	i.wantDuties("later", i.hook("UserPromptSubmit"), false)
}

func TestProblemsWithAMissedStartNeverHideTheProjectQuestion(t *testing.T) {
	i := newIntroductionTest(t)
	i.directive, i.isStartBad = "# Choose", true
	if text := i.hook("UserPromptSubmit"); !strings.HasPrefix(text, "# Choose") {
		t.Errorf("got %q", text)
	}
	if content, _ := os.ReadFile(i.agent.workspace.LogPath()); !strings.Contains(string(content), "UserPromptSubmit") {
		t.Errorf("the problem was not logged: %q", content)
	}
	i.isStartBad = false
	i.wantDuties("once it works again", i.hook("UserPromptSubmit"), true)
}

func TestDutiesAreNotRepeatedWhenNothingCanBeRemembered(t *testing.T) {
	i := newIntroductionTest(t)
	for range 3 {
		i.wantDuties("unknown log", i.hook("UserPromptSubmit", "transcript_path", "/elsewhere/s.jsonl"), false)
	}
	if err := os.RemoveAll(i.agent.workspace.UsageDirectory()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(i.agent.workspace.UsageDirectory(), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		i.wantDuties("nothing can be saved", i.hook("UserPromptSubmit"), false)
	}
}
