package repository

type Funnel struct {
	ID    string       `json:"id"`
	Name  string       `json:"name"`
	Scope string       `json:"scope"`
	Steps []FunnelStep `json:"steps"`
}

type FunnelStep struct {
	Tool   string `json:"tool,omitempty"`
	Target string `json:"target,omitempty"`
	Type   string `json:"type,omitempty"`
	Result string `json:"result,omitempty"`
}
