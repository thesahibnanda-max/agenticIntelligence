package requirement

import (
	"context"
	"fmt"
	"os"
	"time"
)

const (
	claudePathVariable = "AGENTIC_INTELLIGENCE_CLAUDE_PATH"
	versionTimeout     = 10 * time.Second
	maxVersionBytes    = 4 << 10
)

var minimumClaudeCodeVersion = version{numbers: [3]uint64{2, 1, 345}}

type claudeCodeRequirement struct {
	homeDirectory  string
	usualLocations []string
	timeout        time.Duration
}

func NewClaudeCodeRequirement() (Requirement, error) {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	c := &claudeCodeRequirement{homeDirectory: homeDirectory, timeout: versionTimeout}
	c.usualLocations = c.findUsualLocations()
	return c, nil
}

func (c *claudeCodeRequirement) Name() string {
	return "Claude Code"
}

func (c *claudeCodeRequirement) Check(ctx context.Context) (string, error) {
	program, err := c.findProgram()
	if err != nil {
		return "", err
	}
	installed, err := c.readVersion(ctx, program)
	if err != nil {
		return "", fmt.Errorf("could not read the version of %s: %w. Set %s to your claude program and run this again", program, err, claudePathVariable)
	}
	if installed.isOlderThan(minimumClaudeCodeVersion) {
		return "", fmt.Errorf("version %s is too old, %s or newer is needed. Run \"claude update\" and try again (checked %s)", installed, minimumClaudeCodeVersion, program)
	}
	return fmt.Sprintf("version %s is fine (%s)", installed, program), nil
}
