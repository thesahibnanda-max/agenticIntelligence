package dto

type GetConfigRequest struct{}

type GetConfigResponse struct {
	RefreshMs uint              `json:"refresh_ms"`
	Endpoints map[string]string `json:"endpoints"`
}

type GetFunnelsRequest struct{}

type GetFunnelsResponse struct {
	Funnels []Funnel `json:"funnels"`
}

type SaveFunnelRequest struct {
	Funnel Funnel `json:"funnel"`
}

type SaveFunnelResponse struct {
	Funnel Funnel `json:"funnel"`
}

type RemoveFunnelRequest struct {
	ID string `json:"id"`
}

type RemoveFunnelResponse struct {
	Removed bool `json:"removed"`
}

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
