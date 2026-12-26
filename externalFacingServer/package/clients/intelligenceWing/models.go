package intelligenceWingClient

type GetPredictionsRequest struct {
	ProjectID string `json:"project_id"`
	SessionID string `json:"session_id,omitempty"`
}

type GetPredictionsResponse struct {
	Remarks string         `json:"remarks"`
	Data    PredictionData `json:"data"`
}

type PredictionData struct {
	CurrentStatus           map[string]interface{} `json:"current_status"`
	NeededForInferenceReady map[string]interface{} `json:"needed_for_inference_ready"`
	Prediction              map[string]interface{} `json:"prediction,omitempty"`
}

type errorResponse struct {
	Error string `json:"error"`
}
