package router

import (
	"errors"
	"fmt"
	"net"

	fasthttpRouter "github.com/fasthttp/router"
	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/api_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/handler"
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
		Handler:            r.protect(fasthttp.CompressHandler(r.routes().Handler)),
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
	routes.MethodNotAllowed = r.methodNotAllowed
	routes.RedirectTrailingSlash = false
	routes.RedirectFixedPath = false

	routes.POST("/ui/get-config", r.handler.GetConfig)
	routes.POST("/ui/funnels/get-all", r.handler.GetFunnels)
	routes.POST("/ui/funnels/save", r.handler.SaveFunnel)
	routes.POST("/ui/funnels/remove", r.handler.RemoveFunnel)
	routes.POST("/api/{endpoint:*}", r.handler.Forward)
	routes.GET("/", r.handler.GetPage)
	routes.GET("/{file:*}", r.handler.GetPage)
	return routes
}
