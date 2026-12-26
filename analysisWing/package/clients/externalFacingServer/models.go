package externalFacingServerClient

import "encoding/json"

type GetEventsByIDsRequest struct {
	EventIDs []string `json:"event_ids"`
}

type GetEventsByIDsResponse struct {
	Events []json.RawMessage `json:"events"`
}

type errorResponse struct {
	Error string `json:"error"`
}
