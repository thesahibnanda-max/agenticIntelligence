package handler

import (
	"log"
	"strings"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/api_ctx"
	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/service"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/web"
	"github.com/valyala/fasthttp"
)

const (
	forwardPrefix = "/api"
	notAvailable  = "this can't be shown right now"
	notValid      = "this can't be shown with these filters"
)

type Handler interface {
	GetPage(ctx *fasthttp.RequestCtx)
	GetConfig(ctx *fasthttp.RequestCtx)
	GetFunnels(ctx *fasthttp.RequestCtx)
	SaveFunnel(ctx *fasthttp.RequestCtx)
	RemoveFunnel(ctx *fasthttp.RequestCtx)
	Forward(ctx *fasthttp.RequestCtx)
}

type handler struct {
	service service.Service
	apiCtx  apiCtx.Context
	web     web.Web
}

func NewHandler(service service.Service, apiCtx apiCtx.Context, web web.Web) Handler {
	return &handler{service: service, apiCtx: apiCtx, web: web}
}

func (h *handler) GetPage(ctx *fasthttp.RequestCtx) {
	file, ok := h.web.Open(string(ctx.Path()))
	if !ok {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetContentType("text/plain; charset=utf-8")
		ctx.SetBodyString("This file doesn't exist. If the whole page is missing, build it first: npm ci && npm run build in uiLayer/page, then go build in uiLayer.")
		return
	}
	cacheControl := "no-cache"
	if file.IsUnchanged {
		cacheControl = "public, max-age=31536000, immutable"
	}
	ctx.Response.Header.Set(fasthttp.HeaderCacheControl, cacheControl)
	ctx.SetContentType(file.ContentType)
	ctx.SetBody(file.Content)
}

func (h *handler) GetConfig(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetConfig)
}

func (h *handler) GetFunnels(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.GetFunnels)
}

func (h *handler) SaveFunnel(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.SaveFunnel)
}

func (h *handler) RemoveFunnel(ctx *fasthttp.RequestCtx) {
	h.handle(ctx, h.service.RemoveFunnel)
}

func (h *handler) Forward(ctx *fasthttp.RequestCtx) {
	endpoint := strings.TrimPrefix(string(ctx.Path()), forwardPrefix)
	if !h.apiCtx.IsForwarded(endpoint) {
		h.writeError(ctx, fasthttp.StatusNotFound, "endpoint does not exist")
		return
	}
	response, err := h.service.Forward(ctx, externalFacingServerClient.ForwardRequest{Endpoint: endpoint, Body: ctx.Request.Body()})
	if err != nil {
		log.Printf("forward %s: %v", endpoint, err)
		h.writeError(ctx, fasthttp.StatusServiceUnavailable, notAvailable)
		return
	}
	switch {
	case response.StatusCode == fasthttp.StatusOK:
		h.writeBody(ctx, response.StatusCode, response.Body)
	case response.StatusCode >= fasthttp.StatusInternalServerError:
		log.Printf("forward %s: status %d: %s", endpoint, response.StatusCode, response.Body)
		h.writeError(ctx, fasthttp.StatusServiceUnavailable, notAvailable)
	default:
		log.Printf("forward %s: status %d: %s", endpoint, response.StatusCode, response.Body)
		h.writeError(ctx, fasthttp.StatusBadRequest, notValid)
	}
}
