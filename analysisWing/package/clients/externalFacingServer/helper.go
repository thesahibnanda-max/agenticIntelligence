package externalFacingServerClient

import (
	"context"
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
)

func (c *client) post[Request, Response any](ctx context.Context, endpoint string, request Request) (Response, error) {
	var empty Response
	body, err := utils.FromObjectToStringOrByteArray[Request, []byte](request)
	if err != nil {
		return empty, fmt.Errorf("encode externalFacingServer request: %w", err)
	}
	result, err := c.resty.R().SetContext(ctx).SetBody(body).Post(endpoint)
	if err != nil {
		return empty, fmt.Errorf("call externalFacingServer, is it running?: %w", err)
	}
	if !result.IsStatusSuccess() {
		if failure, err := utils.FromStringOrByteArrayToObject[errorResponse](result.Bytes()); err == nil && failure.Error != "" {
			return empty, fmt.Errorf("externalFacingServer: %s", failure.Error)
		}
		return empty, fmt.Errorf("externalFacingServer answered %s with status %d", endpoint, result.StatusCode())
	}
	response, err := utils.FromStringOrByteArrayToObject[Response](result.Bytes())
	if err != nil {
		return empty, fmt.Errorf("decode externalFacingServer response: %w", err)
	}
	return response, nil
}
