package intelligenceWingClient

import (
	"context"
	"fmt"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/api_ctx"
	"resty.dev/v3"
)

const baseURL = "http://127.0.0.1:12836"

type IntelligenceWingClient interface {
	GetPredictions(ctx context.Context, request GetPredictionsRequest) (GetPredictionsResponse, error)
	Close() error
}

type client struct {
	resty *resty.Client
}

func NewIntelligenceWingClient(apiCtx apiCtx.Context) IntelligenceWingClient {
	return &client{
		resty: resty.New().
			SetBaseURL(baseURL).
			SetHeader("Origin", fmt.Sprintf("http://127.0.0.1:%d", apiCtx.Port())).
			SetHeader("Content-Type", "application/json"),
	}
}

func (c *client) GetPredictions(ctx context.Context, request GetPredictionsRequest) (GetPredictionsResponse, error) {
	return c.post[GetPredictionsRequest, GetPredictionsResponse](ctx, "/predictions/get-all", request)
}

func (c *client) Close() error {
	return c.resty.Close()
}
