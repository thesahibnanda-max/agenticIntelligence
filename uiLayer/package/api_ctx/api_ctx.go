package apiCtx

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/utils"
)

//go:embed api_ctx.json
var apiCtx string

type Context interface {
	Port() uint
	ExternalFacingServerURL() string
	RefreshMs() uint
	Endpoints() map[string]string
	IsForwarded(endpoint string) bool
}

type apiInformation struct {
	Port                    uint              `json:"port"`
	ExternalFacingServerURL string            `json:"external_facing_server_url"`
	RefreshMs               uint              `json:"refresh_ms"`
	Endpoints               map[string]string `json:"endpoints"`
}

type apiContext struct {
	information apiInformation
	forwarded   []string
}

func NewContext() (Context, error) {
	information, err := utils.FromStringOrByteArrayToObject[apiInformation](apiCtx)
	if err != nil {
		return nil, fmt.Errorf("decode api context: %w", err)
	}
	if information.Port == 0 || information.Port > math.MaxUint16 {
		return nil, fmt.Errorf("invalid ui port %d", information.Port)
	}
	if !strings.HasPrefix(information.ExternalFacingServerURL, "http://127.0.0.1:") || strings.HasSuffix(information.ExternalFacingServerURL, "/") {
		return nil, fmt.Errorf("invalid externalFacingServer url %q", information.ExternalFacingServerURL)
	}
	if information.RefreshMs == 0 {
		return nil, fmt.Errorf("refresh_ms cannot be 0")
	}
	forwarded := slices.Sorted(maps.Values(information.Endpoints))
	for i, endpoint := range forwarded {
		if !strings.HasPrefix(endpoint, "/") || strings.HasPrefix(endpoint, "/hooks/") || (i > 0 && forwarded[i-1] == endpoint) {
			return nil, fmt.Errorf("endpoint %q must start with /, be unique and not be a hook", endpoint)
		}
	}
	return &apiContext{information: information, forwarded: forwarded}, nil
}

func (c *apiContext) Port() uint {
	return c.information.Port
}

func (c *apiContext) ExternalFacingServerURL() string {
	return c.information.ExternalFacingServerURL
}

func (c *apiContext) RefreshMs() uint {
	return c.information.RefreshMs
}

func (c *apiContext) Endpoints() map[string]string {
	return maps.Clone(c.information.Endpoints)
}

func (c *apiContext) IsForwarded(endpoint string) bool {
	_, isForwarded := slices.BinarySearch(c.forwarded, endpoint)
	return isForwarded
}
