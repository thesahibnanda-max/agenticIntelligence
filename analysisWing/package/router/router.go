package router

import (
	"errors"
	"fmt"
	"net"

	fasthttpRouter "github.com/fasthttp/router"
	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/api_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/handler"
	"github.com/valyala/fasthttp"
)

const maxRequestBodyBytes = 1 << 20

type Router interface {
	Listen() error
	Serve() error
	Close() error
}

type router struct {
	handler  handler.Handler
	apiCtx   apiCtx.Context
	server   *fasthttp.Server
	listener net.Listener
}

func NewRouter(handler handler.Handler, apiCtx apiCtx.Context) Router {
	r := &router{handler: handler, apiCtx: apiCtx}
	r.server = &fasthttp.Server{
		Handler:            r.onlyAllowedOrigin(r.routes().Handler),
		MaxRequestBodySize: maxRequestBodyBytes,
	}
	return r
}

func (r *router) Listen() error {
	address := fmt.Sprintf("127.0.0.1:%d", r.apiCtx.Port())
	listener, err := net.Listen("tcp4", address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", address, err)
	}
	r.listener = listener
	return nil
}

func (r *router) Serve() error {
	if err := r.server.Serve(r.listener); err != nil {
		return fmt.Errorf("serve requests: %w", err)
	}
	return nil
}

func (r *router) Close() error {
	if r.listener == nil {
		return nil
	}
	if err := r.server.Shutdown(); err != nil {
		return fmt.Errorf("shut down server: %w", err)
	}
	if err := r.listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("close listener: %w", err)
	}
	return nil
}

func (r *router) routes() *fasthttpRouter.Router {
	routes := fasthttpRouter.New()
	routes.PanicHandler = r.recoverPanic
	routes.NotFound = r.notFound
	routes.MethodNotAllowed = r.methodNotAllowed
	routes.GlobalOPTIONS = r.preflight

	routes.POST(r.apiCtx.GetSessionsCurl().Endpoint, r.handler.GetSessions)
	routes.POST(r.apiCtx.GetSessionByIDCurl().Endpoint, r.handler.GetSessionByID)
	routes.POST(r.apiCtx.GetSessionFactsCurl().Endpoint, r.handler.GetSessionFacts)
	routes.POST(r.apiCtx.GetFindingsCurl().Endpoint, r.handler.GetFindings)
	routes.POST(r.apiCtx.DismissFindingCurl().Endpoint, r.handler.DismissFinding)
	routes.POST(r.apiCtx.GetModelsCurl().Endpoint, r.handler.GetModels)
	routes.POST(r.apiCtx.CompareModelsCurl().Endpoint, r.handler.CompareModels)
	routes.POST(r.apiCtx.SearchFindingsCurl().Endpoint, r.handler.SearchFindings)
	routes.POST(r.apiCtx.SearchSessionsCurl().Endpoint, r.handler.SearchSessions)
	routes.POST(r.apiCtx.SearchCallsCurl().Endpoint, r.handler.SearchCalls)
	routes.POST(r.apiCtx.GetFacetsCurl().Endpoint, r.handler.GetFacets)
	routes.POST(r.apiCtx.GetSummaryCurl().Endpoint, r.handler.GetSummary)
	routes.POST(r.apiCtx.GetSeriesCurl().Endpoint, r.handler.GetSeries)
	routes.POST(r.apiCtx.GetDurationsCurl().Endpoint, r.handler.GetDurations)
	routes.POST(r.apiCtx.GetHeatmapCurl().Endpoint, r.handler.GetHeatmap)
	routes.POST(r.apiCtx.GetToolsCurl().Endpoint, r.handler.GetTools)
	routes.POST(r.apiCtx.ComputeFunnelCurl().Endpoint, r.handler.ComputeFunnel)
	routes.POST(r.apiCtx.GetFlowCurl().Endpoint, r.handler.GetFlow)
	return routes
}
