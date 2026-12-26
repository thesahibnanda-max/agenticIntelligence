package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/settings"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/workspace"
)

const (
	claudeCodeID        = "claude-code"
	claudeCodeName      = "Claude Code"
	claudeCodeAgentName = "CLAUDE_CODE"
	versionTimeout      = 10 * time.Second
	defaultTimeout      = 10
)

var claudeCodeHookTimeouts = []struct {
	event   string
	seconds uint
}{
	{sessionStartEvent, 10},
	{userPromptSubmitEvent, 10},
	{preToolUseEvent, 5},
	{postToolUseEvent, 10},
	{postToolUseFailureEvent, 10},
	{stopEvent, 20},
	{subagentStopEvent, 20},
	{sessionEndEvent, 10},
}

type claudeCodeAgent struct {
	homeDirectory string
	workspace     workspace.Workspace
	serverURL     string
}

func NewClaudeCodeAgent() (Agent, error) {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	return &claudeCodeAgent{
		homeDirectory: homeDirectory,
		workspace:     workspace.NewWorkspace(homeDirectory),
		serverURL:     externalFacingServerClient.DefaultBaseURL,
	}, nil
}

func (a *claudeCodeAgent) ID() string {
	return claudeCodeID
}

func (a *claudeCodeAgent) Name() string {
	return claudeCodeName
}

func (a *claudeCodeAgent) Exists() (version string, exists bool, err error) {
	program := a.findProgram()
	if program == "" {
		_, err := os.Stat(a.configDirectory())
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		if err != nil {
			return "", false, fmt.Errorf("find Claude Code: %w", err)
		}
		return "", true, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), versionTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, program, "--version").Output()
	if err != nil {
		return "", false, fmt.Errorf("run %s --version: %w", program, err)
	}
	return strings.TrimSuffix(strings.TrimSpace(string(output)), " (Claude Code)"), true, nil
}

func (a *claudeCodeAgent) CheckIfAlreadyRegistered() (isRegistered bool, warnings []string, err error) {
	source, err := os.Executable()
	if err != nil {
		return false, nil, fmt.Errorf("find this program: %w", err)
	}
	isInstalled, err := a.workspace.IsProgramInstalled(source)
	if err != nil || !isInstalled {
		return false, nil, err
	}
	return a.settings().IsRegistered()
}

func (a *claudeCodeAgent) RegisterHooks() (settings.Result, error) {
	source, err := os.Executable()
	if err != nil {
		return settings.Result{}, fmt.Errorf("find this program: %w", err)
	}
	if err := a.workspace.InstallProgram(source); err != nil {
		return settings.Result{}, err
	}
	return a.settings().Register()
}

func (a *claudeCodeAgent) UnregisterHooks() (settings.Result, error) {
	return a.settings().Unregister()
}

func (a *claudeCodeAgent) HandleHook(ctx context.Context, data []byte) (output []byte, err error) {
	input, err := utils.FromStringOrByteArrayToObject[hookInput](data)
	if err != nil {
		return nil, fmt.Errorf("decode hook input: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, a.timeout(input.HookEventName))
	defer cancel()

	isIgnored, err := a.isIgnored(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("%s was not recorded: %w", input.HookEventName, err)
	}
	if isIgnored {
		return nil, nil
	}

	if strings.HasPrefix(input.TranscriptPath, "~/") {
		input.TranscriptPath = filepath.Join(a.homeDirectory, input.TranscriptPath[2:])
	}
	client := externalFacingServerClient.NewExternalFacingServerClient(a.serverURL)
	defer func() { err = errors.Join(err, client.Close()) }()
	defer func() {
		if usageErr := a.recordUsage(ctx, client, input, err == nil); usageErr != nil {
			a.workspace.Log(fmt.Sprintf("%s: %v", input.HookEventName, usageErr))
		}
	}()

	var result *hookOutput
	switch input.HookEventName {
	case sessionStartEvent:
		result, err = a.sessionStart(ctx, client, input)
	case userPromptSubmitEvent:
		result, err = a.userPromptSubmit(ctx, client, input)
	case preToolUseEvent:
		result, err = a.preToolUse(ctx, client, input)
	case postToolUseEvent, postToolUseFailureEvent:
		err = a.postToolUse(ctx, client, input)
	case stopEvent, subagentStopEvent:
		result, err = a.stop(ctx, client, input)
	case sessionEndEvent:
		_, err = client.SessionEnd(ctx, externalFacingServerClient.SessionEndRequest{SessionID: input.SessionID})
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", input.HookEventName, err)
	}
	if result == nil {
		return nil, nil
	}
	output, err = utils.FromObjectToStringOrByteArray[hookOutput, []byte](*result)
	if err != nil {
		return nil, fmt.Errorf("encode hook output: %w", err)
	}
	return output, nil
}

func (a *claudeCodeAgent) settings() settings.Settings {
	hooks := make([]settings.Hook, 0, len(claudeCodeHookTimeouts))
	for _, hook := range claudeCodeHookTimeouts {
		hooks = append(hooks, settings.Hook{
			Event:   hook.event,
			Type:    "command",
			Command: a.workspace.ProgramPath(),
			Args:    []string{"hook", claudeCodeID},
			Timeout: hook.seconds,
		})
	}
	return settings.NewSettings(settings.Params{
		Path:            filepath.Join(a.configDirectory(), "settings.json"),
		BackupDirectory: a.workspace.BackupDirectory(),
		Program:         workspace.ProgramName,
		Hooks:           hooks,
	})
}
