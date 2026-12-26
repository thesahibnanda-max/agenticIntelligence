package analysisWingClient

import (
	"context"
	"fmt"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/api_ctx"
	"resty.dev/v3"
)

const baseURL = "http://127.0.0.1:12835"

type AnalysisWingClient interface {
	GetSessions(ctx context.Context, request GetSessionsRequest) (GetSessionsResponse, error)
	GetSessionByID(ctx context.Context, request GetSessionByIDRequest) (GetSessionByIDResponse, error)
	GetSessionFacts(ctx context.Context, request GetSessionFactsRequest) (GetSessionFactsResponse, error)
	GetFindings(ctx context.Context, request GetFindingsRequest) (GetFindingsResponse, error)
	DismissFinding(ctx context.Context, request DismissFindingRequest) (DismissFindingResponse, error)
	GetModels(ctx context.Context, request GetModelsRequest) (GetModelsResponse, error)
	CompareModels(ctx context.Context, request CompareModelsRequest) (CompareModelsResponse, error)
	SearchFindings(ctx context.Context, request SearchFindingsRequest) (SearchFindingsResponse, error)
	SearchSessions(ctx context.Context, request SearchSessionsRequest) (SearchSessionsResponse, error)
	SearchCalls(ctx context.Context, request SearchCallsRequest) (SearchCallsResponse, error)
	GetFacets(ctx context.Context, request GetFacetsRequest) (GetFacetsResponse, error)
	GetSummary(ctx context.Context, request GetSummaryRequest) (GetSummaryResponse, error)
	GetSeries(ctx context.Context, request GetSeriesRequest) (GetSeriesResponse, error)
	GetDurations(ctx context.Context, request GetDurationsRequest) (GetDurationsResponse, error)
	GetHeatmap(ctx context.Context, request GetHeatmapRequest) (GetHeatmapResponse, error)
	GetTools(ctx context.Context, request GetToolsRequest) (GetToolsResponse, error)
	ComputeFunnel(ctx context.Context, request ComputeFunnelRequest) (ComputeFunnelResponse, error)
	GetFlow(ctx context.Context, request GetFlowRequest) (GetFlowResponse, error)
	Close() error
}

type client struct {
	resty *resty.Client
}

func NewAnalysisWingClient(apiCtx apiCtx.Context) AnalysisWingClient {
	return &client{
		resty: resty.New().
			SetBaseURL(baseURL).
			SetHeader("Origin", fmt.Sprintf("http://127.0.0.1:%d", apiCtx.Port())).
			SetHeader("Content-Type", "application/json"),
	}
}

func (c *client) GetSessions(ctx context.Context, request GetSessionsRequest) (GetSessionsResponse, error) {
	return c.post[GetSessionsRequest, GetSessionsResponse](ctx, "/sessions/get-all", request)
}

func (c *client) GetSessionByID(ctx context.Context, request GetSessionByIDRequest) (GetSessionByIDResponse, error) {
	return c.post[GetSessionByIDRequest, GetSessionByIDResponse](ctx, "/sessions/get-by-id", request)
}

func (c *client) GetSessionFacts(ctx context.Context, request GetSessionFactsRequest) (GetSessionFactsResponse, error) {
	return c.post[GetSessionFactsRequest, GetSessionFactsResponse](ctx, "/sessions/get-facts", request)
}

func (c *client) GetFindings(ctx context.Context, request GetFindingsRequest) (GetFindingsResponse, error) {
	return c.post[GetFindingsRequest, GetFindingsResponse](ctx, "/findings/get-all", request)
}

func (c *client) DismissFinding(ctx context.Context, request DismissFindingRequest) (DismissFindingResponse, error) {
	return c.post[DismissFindingRequest, DismissFindingResponse](ctx, "/findings/dismiss", request)
}

func (c *client) GetModels(ctx context.Context, request GetModelsRequest) (GetModelsResponse, error) {
	return c.post[GetModelsRequest, GetModelsResponse](ctx, "/models/get-all", request)
}

func (c *client) CompareModels(ctx context.Context, request CompareModelsRequest) (CompareModelsResponse, error) {
	return c.post[CompareModelsRequest, CompareModelsResponse](ctx, "/models/compare", request)
}

func (c *client) Close() error {
	if err := c.resty.Close(); err != nil {
		return fmt.Errorf("close analysisWing client: %w", err)
	}
	return nil
}
