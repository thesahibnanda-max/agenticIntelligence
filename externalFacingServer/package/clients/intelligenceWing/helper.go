package intelligenceWingClient

import (
	"context"
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

func (c *client) post[Request, Response any](ctx context.Context, endpoint string, request Request) (Response, error) {
	var empty Response
	body, err := utils.FromObjectToStringOrByteArray[Request, []byte](request)
	if err != nil {
		return empty, fmt.Errorf("encode intelligenceWing request: %w", err)
	}
	result, err := c.resty.R().SetContext(ctx).SetBody(body).Post(endpoint)
	if err != nil {
		return empty, fmt.Errorf("call intelligenceWing, is it running?: %w", err)
	}
	if !result.IsStatusSuccess() {
		message := fmt.Sprintf("intelligenceWing answered %s with status %d", endpoint, result.StatusCode())
		if failure, err := utils.FromStringOrByteArrayToObject[errorResponse](result.Bytes()); err == nil && failure.Error != "" {
			message = "intelligenceWing: " + failure.Error
		}
		return empty, fmt.Errorf("%s", message)
	}
	response, err := utils.FromStringOrByteArrayToObject[Response](result.Bytes())
	if err != nil {
		return empty, fmt.Errorf("decode intelligenceWing response: %w", err)
	}
	return response, nil
}
