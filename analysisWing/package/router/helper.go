package router

import (
	"fmt"
	"runtime/debug"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
	"github.com/valyala/fasthttp"
)

func (r *router) onlyAllowedOrigin(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		isAllowed := string(ctx.Request.Header.Peek(fasthttp.HeaderOrigin)) == r.apiCtx.AllowedOrigin()
		if isAllowed {
			next(ctx)
		} else {
			r.writeError(ctx, fasthttp.StatusForbidden, "only externalFacingServer can call this API")
		}
		ctx.Response.Header.Set(fasthttp.HeaderAccessControlAllowOrigin, r.apiCtx.AllowedOrigin())
		ctx.Response.Header.Set(fasthttp.HeaderVary, fasthttp.HeaderOrigin)
	}
}

func (r *router) preflight(ctx *fasthttp.RequestCtx) {
	ctx.SetStatusCode(fasthttp.StatusNoContent)
	ctx.Response.Header.Set(fasthttp.HeaderAccessControlAllowMethods, fasthttp.MethodPost)
	ctx.Response.Header.Set(fasthttp.HeaderAccessControlAllowHeaders, fasthttp.HeaderContentType)
}

func (r *router) recoverPanic(ctx *fasthttp.RequestCtx, recovered interface{}) {
	ctx.Logger().Printf("panic: %v\n%s", recovered, debug.Stack())
	r.writeError(ctx, fasthttp.StatusInternalServerError, "internal error")
}

func (r *router) notFound(ctx *fasthttp.RequestCtx) {
	r.writeError(ctx, fasthttp.StatusNotFound, fmt.Sprintf("endpoint %q does not exist", ctx.Path()))
}

func (r *router) methodNotAllowed(ctx *fasthttp.RequestCtx) {
	r.writeError(ctx, fasthttp.StatusMethodNotAllowed, fmt.Sprintf("method %s is not allowed, use POST", ctx.Method()))
}

func (r *router) writeError(ctx *fasthttp.RequestCtx, statusCode int, message string) {
	body, _ := utils.FromObjectToStringOrByteArray[map[string]string, []byte](map[string]string{"error": message})
	ctx.SetStatusCode(statusCode)
	ctx.SetContentType("application/json")
	ctx.SetBody(body)
}
