package analysisWingClient

import "context"

func (c *client) SearchCalls(ctx context.Context, request SearchCallsRequest) (SearchCallsResponse, error) {
	return c.post[SearchCallsRequest, SearchCallsResponse](ctx, "/calls/search", request)
}

func (c *client) GetFacets(ctx context.Context, request GetFacetsRequest) (GetFacetsResponse, error) {
	return c.post[GetFacetsRequest, GetFacetsResponse](ctx, "/calls/get-facets", request)
}

func (c *client) GetSummary(ctx context.Context, request GetSummaryRequest) (GetSummaryResponse, error) {
	return c.post[GetSummaryRequest, GetSummaryResponse](ctx, "/numbers/get-summary", request)
}

func (c *client) GetSeries(ctx context.Context, request GetSeriesRequest) (GetSeriesResponse, error) {
	return c.post[GetSeriesRequest, GetSeriesResponse](ctx, "/numbers/get-series", request)
}

func (c *client) GetDurations(ctx context.Context, request GetDurationsRequest) (GetDurationsResponse, error) {
	return c.post[GetDurationsRequest, GetDurationsResponse](ctx, "/numbers/get-durations", request)
}

func (c *client) GetHeatmap(ctx context.Context, request GetHeatmapRequest) (GetHeatmapResponse, error) {
	return c.post[GetHeatmapRequest, GetHeatmapResponse](ctx, "/numbers/get-heatmap", request)
}

func (c *client) GetTools(ctx context.Context, request GetToolsRequest) (GetToolsResponse, error) {
	return c.post[GetToolsRequest, GetToolsResponse](ctx, "/tools/get-all", request)
}

func (c *client) ComputeFunnel(ctx context.Context, request ComputeFunnelRequest) (ComputeFunnelResponse, error) {
	return c.post[ComputeFunnelRequest, ComputeFunnelResponse](ctx, "/funnels/compute", request)
}

func (c *client) GetFlow(ctx context.Context, request GetFlowRequest) (GetFlowResponse, error) {
	return c.post[GetFlowRequest, GetFlowResponse](ctx, "/flows/get", request)
}

func (c *client) SearchSessions(ctx context.Context, request SearchSessionsRequest) (SearchSessionsResponse, error) {
	return c.post[SearchSessionsRequest, SearchSessionsResponse](ctx, "/sessions/search", request)
}

func (c *client) SearchFindings(ctx context.Context, request SearchFindingsRequest) (SearchFindingsResponse, error) {
	return c.post[SearchFindingsRequest, SearchFindingsResponse](ctx, "/findings/search", request)
}
