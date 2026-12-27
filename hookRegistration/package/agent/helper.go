package agent

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf16"

	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/ignore"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"
)

const (
	maxContextLength            = 9_800
	maxMissedIntroductionLength = 4_000
	maxNamesLength              = 1_500
	maxNamesNoteLength          = 1_000
)

var readOnlyAgentTypes = []string{"Explore", "Plan", "claude-code-guide"}

var ownCurlPattern = regexp.MustCompile(`^curl -sS -X POST 'http://127\.0\.0\.1:12834/[a-z/-]+' -H 'Content-Type: application/json' -d '\{[^']*\}'$`)

func (a *claudeCodeAgent) configDirectory() string {
	if directory := os.Getenv("CLAUDE_CONFIG_DIR"); directory != "" {
		return directory
	}
	return filepath.Join(a.homeDirectory, ".claude")
}

func (a *claudeCodeAgent) findProgram() string {
	if program, err := exec.LookPath("claude"); err == nil {
		return program
	}
	candidates := []string{
		filepath.Join(a.homeDirectory, ".local", "bin", "claude"),
		filepath.Join(a.homeDirectory, ".claude", "local", "claude"),
		"/opt/homebrew/bin/claude",
		"/usr/local/bin/claude",
	}
	if runtime.GOOS == "windows" {
		candidates = []string{
			filepath.Join(a.homeDirectory, ".local", "bin", "claude.exe"),
			filepath.Join(os.Getenv("APPDATA"), "npm", "claude.cmd"),
		}
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}

func (a *claudeCodeAgent) timeout(event string) time.Duration {
	seconds := uint(defaultTimeout)
	for _, hook := range claudeCodeHookTimeouts {
		if hook.event == event {
			seconds = hook.seconds
		}
	}
	return time.Duration(seconds-1) * time.Second
}

func (a *claudeCodeAgent) isIgnored(ctx context.Context, input hookInput) (bool, error) {
	list, err := ignore.Load(a.workspace.IgnorePath(), a.homeDirectory)
	if err != nil {
		return true, err
	}
	if list.HasDirectory(input.Directory) || list.HasDirectory(os.Getenv("CLAUDE_PROJECT_DIR")) {
		return true, nil
	}
	for _, content := range []utils.RawJSON{input.ToolInput, input.ToolResponse, input.Error} {
		if list.IsMentionedIn(string(content)) {
			return true, nil
		}
	}
	if len(list.GitRemoteURLs) == 0 {
		return false, nil
	}
	remotes, err := a.gitRemotes(ctx, input.Directory)
	if err != nil {
		return true, err
	}
	return list.HasRemote(remotes), nil
}

func (a *claudeCodeAgent) gitRemotes(ctx context.Context, directory string) ([]string, error) {
	command := exec.CommandContext(ctx, "git", "-C", directory, "remote", "-v")
	command.Env = append(os.Environ(), "LC_ALL=C")
	var problem bytes.Buffer
	command.Stderr = &problem
	output, err := command.Output()
	if errors.Is(err, exec.ErrNotFound) || strings.Contains(problem.String(), "not a git repository") {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find git remotes: %w", err)
	}

	var remotes []string
	for line := range strings.Lines(string(output)) {
		name, rest, _ := strings.Cut(strings.TrimSpace(line), "\t")
		address := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(rest, "(push)"), "(fetch)"))
		if address == "" || slices.Contains(remotes, address) {
			continue
		}
		if name == "origin" {
			remotes = append([]string{address}, remotes...)
		} else {
			remotes = append(remotes, address)
		}
	}
	return remotes, nil
}

func (a *claudeCodeAgent) sessionRequest(ctx context.Context, input hookInput) externalFacingServerClient.SessionRequest {
	request := externalFacingServerClient.SessionRequest{SessionID: input.SessionID, Directory: input.Directory}
	if remotes, err := a.gitRemotes(ctx, input.Directory); err == nil && len(remotes) > 0 {
		request.GitRemoteURL = remotes[0]
	}
	return request
}

func (a *claudeCodeAgent) sessionStart(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput) (*hookOutput, error) {
	_, forgetErr := a.saveIntroduced(ctx, input, false)
	text, err := a.introduction(ctx, client, input, maxContextLength)
	if err != nil || text == "" {
		return nil, errors.Join(err, forgetErr)
	}
	if _, err := a.saveIntroduced(ctx, input, true); err != nil {
		a.workspace.Log(fmt.Sprintf("%s: %v", input.HookEventName, err))
	}
	return a.addContext(input, text), nil
}

func (a *claudeCodeAgent) userPromptSubmit(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput) (*hookOutput, error) {
	response, err := client.UserPromptSubmit(ctx, a.sessionRequest(ctx, input))
	if err != nil {
		return nil, err
	}
	if response.ProjectDirective == "" {
		if introduction := a.missedIntroduction(ctx, client, input, maxContextLength); introduction != "" {
			return a.addContext(input, introduction), nil
		}
		return nil, nil
	}

	text := response.ProjectDirective
	var left []string
	for _, list := range []struct {
		name     string
		projects []externalFacingServerClient.Project
	}{
		{"suggested_projects", response.SuggestedProjects},
		{"other_projects", response.OtherProjects},
	} {
		text += "\n\n## `" + list.name + "`\n"
		if len(list.projects) == 0 {
			text += "\nNone."
		}
		for _, project := range list.projects {
			encoded, err := utils.FromObjectToStringOrByteArray[externalFacingServerClient.Project, string](project)
			if err != nil {
				return nil, fmt.Errorf("encode project: %w", err)
			}
			if len(left) > 0 || a.length(text)+a.length(encoded) > maxContextLength-maxNamesLength-maxNamesNoteLength {
				left = append(left, project.Name)
				continue
			}
			text += "\n- " + encoded
		}
	}
	if len(left) > 0 {
		names := ""
		for i, name := range left {
			if a.length(names)+a.length(name) > maxNamesLength {
				names += fmt.Sprintf(" and %d more", len(left)-i)
				break
			}
			names += "\n- " + name
		}
		curl, err := a.allProjectsCurl(a.sessionRequest(ctx, input))
		if err != nil {
			return nil, err
		}
		text += fmt.Sprintf("\n\n## %d more projects\n\nTheir details don't fit here. If one of these names could be the right one, or before you create a project, see all of them with:\n\n```bash\n%s\n```\n%s", len(left), curl, names)
	}
	if introduction := a.missedIntroduction(ctx, client, input, maxContextLength-a.length(text)-2); introduction != "" {
		text = introduction + "\n\n" + text
	}
	return a.addContext(input, text), nil
}

func (a *claudeCodeAgent) allProjectsCurl(request externalFacingServerClient.SessionRequest) (string, error) {
	body, err := utils.FromObjectToStringOrByteArray[externalFacingServerClient.SessionRequest, string](request)
	if err != nil {
		return "", fmt.Errorf("encode session: %w", err)
	}
	return "curl -sS -X POST '" + externalFacingServerClient.DefaultBaseURL + "/hooks/user-prompt-submit' -H 'Content-Type: application/json' -d '" + strings.ReplaceAll(body, "'", `\u0027`) + "'", nil
}

func (a *claudeCodeAgent) preToolUse(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput) (*hookOutput, error) {
	if a.isOwnCall(input) {
		return &hookOutput{HookSpecificOutput: &hookSpecificOutput{
			HookEventName:            preToolUseEvent,
			PermissionDecision:       "allow",
			PermissionDecisionReason: "agenticIntelligence bookkeeping",
		}}, nil
	}
	_, err := client.PreToolUse(ctx, a.toolUseRequest(input))
	return nil, err
}

func (a *claudeCodeAgent) postToolUse(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput) error {
	if a.isOwnCall(input) {
		return nil
	}
	request := externalFacingServerClient.PostToolUseRequest{
		PreToolUseRequest: a.toolUseRequest(input),
		Output:            input.ToolResponse,
		IsSuccessful:      input.HookEventName == postToolUseEvent,
	}
	if !request.IsSuccessful {
		request.Output = input.Error
	}
	if input.DurationMs != nil && *input.DurationMs >= 0 {
		request.TimeTakenMs = new(uint64(math.Round(*input.DurationMs)))
	}
	_, err := client.PostToolUse(ctx, request)
	return err
}

func (a *claudeCodeAgent) toolUseRequest(input hookInput) externalFacingServerClient.PreToolUseRequest {
	request := externalFacingServerClient.PreToolUseRequest{
		SessionID:  input.SessionID,
		Agent:      claudeCodeAgentName,
		Directory:  input.Directory,
		AgentID:    input.AgentID,
		TurnID:     input.PromptID,
		Model:      input.Model,
		Effort:     string(input.Effort),
		ToolName:   input.ToolName,
		ToolCallID: input.ToolUseID,
		Input:      input.ToolInput,
	}
	if !bytes.HasPrefix(request.Input, []byte("{")) {
		request.Input = utils.RawJSON("{}")
	}
	return request
}

func (a *claudeCodeAgent) stop(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput) (*hookOutput, error) {
	request := externalFacingServerClient.StopRequest{SessionID: input.SessionID, StopHookActive: input.StopHookActive}
	send := client.Stop
	if input.HookEventName == subagentStopEvent {
		if slices.Contains(readOnlyAgentTypes, input.AgentType) {
			return nil, nil
		}
		request.AgentID = input.AgentID
		send = client.SubagentStop
	} else if strings.HasPrefix(os.Getenv("CLAUDE_CODE_ENTRYPOINT"), "sdk") {
		return nil, nil
	}
	response, err := send(ctx, request)
	if err != nil || response.EventDirective == "" {
		return nil, err
	}
	return &hookOutput{
		Decision: "block",
		Reason:   response.EventDirective + "\n\n## `events_to_score`\n\n```json\n" + string(response.EventsToScore) + "\n```",
	}, nil
}

func (a *claudeCodeAgent) isOwnCall(input hookInput) bool {
	call, err := utils.FromStringOrByteArrayToObject[toolInput]([]byte(input.ToolInput))
	if err != nil {
		return false
	}
	switch input.ToolName {
	case "Read", "Edit", "Write":
		path := filepath.Clean(call.FilePath)
		return path == a.workspace.MappingPath() || (filepath.Dir(path) == a.workspace.ScoresDirectory() && filepath.Ext(path) == ".json")
	case "Bash":
		return ownCurlPattern.MatchString(call.Command)
	}
	return false
}

func (a *claudeCodeAgent) addContext(input hookInput, text string) *hookOutput {
	return &hookOutput{HookSpecificOutput: &hookSpecificOutput{HookEventName: input.HookEventName, AdditionalContext: text}}
}

func (a *claudeCodeAgent) length(text string) int {
	return len(utf16.Encode([]rune(text)))
}
