package rules

type Finding struct {
	Rule           string   `json:"rule"`
	ProjectID      string   `json:"project_id"`
	Subject        string   `json:"subject"`
	Message        string   `json:"message"`
	Suggestion     string   `json:"suggestion"`
	WastedMs       uint64   `json:"wasted_ms"`
	EventIDs       []string `json:"event_ids"`
	WastedEventIDs []string `json:"wasted_event_ids"`
	Models         []string `json:"models"`
}
