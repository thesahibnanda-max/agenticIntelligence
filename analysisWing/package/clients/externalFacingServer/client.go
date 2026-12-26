package externalFacingServerClient

import (
	"context"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/api_ctx"
	"resty.dev/v3"
)

type ExternalFacingServerClient interface {
	GetEventsByIDs(ctx context.Context, request GetEventsByIDsRequest) (GetEventsByIDsResponse, error)
	Close() error
}

type client struct {
	resty *resty.Client
}

func NewExternalFacingServerClient(apiCtx apiCtx.Context) ExternalFacingServerClient {
	return &client{resty: resty.New().SetBaseURL(apiCtx.AllowedOrigin()).SetHeader("Content-Type", "application/json")}
}

func (c *client) GetEventsByIDs(ctx context.Context, request GetEventsByIDsRequest) (GetEventsByIDsResponse, error) {
	return c.post[GetEventsByIDsRequest, GetEventsByIDsResponse](ctx, "/events/get-by-ids", request)
}

func (c *client) Close() error {
	return c.resty.Close()
}
