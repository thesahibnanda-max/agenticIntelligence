package agent

import (
	"context"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/settings"
)

type Agent interface {
	ID() string
	Name() string
	Exists() (version string, exists bool, err error)
	CheckIfAlreadyRegistered() (isRegistered bool, warnings []string, err error)
	RegisterHooks() (settings.Result, error)
	UnregisterHooks() (settings.Result, error)
	HandleHook(ctx context.Context, input []byte) (output []byte, err error)
}

func NewAgents() ([]Agent, error) {
	agents := []Agent{}
	for _, create := range []func() (Agent, error){
		NewClaudeCodeAgent,
	} {
		agent, err := create()
		if err != nil {
			return nil, err
		}
		agents = append(agents, agent)
	}
	return agents, nil
}
