package apiCtx

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

//go:embed api_ctx.json
var apiCtx string

type Context interface {
	Port() uint
	StartSessionCurl() CurlInformation
	UserPromptCurl() CurlInformation
	PreToolUseCurl() CurlInformation
	PostToolUseCurl() CurlInformation
	StopCurl() CurlInformation
	SubagentStopCurl() CurlInformation
	SessionEndCurl() CurlInformation
	ModelUsageCurl() CurlInformation
	GetEventByIDCurl() CurlInformation
	GetEventsByIDsCurl() CurlInformation
	GetEventsBySessionIDCurl() CurlInformation
	GetAnalysisSessionsCurl() CurlInformation
	GetAnalysisSessionByIDCurl() CurlInformation
	GetAnalysisSessionFactsCurl() CurlInformation
	GetAnalysisFindingsCurl() CurlInformation
	DismissAnalysisFindingCurl() CurlInformation
	GetAnalysisModelsCurl() CurlInformation
	CompareAnalysisModelsCurl() CurlInformation
	GetProjectsCurl() CurlInformation
	GetLatestEventsCurl() CurlInformation
	GetPredictionsCurl() CurlInformation
	SearchAnalysisFindingsCurl() CurlInformation
	SearchAnalysisSessionsCurl() CurlInformation
	SearchAnalysisCallsCurl() CurlInformation
	GetAnalysisFacetsCurl() CurlInformation
	GetAnalysisSummaryCurl() CurlInformation
	GetAnalysisSeriesCurl() CurlInformation
	GetAnalysisDurationsCurl() CurlInformation
	GetAnalysisHeatmapCurl() CurlInformation
	GetAnalysisToolsCurl() CurlInformation
	ComputeAnalysisFunnelCurl() CurlInformation
	GetAnalysisFlowCurl() CurlInformation
	IsInternalCall(input map[string]interface{}) bool
}

type CurlInformation struct {
	Endpoint        string       `json:"endpoint"`
	SampleCurl      string       `json:"sample_curl"`
	SampleResponses map[uint]any `json:"sample_responses"`
	Description     string       `json:"description"`
}

type apiInformation struct {
	Port                        uint            `json:"port"`
	StartSessionCurl            CurlInformation `json:"start_session_curl"`
	UserPromptCurl              CurlInformation `json:"user_prompt_curl"`
	PreToolUseCurl              CurlInformation `json:"pre_tool_use_curl"`
	PostToolUseCurl             CurlInformation `json:"post_tool_use_curl"`
	StopCurl                    CurlInformation `json:"stop_curl"`
	SubagentStopCurl            CurlInformation `json:"subagent_stop_curl"`
	SessionEndCurl              CurlInformation `json:"session_end_curl"`
	ModelUsageCurl              CurlInformation `json:"model_usage_curl"`
	GetEventByIDCurl            CurlInformation `json:"get_event_by_id_curl"`
	GetEventsByIDsCurl          CurlInformation `json:"get_events_by_ids_curl"`
	GetEventsBySessionIDCurl    CurlInformation `json:"get_events_by_session_id_curl"`
	GetAnalysisSessionsCurl     CurlInformation `json:"get_analysis_sessions_curl"`
	GetAnalysisSessionByIDCurl  CurlInformation `json:"get_analysis_session_by_id_curl"`
	GetAnalysisSessionFactsCurl CurlInformation `json:"get_analysis_session_facts_curl"`
	GetAnalysisFindingsCurl     CurlInformation `json:"get_analysis_findings_curl"`
	DismissAnalysisFindingCurl  CurlInformation `json:"dismiss_analysis_finding_curl"`
	GetAnalysisModelsCurl       CurlInformation `json:"get_analysis_models_curl"`
	CompareAnalysisModelsCurl   CurlInformation `json:"compare_analysis_models_curl"`
	GetProjectsCurl             CurlInformation `json:"get_projects_curl"`
	GetLatestEventsCurl         CurlInformation `json:"get_latest_events_curl"`
	GetPredictionsCurl          CurlInformation `json:"get_predictions_curl"`
	SearchAnalysisFindingsCurl  CurlInformation `json:"search_analysis_findings_curl"`
	SearchAnalysisSessionsCurl  CurlInformation `json:"search_analysis_sessions_curl"`
	SearchAnalysisCallsCurl     CurlInformation `json:"search_analysis_calls_curl"`
	GetAnalysisFacetsCurl       CurlInformation `json:"get_analysis_facets_curl"`
	GetAnalysisSummaryCurl      CurlInformation `json:"get_analysis_summary_curl"`
	GetAnalysisSeriesCurl       CurlInformation `json:"get_analysis_series_curl"`
	GetAnalysisDurationsCurl    CurlInformation `json:"get_analysis_durations_curl"`
	GetAnalysisHeatmapCurl      CurlInformation `json:"get_analysis_heatmap_curl"`
	GetAnalysisToolsCurl        CurlInformation `json:"get_analysis_tools_curl"`
	ComputeAnalysisFunnelCurl   CurlInformation `json:"compute_analysis_funnel_curl"`
	GetAnalysisFlowCurl         CurlInformation `json:"get_analysis_flow_curl"`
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

	usedEndpoints := map[string]bool{}
	for _, curl := range []*CurlInformation{
		&information.StartSessionCurl,
		&information.UserPromptCurl,
		&information.PreToolUseCurl,
		&information.PostToolUseCurl,
		&information.StopCurl,
		&information.SubagentStopCurl,
		&information.SessionEndCurl,
		&information.ModelUsageCurl,
		&information.GetEventByIDCurl,
		&information.GetEventsByIDsCurl,
		&information.GetEventsBySessionIDCurl,
		&information.GetAnalysisSessionsCurl,
		&information.GetAnalysisSessionByIDCurl,
		&information.GetAnalysisSessionFactsCurl,
		&information.GetAnalysisFindingsCurl,
		&information.DismissAnalysisFindingCurl,
		&information.GetAnalysisModelsCurl,
		&information.CompareAnalysisModelsCurl,
		&information.GetProjectsCurl,
		&information.GetLatestEventsCurl,
		&information.GetPredictionsCurl,
		&information.SearchAnalysisFindingsCurl,
		&information.SearchAnalysisSessionsCurl,
		&information.SearchAnalysisCallsCurl,
		&information.GetAnalysisFacetsCurl,
		&information.GetAnalysisSummaryCurl,
		&information.GetAnalysisSeriesCurl,
		&information.GetAnalysisDurationsCurl,
		&information.GetAnalysisHeatmapCurl,
		&information.GetAnalysisToolsCurl,
		&information.ComputeAnalysisFunnelCurl,
		&information.GetAnalysisFlowCurl,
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

func (c *apiContext) StartSessionCurl() CurlInformation {
	return c.information.StartSessionCurl
}

func (c *apiContext) UserPromptCurl() CurlInformation {
	return c.information.UserPromptCurl
}

func (c *apiContext) PreToolUseCurl() CurlInformation {
	return c.information.PreToolUseCurl
}

func (c *apiContext) PostToolUseCurl() CurlInformation {
	return c.information.PostToolUseCurl
}

func (c *apiContext) StopCurl() CurlInformation {
	return c.information.StopCurl
}

func (c *apiContext) SubagentStopCurl() CurlInformation {
	return c.information.SubagentStopCurl
}

func (c *apiContext) SessionEndCurl() CurlInformation {
	return c.information.SessionEndCurl
}

func (c *apiContext) ModelUsageCurl() CurlInformation {
	return c.information.ModelUsageCurl
}

func (c *apiContext) GetEventByIDCurl() CurlInformation {
	return c.information.GetEventByIDCurl
}

func (c *apiContext) GetEventsByIDsCurl() CurlInformation {
	return c.information.GetEventsByIDsCurl
}

func (c *apiContext) GetEventsBySessionIDCurl() CurlInformation {
	return c.information.GetEventsBySessionIDCurl
}

func (c *apiContext) GetAnalysisSessionsCurl() CurlInformation {
	return c.information.GetAnalysisSessionsCurl
}

func (c *apiContext) GetAnalysisSessionByIDCurl() CurlInformation {
	return c.information.GetAnalysisSessionByIDCurl
}

func (c *apiContext) GetAnalysisSessionFactsCurl() CurlInformation {
	return c.information.GetAnalysisSessionFactsCurl
}

func (c *apiContext) GetAnalysisFindingsCurl() CurlInformation {
	return c.information.GetAnalysisFindingsCurl
}

func (c *apiContext) DismissAnalysisFindingCurl() CurlInformation {
	return c.information.DismissAnalysisFindingCurl
}

func (c *apiContext) GetAnalysisModelsCurl() CurlInformation {
	return c.information.GetAnalysisModelsCurl
}

func (c *apiContext) CompareAnalysisModelsCurl() CurlInformation {
	return c.information.CompareAnalysisModelsCurl
}

func (c *apiContext) IsInternalCall(input map[string]interface{}) bool {
	for _, field := range []string{"command", "url"} {
		value, _ := input[field].(string)
		for _, host := range []string{"127.0.0.1", "localhost"} {
			if strings.Contains(value, fmt.Sprintf("%s:%d/", host, c.information.Port)) {
				return true
			}
		}
	}
	return false
}
