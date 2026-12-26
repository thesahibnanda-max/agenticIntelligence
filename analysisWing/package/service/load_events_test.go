package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/clients/externalFacingServer"
)

type fakeClient struct {
	events map[string]string
	err    error
	asked  [][]string
}

func (c *fakeClient) GetEventsByIDs(_ context.Context, request externalFacingServerClient.GetEventsByIDsRequest) (externalFacingServerClient.GetEventsByIDsResponse, error) {
	c.asked = append(c.asked, request.EventIDs)
	response := externalFacingServerClient.GetEventsByIDsResponse{}
	for id, event := range c.events {
		for _, asked := range request.EventIDs {
			if asked == id {
				response.Events = append(response.Events, json.RawMessage(event))
			}
		}
	}
	return response, c.err
}

func (c *fakeClient) Close() error { return nil }

func TestLoadEvents(t *testing.T) {
	t.Parallel()
	client := &fakeClient{events: map[string]string{"a": `{"id":"a","x":1.50}`, "b": `{"id":"b"}`}}
	s := &service{client: client}
	loaded, err := s.LoadEvents(t.Context(), [][]byte{[]byte(`{"event_id":"b"}`), []byte(`broken`), []byte(`{"event_id":" a "}`), []byte(`{"event_id":"missing"}`), []byte(`{"event_id":"b"}`), []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(loaded))
	for _, message := range loaded {
		got = append(got, string(message))
	}
	want := []string{`{"id":"b"}`, `broken`, `{"id":"a","x":1.50}`, `{"event_id":"missing"}`, `{"id":"b"}`, `{}`}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
	if len(client.asked) != 1 || strings.Join(client.asked[0], ",") != "b,a,missing" {
		t.Errorf("asked for %v", client.asked)
	}

	client.asked = nil
	if _, err := s.LoadEvents(t.Context(), [][]byte{[]byte(`broken`)}); err != nil || len(client.asked) != 0 {
		t.Errorf("got %v after asking for %v", err, client.asked)
	}
	client.err = fmt.Errorf("not running")
	if _, err := s.LoadEvents(t.Context(), [][]byte{[]byte(`{"event_id":"a"}`)}); err == nil {
		t.Error("an unreachable server must be an error, so the events are tried again")
	}
}

func TestMissingEventIsRejected(t *testing.T) {
	t.Parallel()
	s, recorder := newTestService(t)
	if err := s.HandleEvent(t.Context(), []byte(`{"event_id":"missing"}`)); err != nil || len(recorder.rejected) != 1 {
		t.Errorf("got %v and %d rejected events", err, len(recorder.rejected))
	}
}
