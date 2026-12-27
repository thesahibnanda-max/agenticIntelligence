package staticCtx

import (
	"net/url"
	"path/filepath"
	"strings"
)

func (c *context) scoresPath(params EventScoresParams) string {
	name := url.PathEscape(params.SessionID)
	if params.AgentID != "" {
		name += "_" + url.PathEscape(params.AgentID)
	}
	return filepath.Join(c.scoresDirectory, name+".json")
}

func (c *context) texts(value interface{}) []string {
	values, isList := value.([]interface{})
	if !isList {
		values = []interface{}{value}
	}
	texts := make([]string, 0, len(values))
	for _, value := range values {
		if text, isText := value.(string); isText && strings.TrimSpace(text) != "" {
			texts = append(texts, strings.TrimSpace(text))
		}
	}
	return texts
}

func (c *context) projectDirectories(value interface{}) []string {
	directories := []string{}
	for _, directory := range c.texts(value) {
		if directory == "~" || strings.HasPrefix(directory, "~/") || strings.HasPrefix(directory, `~\`) {
			directory = filepath.Join(c.homeDirectory, directory[1:])
		}
		if !filepath.IsAbs(directory) {
			continue
		}
		if home, err := filepath.Rel(directory, c.homeDirectory); err == nil && filepath.IsLocal(home) {
			continue
		}
		directories = append(directories, directory)
	}
	return directories
}
