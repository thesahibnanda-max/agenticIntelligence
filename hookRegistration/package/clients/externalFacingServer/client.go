package externalFacingServerClient

import (
	"context"
	"fmt"

	"resty.dev/v3"
)

const DefaultBaseURL = "http://127.0.0.1:12834"

type ExternalFacingServerClient interface {
	SessionStart(ctx context.Context, request SessionRequest) (SessionStartResponse, error)
	UserPromptSubmit(ctx context.Context, request SessionRequest) (UserPromptSubmitResponse, error)
	PreToolUse(ctx context.Context, request PreToolUseRequest) (ToolUseResponse, error)
	PostToolUse(ctx context.Context, request PostToolUseRequest) (ToolUseResponse, error)
	Stop(ctx context.Context, request StopRequest) (StopResponse, error)
	SubagentStop(ctx context.Context, request StopRequest) (StopResponse, error)
	SessionEnd(ctx context.Context, request SessionEndRequest) (SessionEndResponse, error)
	ModelUsage(ctx context.Context, request ModelUsageRequest) (ModelUsageResponse, error)
	Close() error
}

type client struct {
	resty *resty.Client
}

func NewExternalFacingServerClient(baseURL string) ExternalFacingServerClient {
	return &client{resty: resty.New().SetBaseURL(baseURL).SetHeader("Content-Type", "application/json")}
}

func (c *client) SessionStart(ctx context.Context, request SessionRequest) (SessionStartResponse, error) {
	return c.post[SessionRequest, SessionStartResponse](ctx, "/hooks/session-start", request)
}

func (c *client) UserPromptSubmit(ctx context.Context, request SessionRequest) (UserPromptSubmitResponse, error) {
	return c.post[SessionRequest, UserPromptSubmitResponse](ctx, "/hooks/user-prompt-submit", request)
}

func (c *client) PreToolUse(ctx context.Context, request PreToolUseRequest) (ToolUseResponse, error) {
	return c.post[PreToolUseRequest, ToolUseResponse](ctx, "/hooks/pre-tool-use", request)
}

func (c *client) PostToolUse(ctx context.Context, request PostToolUseRequest) (ToolUseResponse, error) {
	return c.post[PostToolUseRequest, ToolUseResponse](ctx, "/hooks/post-tool-use", request)
}

func (c *client) Stop(ctx context.Context, request StopRequest) (StopResponse, error) {
	return c.post[StopRequest, StopResponse](ctx, "/hooks/stop", request)
}

func (c *client) SubagentStop(ctx context.Context, request StopRequest) (StopResponse, error) {
	return c.post[StopRequest, StopResponse](ctx, "/hooks/subagent-stop", request)
}

func (c *client) SessionEnd(ctx context.Context, request SessionEndRequest) (SessionEndResponse, error) {
	return c.post[SessionEndRequest, SessionEndResponse](ctx, "/hooks/session-end", request)
}

func (c *client) ModelUsage(ctx context.Context, request ModelUsageRequest) (ModelUsageResponse, error) {
	return c.post[ModelUsageRequest, ModelUsageResponse](ctx, "/hooks/model-usage", request)
}

func (c *client) Close() error {
	if err := c.resty.Close(); err != nil {
		return fmt.Errorf("close externalFacingServer client: %w", err)
	}
	return nil
}
