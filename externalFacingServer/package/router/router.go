package router

import (
	"fmt"

	fasthttpRouter "github.com/fasthttp/router"
	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/api_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/handler"
	"github.com/valyala/fasthttp"
)

const maxRequestBodyBytes = 64 << 20

type Router interface {
	ListenAndServe() error
	Close() error
}

type router struct {
	handler handler.Handler
	apiCtx  apiCtx.Context
	server  *fasthttp.Server
}

func NewRouter(handler handler.Handler, apiCtx apiCtx.Context) Router {
	r := &router{handler: handler, apiCtx: apiCtx}
	r.server = &fasthttp.Server{
		Handler:            r.allowLocalOrigins(r.routes().Handler),
		MaxRequestBodySize: maxRequestBodyBytes,
	}
	return r
}

func (r *router) ListenAndServe() error {
	address := fmt.Sprintf("127.0.0.1:%d", r.apiCtx.Port())
	if err := r.server.ListenAndServe(address); err != nil {
		return fmt.Errorf("listen on %s: %w", address, err)
	}
	return nil
}

func (r *router) Close() error {
	if err := r.server.Shutdown(); err != nil {
		return fmt.Errorf("shut down server: %w", err)
	}
	return nil
}

func (r *router) routes() *fasthttpRouter.Router {
	routes := fasthttpRouter.New()
	routes.PanicHandler = r.recoverPanic
	routes.NotFound = r.notFound
	routes.MethodNotAllowed = r.methodNotAllowed
	routes.GlobalOPTIONS = r.preflight

	routes.POST(r.apiCtx.StartSessionCurl().Endpoint, r.handler.SessionStartHook)
	routes.POST(r.apiCtx.UserPromptCurl().Endpoint, r.handler.UserPromptSubmitHook)
	routes.POST(r.apiCtx.PreToolUseCurl().Endpoint, r.handler.PreToolUseHook)
	routes.POST(r.apiCtx.PostToolUseCurl().Endpoint, r.handler.PostToolUseHook)
	routes.POST(r.apiCtx.StopCurl().Endpoint, r.handler.StopHook)
	routes.POST(r.apiCtx.SubagentStopCurl().Endpoint, r.handler.SubagentStopHook)
	routes.POST(r.apiCtx.SessionEndCurl().Endpoint, r.handler.SessionEndHook)
	routes.POST(r.apiCtx.ModelUsageCurl().Endpoint, r.handler.ModelUsageHook)
	routes.POST(r.apiCtx.GetEventByIDCurl().Endpoint, r.handler.GetEventByID)
	routes.POST(r.apiCtx.GetEventsByIDsCurl().Endpoint, r.handler.GetEventsByIDs)
	routes.POST(r.apiCtx.GetEventsBySessionIDCurl().Endpoint, r.handler.GetEventsBySessionID)
	routes.POST(r.apiCtx.GetAnalysisSessionsCurl().Endpoint, r.handler.GetAnalysisSessions)
	routes.POST(r.apiCtx.GetAnalysisSessionByIDCurl().Endpoint, r.handler.GetAnalysisSessionByID)
	routes.POST(r.apiCtx.GetAnalysisSessionFactsCurl().Endpoint, r.handler.GetAnalysisSessionFacts)
	routes.POST(r.apiCtx.GetAnalysisFindingsCurl().Endpoint, r.handler.GetAnalysisFindings)
	routes.POST(r.apiCtx.DismissAnalysisFindingCurl().Endpoint, r.handler.DismissAnalysisFinding)
	routes.POST(r.apiCtx.GetAnalysisModelsCurl().Endpoint, r.handler.GetAnalysisModels)
	routes.POST(r.apiCtx.CompareAnalysisModelsCurl().Endpoint, r.handler.CompareAnalysisModels)
	routes.POST(r.apiCtx.GetProjectsCurl().Endpoint, r.handler.GetProjects)
	routes.POST(r.apiCtx.GetLatestEventsCurl().Endpoint, r.handler.GetLatestEvents)
	routes.POST(r.apiCtx.GetPredictionsCurl().Endpoint, r.handler.GetPredictions)
	routes.POST(r.apiCtx.SearchAnalysisFindingsCurl().Endpoint, r.handler.SearchAnalysisFindings)
	routes.POST(r.apiCtx.SearchAnalysisSessionsCurl().Endpoint, r.handler.SearchAnalysisSessions)
	routes.POST(r.apiCtx.SearchAnalysisCallsCurl().Endpoint, r.handler.SearchAnalysisCalls)
	routes.POST(r.apiCtx.GetAnalysisFacetsCurl().Endpoint, r.handler.GetAnalysisFacets)
	routes.POST(r.apiCtx.GetAnalysisSummaryCurl().Endpoint, r.handler.GetAnalysisSummary)
	routes.POST(r.apiCtx.GetAnalysisSeriesCurl().Endpoint, r.handler.GetAnalysisSeries)
	routes.POST(r.apiCtx.GetAnalysisDurationsCurl().Endpoint, r.handler.GetAnalysisDurations)
	routes.POST(r.apiCtx.GetAnalysisHeatmapCurl().Endpoint, r.handler.GetAnalysisHeatmap)
	routes.POST(r.apiCtx.GetAnalysisToolsCurl().Endpoint, r.handler.GetAnalysisTools)
	routes.POST(r.apiCtx.ComputeAnalysisFunnelCurl().Endpoint, r.handler.ComputeAnalysisFunnel)
	routes.POST(r.apiCtx.GetAnalysisFlowCurl().Endpoint, r.handler.GetAnalysisFlow)
	return routes
}
