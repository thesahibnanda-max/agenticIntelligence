package handler

import (
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/service"
	"github.com/valyala/fasthttp"
)

type Handler interface {
	SessionStartHook(ctx *fasthttp.RequestCtx)
	UserPromptSubmitHook(ctx *fasthttp.RequestCtx)
	PreToolUseHook(ctx *fasthttp.RequestCtx)
	PostToolUseHook(ctx *fasthttp.RequestCtx)
	StopHook(ctx *fasthttp.RequestCtx)
	SubagentStopHook(ctx *fasthttp.RequestCtx)
	SessionEndHook(ctx *fasthttp.RequestCtx)
	ModelUsageHook(ctx *fasthttp.RequestCtx)
	GetEventByID(ctx *fasthttp.RequestCtx)
	GetEventsByIDs(ctx *fasthttp.RequestCtx)
	GetEventsBySessionID(ctx *fasthttp.RequestCtx)
	GetAnalysisSessions(ctx *fasthttp.RequestCtx)
	GetAnalysisSessionByID(ctx *fasthttp.RequestCtx)
	GetAnalysisSessionFacts(ctx *fasthttp.RequestCtx)
	GetAnalysisFindings(ctx *fasthttp.RequestCtx)
	DismissAnalysisFinding(ctx *fasthttp.RequestCtx)
	GetAnalysisModels(ctx *fasthttp.RequestCtx)
	CompareAnalysisModels(ctx *fasthttp.RequestCtx)
	GetProjects(ctx *fasthttp.RequestCtx)
	GetLatestEvents(ctx *fasthttp.RequestCtx)
	GetPredictions(ctx *fasthttp.RequestCtx)
	SearchAnalysisFindings(ctx *fasthttp.RequestCtx)
	SearchAnalysisSessions(ctx *fasthttp.RequestCtx)
	SearchAnalysisCalls(ctx *fasthttp.RequestCtx)
	GetAnalysisFacets(ctx *fasthttp.RequestCtx)
	GetAnalysisSummary(ctx *fasthttp.RequestCtx)
	GetAnalysisSeries(ctx *fasthttp.RequestCtx)
	GetAnalysisDurations(ctx *fasthttp.RequestCtx)
	GetAnalysisHeatmap(ctx *fasthttp.RequestCtx)
	GetAnalysisTools(ctx *fasthttp.RequestCtx)
	ComputeAnalysisFunnel(ctx *fasthttp.RequestCtx)
	GetAnalysisFlow(ctx *fasthttp.RequestCtx)
}

type handler struct {
	service service.Service
}

func NewHandler(service service.Service) Handler {
	return &handler{service: service}
}

func (h *handler) SessionStartHook(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SessionStartHook)
}

func (h *handler) UserPromptSubmitHook(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.UserPromptSubmitHook)
}

func (h *handler) PreToolUseHook(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.PreToolUseHook)
}

func (h *handler) PostToolUseHook(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.PostToolUseHook)
}

func (h *handler) StopHook(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.StopHook)
}

func (h *handler) SubagentStopHook(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SubagentStopHook)
}

func (h *handler) SessionEndHook(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SessionEndHook)
}

func (h *handler) ModelUsageHook(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.ModelUsageHook)
}

func (h *handler) GetEventByID(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetEventByID)
}

func (h *handler) GetEventsByIDs(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetEventsByIDs)
}

func (h *handler) GetEventsBySessionID(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetEventsBySessionID)
}

func (h *handler) GetAnalysisSessions(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisSessions)
}

func (h *handler) GetAnalysisSessionByID(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisSessionByID)
}

func (h *handler) GetAnalysisSessionFacts(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisSessionFacts)
}

func (h *handler) GetAnalysisFindings(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisFindings)
}

func (h *handler) DismissAnalysisFinding(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.DismissAnalysisFinding)
}

func (h *handler) GetAnalysisModels(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetAnalysisModels)
}

func (h *handler) CompareAnalysisModels(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.CompareAnalysisModels)
}
