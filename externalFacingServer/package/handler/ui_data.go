package handler

import "github.com/valyala/fasthttp"

func (h *handler) GetProjects(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetProjects)
}

func (h *handler) GetLatestEvents(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetLatestEvents)
}

func (h *handler) GetPredictions(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetPredictions)
}

func (h *handler) SearchAnalysisCalls(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SearchAnalysisCalls)
}

func (h *handler) GetAnalysisFacets(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisFacets)
}

func (h *handler) GetAnalysisSummary(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisSummary)
}

func (h *handler) GetAnalysisSeries(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisSeries)
}

func (h *handler) GetAnalysisDurations(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisDurations)
}

func (h *handler) GetAnalysisHeatmap(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisHeatmap)
}

func (h *handler) GetAnalysisTools(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisTools)
}

func (h *handler) ComputeAnalysisFunnel(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.ComputeAnalysisFunnel)
}

func (h *handler) GetAnalysisFlow(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisFlow)
}

func (h *handler) SearchAnalysisSessions(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SearchAnalysisSessions)
}

func (h *handler) SearchAnalysisFindings(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SearchAnalysisFindings)
}
