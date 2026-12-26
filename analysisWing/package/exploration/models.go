package exploration

import "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"

type Call struct {
	EventID      string `json:"event_id"`
	SessionID    string `json:"session_id"`
	TurnID       string `json:"turn_id"`
	AgentID      string `json:"agent_id"`
	ProjectID    string `json:"project_id"`
	Tool         string `json:"tool"`
	Type         string `json:"type"`
	Target       string `json:"target"`
	Model        string `json:"model"`
	StartedAtUs  int64  `json:"started_at_us"`
	IsSuccessful *bool  `json:"is_successful"`
}

type FunnelStep struct {
	Tool   string           `json:"tool"`
	Target string           `json:"target"`
	Type   string           `json:"type"`
	Result enums.CallResult `json:"result"`
}

type FunnelParams struct {
	Calls []Call            `json:"calls"`
	Steps []FunnelStep      `json:"steps"`
	Scope enums.FunnelScope `json:"scope"`
}

type Example struct {
	SessionID   string `json:"session_id"`
	TurnID      string `json:"turn_id"`
	AgentID     string `json:"agent_id"`
	ProjectID   string `json:"project_id"`
	EventID     string `json:"event_id"`
	StartedAtUs int64  `json:"started_at_us"`
}

type FunnelStepResult struct {
	Reached              uint64    `json:"reached"`
	Stopped              uint64    `json:"stopped"`
	MedianMsFromPrevious *uint64   `json:"median_ms_from_previous"`
	P90MsFromPrevious    *uint64   `json:"p90_ms_from_previous"`
	StoppedExamples      []Example `json:"stopped_examples"`
}

type FunnelGroup struct {
	Model   string   `json:"model"`
	Reached []uint64 `json:"reached"`
}

type FunnelResult struct {
	Considered       uint64             `json:"considered"`
	Steps            []FunnelStepResult `json:"steps"`
	FinishedExamples []Example          `json:"finished_examples"`
	Models           []FunnelGroup      `json:"models"`
}

type FlowParams struct {
	Calls       []Call `json:"calls"`
	StartCall   string `json:"start_call"`
	Depth       int    `json:"depth"`
	KeepRepeats bool   `json:"keep_repeats"`
}

type FlowNode struct {
	Step  int    `json:"step"`
	Name  string `json:"name"`
	Tasks uint64 `json:"tasks"`
}

type FlowLink struct {
	Step     int       `json:"step"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Tasks    uint64    `json:"tasks"`
	Examples []Example `json:"examples"`
}

type FlowResult struct {
	Tasks uint64     `json:"tasks"`
	Nodes []FlowNode `json:"nodes"`
	Links []FlowLink `json:"links"`
}
