package handler

import (
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/service"
	"github.com/valyala/fasthttp"
)

type Handler interface {
	GetSessions(ctx *fasthttp.RequestCtx)
	GetSessionByID(ctx *fasthttp.RequestCtx)
	GetSessionFacts(ctx *fasthttp.RequestCtx)
	GetFindings(ctx *fasthttp.RequestCtx)
	DismissFinding(ctx *fasthttp.RequestCtx)
	GetModels(ctx *fasthttp.RequestCtx)
	CompareModels(ctx *fasthttp.RequestCtx)
	SearchFindings(ctx *fasthttp.RequestCtx)
	SearchSessions(ctx *fasthttp.RequestCtx)
	SearchCalls(ctx *fasthttp.RequestCtx)
	GetFacets(ctx *fasthttp.RequestCtx)
	GetSummary(ctx *fasthttp.RequestCtx)
	GetSeries(ctx *fasthttp.RequestCtx)
	GetDurations(ctx *fasthttp.RequestCtx)
	GetHeatmap(ctx *fasthttp.RequestCtx)
	GetTools(ctx *fasthttp.RequestCtx)
	ComputeFunnel(ctx *fasthttp.RequestCtx)
	GetFlow(ctx *fasthttp.RequestCtx)
}

type handler struct {
	service service.Service
}

func NewHandler(service service.Service) Handler {
	return &handler{service: service}
}

func (h *handler) GetSessions(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetSessions)
}

func (h *handler) GetSessionByID(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetSessionByID)
}

func (h *handler) GetSessionFacts(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetSessionFacts)
}

func (h *handler) GetFindings(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetFindings)
}

func (h *handler) DismissFinding(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.DismissFinding)
}

func (h *handler) GetModels(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetModels)
}

func (h *handler) CompareModels(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.CompareModels)
}

func (h *handler) SearchCalls(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SearchCalls)
}

func (h *handler) GetFacets(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetFacets)
}

func (h *handler) GetSummary(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetSummary)
}

func (h *handler) GetSeries(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetSeries)
}

func (h *handler) GetDurations(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetDurations)
}

func (h *handler) GetHeatmap(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetHeatmap)
}

func (h *handler) GetTools(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetTools)
}

func (h *handler) ComputeFunnel(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.ComputeFunnel)
}

func (h *handler) GetFlow(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetFlow)
}

func (h *handler) SearchSessions(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SearchSessions)
}

func (h *handler) SearchFindings(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SearchFindings)
}
