package externalFacingServerClient

import (
	"context"
	"fmt"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/api_ctx"
	"resty.dev/v3"
)

type ForwardRequest struct {
	Endpoint string
	Body     []byte
}

type ForwardResponse struct {
	StatusCode int
	Body       []byte
}

type ExternalFacingServerClient interface {
	Forward(ctx context.Context, request ForwardRequest) (ForwardResponse, error)
	Close() error
}

type client struct {
	resty *resty.Client
}

func NewExternalFacingServerClient(apiCtx apiCtx.Context) ExternalFacingServerClient {
	return &client{resty: resty.New().SetBaseURL(apiCtx.ExternalFacingServerURL()).SetHeader("Content-Type", "application/json")}
}

func (c *client) Forward(ctx context.Context, request ForwardRequest) (ForwardResponse, error) {
	result, err := c.resty.R().SetContext(ctx).SetBody(request.Body).Post(request.Endpoint)
	if err != nil {
		return ForwardResponse{}, fmt.Errorf("call externalFacingServer, is it running?: %w", err)
	}
	return ForwardResponse{StatusCode: result.StatusCode(), Body: result.Bytes()}, nil
}

func (c *client) Close() error {
	return c.resty.Close()
}
