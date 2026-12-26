package dto

type GetProjectsRequest struct{}

type GetProjectsResponse struct {
	Projects []ProjectResponse `json:"projects"`
}

type GetLatestEventsRequest struct {
	ProjectID    string `json:"project_id,omitempty"`
	OnlyUnscored bool   `json:"only_unscored,omitempty"`
	Limit        uint   `json:"limit,omitempty"`
}

type GetLatestEventsResponse struct {
	Events []LatestEvent `json:"events"`
}

type LatestEvent struct {
	EventSummary
	SessionID   string  `json:"session_id"`
	ProjectID   *string `json:"project_id"`
	TimeTakenMs *uint64 `json:"time_taken_ms"`
	Model       string  `json:"model,omitempty"`
}

type GetPredictionsRequest struct {
	ProjectID string `json:"project_id"`
	SessionID string `json:"session_id,omitempty"`
}

type GetPredictionsResponse struct {
	Remarks                 string                 `json:"remarks"`
	CurrentStatus           map[string]interface{} `json:"current_status"`
	NeededForInferenceReady map[string]interface{} `json:"needed_for_inference_ready"`
	Prediction              map[string]interface{} `json:"prediction,omitempty"`
}
