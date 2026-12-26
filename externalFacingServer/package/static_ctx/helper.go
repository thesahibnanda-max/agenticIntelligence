package staticCtx

import (
	"net/url"
	"path/filepath"
)

func (c *context) scoresPath(params EventScoresParams) string {
	name := url.PathEscape(params.SessionID)
	if params.AgentID != "" {
		name += "_" + url.PathEscape(params.AgentID)
	}
	return filepath.Join(c.scoresDirectory, name+".json")
}
