package router

import (
	"fmt"
	"net/url"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
	"github.com/valyala/fasthttp"
)

func (r *router) allowLocalOrigins(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		origin := string(ctx.Request.Header.Peek(fasthttp.HeaderOrigin))
		if origin == "" {
			next(ctx)
			return
		}
		if !r.isLocalOrigin(origin) {
			r.writeError(ctx, fasthttp.StatusForbidden, "only pages on this computer may call this API")
			return
		}
		next(ctx)
		ctx.Response.Header.Set(fasthttp.HeaderAccessControlAllowOrigin, origin)
		ctx.Response.Header.Set(fasthttp.HeaderVary, fasthttp.HeaderOrigin)
	}
}

func (r *router) isLocalOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return false
	}
	return slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, strings.ToLower(parsed.Hostname()))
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
