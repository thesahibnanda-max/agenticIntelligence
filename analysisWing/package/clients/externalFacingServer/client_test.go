package externalFacingServerClient

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/api_ctx"
)

type testContext struct {
	apiCtx.Context
	origin string
}

func (c testContext) AllowedOrigin() string { return c.origin }

func TestGetEventsByIDs(t *testing.T) {
	t.Parallel()
	status, answer := http.StatusOK, `{"events":[{"id":"a","output":{"b":1,"a":"<x>"}}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/events/get-by-ids" || string(body) != `{"event_ids":["a"]}` {
			t.Errorf("got %s with %s", r.URL.Path, body)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	c := NewExternalFacingServerClient(testContext{origin: server.URL})
	defer func() { _ = c.Close() }()

	response, err := c.GetEventsByIDs(t.Context(), GetEventsByIDsRequest{EventIDs: []string{"a"}})
	if err != nil || len(response.Events) != 1 || string(response.Events[0]) != `{"id":"a","output":{"b":1,"a":"<x>"}}` {
		t.Errorf("got %s and %v", response.Events, err)
	}
	status, answer = http.StatusInternalServerError, `{"error":"database is locked"}`
	if _, err := c.GetEventsByIDs(t.Context(), GetEventsByIDsRequest{EventIDs: []string{"a"}}); err == nil || !strings.Contains(err.Error(), "database is locked") {
		t.Errorf("got %v", err)
	}
	server.Close()
	if _, err := c.GetEventsByIDs(t.Context(), GetEventsByIDsRequest{EventIDs: []string{"a"}}); err == nil {
		t.Error("a stopped server must be an error")
	}
}
