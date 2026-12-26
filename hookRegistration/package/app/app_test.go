package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/agent"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/settings"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/workspace"
)

type fakeAgent struct {
	id         string
	problem    error
	exists     bool
	registered int
	removed    int
	handle     func(input []byte) ([]byte, error)
}

func (a *fakeAgent) ID() string { return a.id }

func (a *fakeAgent) Name() string { return "Agent " + a.id }

func (a *fakeAgent) Exists() (string, bool, error) { return "9.9.9", a.exists, a.problem }

func (a *fakeAgent) CheckIfAlreadyRegistered() (bool, []string, error) {
	return a.registered > 0, []string{"hooks are off"}, nil
}

func (a *fakeAgent) RegisterHooks() (settings.Result, error) {
	a.registered++
	return settings.Result{HasChanged: a.registered == 1, Warnings: []string{"careful"}}, nil
}

func (a *fakeAgent) UnregisterHooks() (settings.Result, error) {
	a.removed++
	return settings.Result{HasChanged: true}, nil
}

func (a *fakeAgent) HandleHook(_ context.Context, input []byte) ([]byte, error) {
	return a.handle(input)
}

func newTestApp(t *testing.T, input string, agents ...agent.Agent) (*app, *bytes.Buffer) {
	output := &bytes.Buffer{}
	return &app{agents: agents, workspace: workspace.NewWorkspace(t.TempDir()), program: "/downloads/hookRegistration", input: strings.NewReader(input), output: output}, output
}

func TestCommands(t *testing.T) {
	t.Parallel()
	agent := &fakeAgent{id: "one"}
	app, output := newTestApp(t, "", agent)
	if err := app.Run(nil); err == nil || !strings.Contains(err.Error(), "Agent one") || agent.registered != 0 {
		t.Errorf("without an agent nothing should be registered, got %v", err)
	}
	agent.exists = true
	if err := app.Run(nil); err != nil || agent.registered != 1 || !strings.Contains(output.String(), "are registered") || !strings.Contains(output.String(), "Warning: careful.") {
		t.Errorf("got %v and %s", err, output)
	}
	output.Reset()
	if err := app.Run(nil); err != nil || agent.registered != 1 || !strings.Contains(output.String(), "already registered") || !strings.Contains(output.String(), "Warning: hooks are off.") {
		t.Errorf("got %v and %s", err, output)
	}
	if err := app.Run([]string{"remove"}); err != nil || agent.removed != 1 {
		t.Errorf("got %v", err)
	}
	if err := app.Run([]string{"delete"}); err == nil || agent.registered != 1 || agent.removed != 1 {
		t.Errorf("an unknown command must do nothing, got %v", err)
	}
}

func TestHooksNeverGetInTheWay(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		handle   func(input []byte) ([]byte, error)
		want     string
		isLogged bool
	}{
		"answer": {func(input []byte) ([]byte, error) { return append([]byte("got "), input...), nil }, "got {}", false},
		"silent": {func([]byte) ([]byte, error) { return nil, nil }, "", false},
		"error":  {func([]byte) ([]byte, error) { return []byte("half"), errors.New("server\nis off") }, "", true},
		"panic":  {func([]byte) ([]byte, error) { panic("broken") }, "", true},
	} {
		for _, arguments := range [][]string{{"hook", "claude-code"}, nil} {
			agent := &fakeAgent{id: "claude-code", exists: true, handle: test.handle}
			app, output := newTestApp(t, "{}", agent)
			if arguments == nil {
				app.program = app.workspace.ProgramPath()
			}
			if err := app.Run(arguments); err != nil || output.String() != test.want || agent.registered != 0 {
				t.Errorf("%s: got %q %v", name, output, err)
			}
			log, _ := os.ReadFile(app.workspace.LogPath())
			if (len(log) > 0) != test.isLogged || bytes.Count(log, []byte("\n")) > 1 {
				t.Errorf("%s: got log %q", name, log)
			}
		}
	}
}

func TestSeveralAgents(t *testing.T) {
	t.Parallel()
	answer := func(text string) func([]byte) ([]byte, error) {
		return func([]byte) ([]byte, error) { return []byte(text), nil }
	}
	first, second := &fakeAgent{id: "one", handle: answer("first")}, &fakeAgent{id: "two", exists: true, handle: answer("second")}
	broken := &fakeAgent{id: "three", problem: errors.New("too old")}

	app, output := newTestApp(t, "", first, second)
	if err := app.Run(nil); err != nil || first.registered != 0 || second.registered != 1 || strings.Contains(output.String(), "Agent one") || !strings.Contains(output.String(), "Agent two") {
		t.Errorf("only installed agents must be registered, got %v and %s", err, output)
	}
	app, _ = newTestApp(t, "", broken, first, second)
	first.exists = true
	if err := app.Run(nil); err == nil || !strings.Contains(err.Error(), "Agent three: too old") || first.registered != 1 {
		t.Errorf("a broken agent must not stop the others, got %v", err)
	}
	if err := app.Run([]string{"remove"}); err != nil || first.removed != 1 || second.removed != 1 || broken.removed != 1 {
		t.Errorf("got %v", err)
	}

	for arguments, want := range map[string]string{"one": "first", "two": "second", "": "first", "unknown": ""} {
		app, output := newTestApp(t, "{}", first, second)
		if err := app.Run([]string{"hook", arguments}); err != nil || output.String() != want {
			t.Errorf("hook of %q: got %q and %v", arguments, output, err)
		}
		if log, _ := os.ReadFile(app.workspace.LogPath()); (len(log) > 0) != (arguments == "unknown") {
			t.Errorf("hook of %q: got log %q", arguments, log)
		}
	}
}

func TestEveryAgentHasItsOwnID(t *testing.T) {
	t.Parallel()
	agents, err := agent.NewAgents()
	if err != nil || len(agents) == 0 {
		t.Fatalf("got %d agents and %v", len(agents), err)
	}
	seen := map[string]bool{}
	for _, known := range agents {
		if known.ID() == "" || known.Name() == "" || seen[known.ID()] {
			t.Errorf("got ID %q and name %q", known.ID(), known.Name())
		}
		seen[known.ID()] = true
	}
}
