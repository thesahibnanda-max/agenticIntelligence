package staticCtx

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/normalization"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

//go:embed system_ctx.md
var systemCtx string

//go:embed project_ctx.md
var projectCtx string

//go:embed event_ctx.md
var eventCtx string

//go:embed main_agent_end_ctx.md
var mainAgentEndCtx string

//go:embed subagent_end_ctx.md
var subagentEndCtx string

type EventScoresParams struct {
	SessionID string
	AgentID   string
}

type Context interface {
	SystemCtx() string
	ProjectCtx(sessionID string) string
	EventCtx(params EventScoresParams) string
	SessionProjectNameMapping(sessionID string) (projectName string, ok bool, err error)
	EventScores(params EventScoresParams) (scores map[string]interface{}, ok bool, err error)
	DeleteEventScores(params EventScoresParams) error
	IsInternalCall(input map[string]interface{}) bool
}

type context struct {
	systemCtx       string
	projectCtx      string
	eventCtx        string
	mainAgentEndCtx string
	subagentEndCtx  string
	homeDirectory   string
	mappingPath     string
	scoresDirectory string
}

func NewContext() (Context, error) {
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	mappingPath := filepath.Join(userHomeDir, "agenticIntelligence", "session-project-mapping.json")
	scoresDirectory := filepath.Join(userHomeDir, "agenticIntelligence", "scores")
	if err := os.MkdirAll(scoresDirectory, 0o700); err != nil {
		return nil, fmt.Errorf("create scores directory: %w", err)
	}
	file, err := os.OpenFile(mappingPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil && !os.IsExist(err) {
		return nil, fmt.Errorf("create mapping file: %w", err)
	}
	if err == nil {
		if _, err := file.WriteString("{}\n"); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("write mapping file: %w", err)
		}
		if err := file.Close(); err != nil {
			return nil, fmt.Errorf("close mapping file: %w", err)
		}
	}
	return &context{
		systemCtx:       systemCtx,
		projectCtx:      projectCtx,
		eventCtx:        eventCtx,
		mainAgentEndCtx: mainAgentEndCtx,
		subagentEndCtx:  subagentEndCtx,
		homeDirectory:   userHomeDir,
		mappingPath:     mappingPath,
		scoresDirectory: scoresDirectory,
	}, nil
}

func (c *context) SystemCtx() string {
	return c.systemCtx
}

func (c *context) ProjectCtx(sessionID string) string {
	return strings.NewReplacer("{{mapping_path}}", c.mappingPath, "{{session_id}}", sessionID).Replace(c.projectCtx)
}

func (c *context) EventCtx(params EventScoresParams) string {
	endCtx := c.mainAgentEndCtx
	if params.AgentID != "" {
		endCtx = c.subagentEndCtx
	}
	return strings.NewReplacer("{{scores_path}}", c.scoresPath(params), "{{end}}", strings.TrimSpace(endCtx)).Replace(c.eventCtx)
}

func (c *context) SessionProjectNameMapping(sessionID string) (projectName string, ok bool, err error) {
	if strings.TrimSpace(sessionID) == "" {
		return "", false, fmt.Errorf("session id cannot be empty")
	}
	content, err := os.ReadFile(c.mappingPath)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read session project name mapping: %w", err)
	}
	mapping, err := utils.FromStringOrByteArrayToObject[map[string]interface{}](content)
	if err != nil {
		return "", false, fmt.Errorf("decode session project name mapping: %w", err)
	}

	saved, exists := mapping[sessionID]
	if !exists {
		return "", false, nil
	}
	entry, isObject := saved.(map[string]interface{})
	if !isObject {
		return "", false, fmt.Errorf("mapping of session %q must be an object with a project_name", sessionID)
	}
	savedName, isText := entry["project_name"].(string)
	if !isText {
		return "", false, fmt.Errorf("mapping of session %q has no project_name", sessionID)
	}
	projectName = normalization.Text(savedName)
	if normalization.ProjectName(projectName) == "" {
		return "", false, fmt.Errorf("mapping of session %q has an invalid project_name %q", sessionID, savedName)
	}
	if _, err := utils.ParseULID(projectName); err == nil {
		return "", false, fmt.Errorf("mapping of session %q has a project id %q instead of a project_name", sessionID, projectName)
	}
	return projectName, true, nil
}

func (c *context) EventScores(params EventScoresParams) (scores map[string]interface{}, ok bool, err error) {
	content, err := os.ReadFile(c.scoresPath(params))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read event scores: %w", err)
	}
	scores, err = utils.FromStringOrByteArrayToObject[map[string]interface{}](content)
	if err != nil {
		return nil, false, fmt.Errorf("decode event scores: %w", err)
	}
	return scores, true, nil
}

func (c *context) DeleteEventScores(params EventScoresParams) error {
	if err := os.Remove(c.scoresPath(params)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete event scores: %w", err)
	}
	return nil
}

func (c *context) IsInternalCall(input map[string]interface{}) bool {
	home := strings.NewReplacer("${HOME}", c.homeDirectory, "$HOME", c.homeDirectory, "~/", c.homeDirectory+"/")
	for _, field := range []string{"file_path", "notebook_path", "path", "command"} {
		value, _ := input[field].(string)
		value = home.Replace(value)
		if strings.Contains(value, c.mappingPath) || strings.Contains(value, c.scoresDirectory) {
			return true
		}
	}
	return false
}
