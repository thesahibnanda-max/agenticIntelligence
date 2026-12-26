package handler

import (
	"context"
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/utils"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/validator"
	"github.com/valyala/fasthttp"
)

func (h *handler) handle[Request, Response any](ctx *fasthttp.RequestCtx, serve func(ctx context.Context, request Request) (Response, error)) {
	request, err := utils.FromStringOrByteArrayToObject[Request](ctx.Request.Body())
	if err != nil {
		h.writeError(ctx, fasthttp.StatusBadRequest, fmt.Sprintf("decode request: %v", err))
		return
	}
	response, err := serve(ctx, request)
	if validator.IsValidationError(err) {
		h.writeError(ctx, fasthttp.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		h.writeError(ctx, fasthttp.StatusInternalServerError, err.Error())
		return
	}
	body, err := utils.FromObjectToStringOrByteArray[Response, []byte](response)
	if err != nil {
		h.writeError(ctx, fasthttp.StatusInternalServerError, fmt.Sprintf("encode response: %v", err))
		return
	}
	h.writeBody(ctx, fasthttp.StatusOK, body)
}

func (h *handler) writeError(ctx *fasthttp.RequestCtx, statusCode int, message string) {
	body, _ := utils.FromObjectToStringOrByteArray[map[string]string, []byte](map[string]string{"error": message})
	h.writeBody(ctx, statusCode, body)
}

func (h *handler) writeBody(ctx *fasthttp.RequestCtx, statusCode int, body []byte) {
	ctx.SetStatusCode(statusCode)
	ctx.SetContentType("application/json")
	ctx.Response.Header.Set(fasthttp.HeaderCacheControl, "no-store")
	ctx.SetBody(body)
}
