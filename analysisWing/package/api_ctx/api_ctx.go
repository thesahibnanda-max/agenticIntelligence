package apiCtx

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
)

//go:embed api_ctx.json
var apiCtx string

type Context interface {
	Port() uint
	AllowedOrigin() string
	GetSessionsCurl() CurlInformation
	GetSessionByIDCurl() CurlInformation
	GetSessionFactsCurl() CurlInformation
	GetFindingsCurl() CurlInformation
	DismissFindingCurl() CurlInformation
	GetModelsCurl() CurlInformation
	CompareModelsCurl() CurlInformation
	SearchFindingsCurl() CurlInformation
	SearchSessionsCurl() CurlInformation
	SearchCallsCurl() CurlInformation
	GetFacetsCurl() CurlInformation
	GetSummaryCurl() CurlInformation
	GetSeriesCurl() CurlInformation
	GetDurationsCurl() CurlInformation
	GetHeatmapCurl() CurlInformation
	GetToolsCurl() CurlInformation
	ComputeFunnelCurl() CurlInformation
	GetFlowCurl() CurlInformation
}

type CurlInformation struct {
	Endpoint        string       `json:"endpoint"`
	SampleCurl      string       `json:"sample_curl"`
	SampleResponses map[uint]any `json:"sample_responses"`
	Description     string       `json:"description"`
}

type apiInformation struct {
	Port                uint            `json:"port"`
	AllowedOrigin       string          `json:"allowed_origin"`
	GetSessionsCurl     CurlInformation `json:"get_sessions_curl"`
	GetSessionByIDCurl  CurlInformation `json:"get_session_by_id_curl"`
	GetSessionFactsCurl CurlInformation `json:"get_session_facts_curl"`
	GetFindingsCurl     CurlInformation `json:"get_findings_curl"`
	DismissFindingCurl  CurlInformation `json:"dismiss_finding_curl"`
	GetModelsCurl       CurlInformation `json:"get_models_curl"`
	CompareModelsCurl   CurlInformation `json:"compare_models_curl"`
	SearchFindingsCurl  CurlInformation `json:"search_findings_curl"`
	SearchSessionsCurl  CurlInformation `json:"search_sessions_curl"`
	SearchCallsCurl     CurlInformation `json:"search_calls_curl"`
	GetFacetsCurl       CurlInformation `json:"get_facets_curl"`
	GetSummaryCurl      CurlInformation `json:"get_summary_curl"`
	GetSeriesCurl       CurlInformation `json:"get_series_curl"`
	GetDurationsCurl    CurlInformation `json:"get_durations_curl"`
	GetHeatmapCurl      CurlInformation `json:"get_heatmap_curl"`
	GetToolsCurl        CurlInformation `json:"get_tools_curl"`
	ComputeFunnelCurl   CurlInformation `json:"compute_funnel_curl"`
	GetFlowCurl         CurlInformation `json:"get_flow_curl"`
}

type apiContext struct {
	information apiInformation
}

func NewContext() (Context, error) {
	information, err := utils.FromStringOrByteArrayToObject[apiInformation](apiCtx)
	if err != nil {
		return nil, fmt.Errorf("decode api context: %w", err)
	}
	if information.Port == 0 || information.Port > math.MaxUint16 {
		return nil, fmt.Errorf("invalid api port %d", information.Port)
	}
	if !strings.HasPrefix(information.AllowedOrigin, "http://") || strings.HasSuffix(information.AllowedOrigin, "/") {
		return nil, fmt.Errorf("invalid allowed origin %q", information.AllowedOrigin)
	}

	usedEndpoints := map[string]bool{}
	for _, curl := range []*CurlInformation{
		&information.GetSessionsCurl,
		&information.GetSessionByIDCurl,
		&information.GetSessionFactsCurl,
		&information.GetFindingsCurl,
		&information.DismissFindingCurl,
		&information.GetModelsCurl,
		&information.CompareModelsCurl,
		&information.SearchFindingsCurl,
		&information.SearchSessionsCurl,
		&information.SearchCallsCurl,
		&information.GetFacetsCurl,
		&information.GetSummaryCurl,
		&information.GetSeriesCurl,
		&information.GetDurationsCurl,
		&information.GetHeatmapCurl,
		&information.GetToolsCurl,
		&information.ComputeFunnelCurl,
		&information.GetFlowCurl,
	} {
		if !strings.HasPrefix(curl.Endpoint, "/") || usedEndpoints[curl.Endpoint] {
			return nil, fmt.Errorf("api endpoint %q must start with / and be unique", curl.Endpoint)
		}
		usedEndpoints[curl.Endpoint] = true

		content, err := utils.FromObjectToStringOrByteArray[CurlInformation, string](*curl)
		if err != nil {
			return nil, fmt.Errorf("encode api endpoint %q: %w", curl.Endpoint, err)
		}
		content = utils.ReplaceAllPatterns(content, "{{port}}", strconv.FormatUint(uint64(information.Port), 10))
		content = utils.ReplaceAllPatterns(content, "{{endpoint}}", curl.Endpoint)
		content = utils.ReplaceAllPatterns(content, "{{allowed_origin}}", information.AllowedOrigin)
		*curl, err = utils.FromStringOrByteArrayToObject[CurlInformation](content)
		if err != nil {
			return nil, fmt.Errorf("decode api endpoint %q: %w", curl.Endpoint, err)
		}
	}
	return &apiContext{information: information}, nil
}

func (c *apiContext) Port() uint {
	return c.information.Port
}

func (c *apiContext) AllowedOrigin() string {
	return c.information.AllowedOrigin
}

func (c *apiContext) GetSessionsCurl() CurlInformation {
	return c.information.GetSessionsCurl
}

func (c *apiContext) GetSessionByIDCurl() CurlInformation {
	return c.information.GetSessionByIDCurl
}

func (c *apiContext) GetSessionFactsCurl() CurlInformation {
	return c.information.GetSessionFactsCurl
}

func (c *apiContext) GetFindingsCurl() CurlInformation {
	return c.information.GetFindingsCurl
}

func (c *apiContext) DismissFindingCurl() CurlInformation {
	return c.information.DismissFindingCurl
}

func (c *apiContext) GetModelsCurl() CurlInformation {
	return c.information.GetModelsCurl
}

func (c *apiContext) CompareModelsCurl() CurlInformation {
	return c.information.CompareModelsCurl
}

func (c *apiContext) SearchCallsCurl() CurlInformation {
	return c.information.SearchCallsCurl
}

func (c *apiContext) GetFacetsCurl() CurlInformation {
	return c.information.GetFacetsCurl
}

func (c *apiContext) GetSummaryCurl() CurlInformation {
	return c.information.GetSummaryCurl
}

func (c *apiContext) GetSeriesCurl() CurlInformation {
	return c.information.GetSeriesCurl
}

func (c *apiContext) GetDurationsCurl() CurlInformation {
	return c.information.GetDurationsCurl
}

func (c *apiContext) GetHeatmapCurl() CurlInformation {
	return c.information.GetHeatmapCurl
}

func (c *apiContext) GetToolsCurl() CurlInformation {
	return c.information.GetToolsCurl
}

func (c *apiContext) ComputeFunnelCurl() CurlInformation {
	return c.information.ComputeFunnelCurl
}

func (c *apiContext) GetFlowCurl() CurlInformation {
	return c.information.GetFlowCurl
}

func (c *apiContext) SearchSessionsCurl() CurlInformation {
	return c.information.SearchSessionsCurl
}

func (c *apiContext) SearchFindingsCurl() CurlInformation {
	return c.information.SearchFindingsCurl
}
