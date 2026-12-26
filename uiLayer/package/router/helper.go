package router

import (
	"fmt"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/utils"
	"github.com/valyala/fasthttp"
)

const contentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; manifest-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func (r *router) protect(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	hosts := []string{fmt.Sprintf("127.0.0.1:%d", r.apiCtx.Port()), fmt.Sprintf("localhost:%d", r.apiCtx.Port())}
	return func(ctx *fasthttp.RequestCtx) {
		host := string(ctx.Host())
		origin := string(ctx.Request.Header.Peek(fasthttp.HeaderOrigin))
		isJSON := strings.HasPrefix(string(ctx.Request.Header.ContentType()), "application/json")
		switch {
		case !slices.Contains(hosts, host), origin != "" && origin != "http://"+host:
			r.writeError(ctx, fasthttp.StatusForbidden, "only this page may use this address")
		case ctx.IsPost() && !isJSON:
			r.writeError(ctx, fasthttp.StatusUnsupportedMediaType, "requests must be application/json")
		default:
			next(ctx)
		}
		ctx.Response.Header.Set(fasthttp.HeaderContentSecurityPolicy, contentSecurityPolicy)
		ctx.Response.Header.Set(fasthttp.HeaderXContentTypeOptions, "nosniff")
		ctx.Response.Header.Set(fasthttp.HeaderReferrerPolicy, "no-referrer")
	}
}

func (r *router) recoverPanic(ctx *fasthttp.RequestCtx, recovered interface{}) {
	ctx.Logger().Printf("panic: %v\n%s", recovered, debug.Stack())
	r.writeError(ctx, fasthttp.StatusInternalServerError, "internal error")
}

func (r *router) methodNotAllowed(ctx *fasthttp.RequestCtx) {
	r.writeError(ctx, fasthttp.StatusMethodNotAllowed, fmt.Sprintf("method %s is not allowed here", ctx.Method()))
}

func (r *router) writeError(ctx *fasthttp.RequestCtx, statusCode int, message string) {
	body, _ := utils.FromObjectToStringOrByteArray[map[string]string, []byte](map[string]string{"error": message})
	ctx.SetStatusCode(statusCode)
	ctx.SetContentType("application/json")
	ctx.SetBody(body)
}
