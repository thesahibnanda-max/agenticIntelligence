package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/thesahibnanda-max/agenticIntelligence/preRequisites/package/requirement"
)

type App interface {
	Run(ctx context.Context) error
}

type app struct {
	agents []requirement.Requirement
	output io.Writer
}

func NewApp() (App, error) {
	claudeCode, err := requirement.NewClaudeCodeRequirement()
	if err != nil {
		return nil, err
	}
	return &app{agents: []requirement.Requirement{claudeCode}, output: os.Stdout}, nil
}

func (a *app) Run(ctx context.Context) error {
	var problems []error
	for _, agent := range a.agents {
		result, err := agent.Check(ctx)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", agent.Name(), err))
			continue
		}
		_, _ = fmt.Fprintf(a.output, "%s: %s\n", agent.Name(), result)
	}
	if len(problems) == len(a.agents) {
		return errors.Join(problems...)
	}
	for _, problem := range problems {
		_, _ = fmt.Fprintf(a.output, "Not used, %v\n", problem)
	}
	return nil
}
