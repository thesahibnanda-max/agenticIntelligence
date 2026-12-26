package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/agent"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/workspace"
)

type App interface {
	Run(arguments []string) error
}

type app struct {
	agents    []agent.Agent
	workspace workspace.Workspace
	program   string
	input     io.Reader
	output    io.Writer
}

func NewApp() (App, error) {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	agents, err := agent.NewAgents()
	if err != nil {
		return nil, err
	}
	program, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("find this program: %w", err)
	}
	return &app{
		agents:    agents,
		workspace: workspace.NewWorkspace(homeDirectory),
		program:   program,
		input:     os.Stdin,
		output:    os.Stdout,
	}, nil
}

func (a *app) Run(arguments []string) error {
	switch {
	case len(arguments) > 0 && arguments[0] == "hook", len(arguments) == 0 && a.workspace.IsProgram(a.program):
		id := ""
		if len(arguments) > 1 {
			id = arguments[1]
		}
		a.runHook(id)
		return nil
	case len(arguments) == 0:
		return a.register()
	case len(arguments) == 1 && arguments[0] == "remove":
		return a.remove()
	}
	return fmt.Errorf("unknown command %q: run it without a command to register the hooks, or with \"remove\" to take them out", arguments[0])
}

func (a *app) runHook(id string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			a.workspace.Log(fmt.Sprintf("panic: %v %s", recovered, debug.Stack()))
		}
	}()
	position := slices.IndexFunc(a.agents, func(known agent.Agent) bool { return known.ID() == id })
	if id == "" {
		position = 0
	}
	if position < 0 {
		a.workspace.Log(fmt.Sprintf("hook of the unknown agent %q", id))
		return
	}
	input, err := io.ReadAll(a.input)
	if err != nil {
		a.workspace.Log(fmt.Sprintf("read hook input: %v", err))
		return
	}
	output, err := a.agents[position].HandleHook(context.Background(), input)
	if err != nil {
		a.workspace.Log(err.Error())
		return
	}
	_, _ = a.output.Write(output)
}

func (a *app) register() error {
	names, recorded := []string{}, []string{}
	var problems []error
	for _, found := range a.agents {
		names = append(names, found.Name())
		_, exists, err := found.Exists()
		if err == nil && exists {
			recorded = append(recorded, found.Name())
			err = a.registerAgent(found)
		}
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", found.Name(), err))
		}
	}
	if len(recorded) == 0 && len(problems) == 0 {
		return fmt.Errorf("no supported AI agent (%s) was found on this computer, so nothing was registered", strings.Join(names, ", "))
	}
	if len(recorded) > len(problems) {
		a.print("Everything stays on this computer.")
		a.print("To leave out folders or git remotes, list them in %s, for example:", a.workspace.IgnorePath())
		a.print(`  {"directories": ["~/private"], "git_remote_urls": ["github.com/my-company"]}`)
	}
	return errors.Join(problems...)
}

func (a *app) registerAgent(found agent.Agent) error {
	isRegistered, warnings, err := found.CheckIfAlreadyRegistered()
	if err != nil {
		return err
	}
	if isRegistered {
		a.print("%s: the hooks are already registered. Nothing was changed.", found.Name())
		a.printWarnings(warnings)
		return nil
	}

	result, err := found.RegisterHooks()
	if err != nil {
		return err
	}
	a.print("%s: the hooks are registered, and every session is now recorded. Your other settings were not changed.", found.Name())
	if result.BackupPath != "" {
		a.print("A copy of your earlier settings is in %s", result.BackupPath)
	}
	a.printWarnings(result.Warnings)
	return nil
}

func (a *app) remove() error {
	var problems []error
	for _, found := range a.agents {
		result, err := found.UnregisterHooks()
		switch {
		case err != nil:
			problems = append(problems, fmt.Errorf("%s: %w", found.Name(), err))
		case result.HasChanged:
			a.print("%s: the hooks are removed. Your other settings were not changed.", found.Name())
		default:
			a.print("%s: there were no hooks to remove. Nothing was changed.", found.Name())
		}
	}
	return errors.Join(problems...)
}

func (a *app) print(format string, arguments ...any) {
	_, _ = fmt.Fprintf(a.output, format+"\n", arguments...)
}

func (a *app) printWarnings(warnings []string) {
	for _, warning := range warnings {
		a.print("Warning: %s.", warning)
	}
}
