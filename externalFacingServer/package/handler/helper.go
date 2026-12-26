package handler

import (
	"context"
	"fmt"

	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/validator"
	"github.com/valyala/fasthttp"
)

func (h *handler) handle[Request, Response any](ctx *fasthttp.RequestCtx, serve func(ctx context.Context, request Request) (Response, error)) {
	request, err := utils.FromStringOrByteArrayToObject[Request](ctx.Request.Body())
	if err != nil {
		h.writeError(ctx, fasthttp.StatusBadRequest, fmt.Errorf("decode request: %w", err))
		return
	}

	response, err := serve(ctx, request)
	if validator.IsValidationError(err) || analysisWingClient.IsRefused(err) {
		h.writeError(ctx, fasthttp.StatusBadRequest, err)
		return
	}
	if err != nil {
		h.writeError(ctx, fasthttp.StatusInternalServerError, err)
		return
	}

	body, err := utils.FromObjectToStringOrByteArray[Response, []byte](response)
	if err != nil {
		h.writeError(ctx, fasthttp.StatusInternalServerError, fmt.Errorf("encode response: %w", err))
		return
	}
	h.writeBody(ctx, fasthttp.StatusOK, body)
}

func (h *handler) writeError(ctx *fasthttp.RequestCtx, statusCode int, err error) {
	body, _ := utils.FromObjectToStringOrByteArray[map[string]string, []byte](map[string]string{"error": err.Error()})
	h.writeBody(ctx, statusCode, body)
}

func (h *handler) writeBody(ctx *fasthttp.RequestCtx, statusCode int, body []byte) {
	ctx.SetStatusCode(statusCode)
	ctx.SetContentType("application/json")
	ctx.SetBody(body)
}
