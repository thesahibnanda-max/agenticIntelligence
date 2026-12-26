package service

import (
	"fmt"
	"slices"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

func TestPublishedEventsAreReadByID(t *testing.T) {
	s := newTestServer(t)
	s.saveMapping(`{"s":{"project_name":"shop"}}`)
	first, second, unpublished := s.call("s", "one", ""), s.call("s", "two", ""), s.call("other", "three", "")
	if _, err := s.SessionEndHook(t.Context(), dto.SessionEndHookRequest{SessionID: "s"}); err != nil {
		t.Fatal(err)
	}

	rows, err := s.database.Query("SELECT payload FROM _honker_stream WHERE topic = 'agent_session_hook' ORDER BY offset")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	payloads := []string{}
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			t.Fatal(err)
		}
		payloads = append(payloads, payload)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if want := []string{fmt.Sprintf(`{"event_id":%q}`, first), fmt.Sprintf(`{"event_id":%q}`, second)}; !slices.Equal(payloads, want) {
		t.Errorf("the queue has %q, want %q", payloads, want)
	}

	response, err := s.GetEventsByIDs(t.Context(), dto.GetEventsByIDsRequest{EventIDs: []string{second, " " + first, unpublished, "unknown", first}})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Events) != 2 || response.Events[0].ID != first || response.Events[1].ID != second {
		t.Fatalf("got %+v", response.Events)
	}
	if event := response.Events[0]; event.Output != "x" || event.Input["file_path"] != "/work/one" || event.ProjectID == nil || event.Status != "PUBLISHED" {
		t.Errorf("got %+v", event)
	}
	response, err = s.GetEventsByIDs(t.Context(), dto.GetEventsByIDsRequest{EventIDs: []string{first}, WithoutOutput: true})
	if err != nil || len(response.Events) != 1 || response.Events[0].Output != nil || response.Events[0].Input["file_path"] != "/work/one" {
		t.Errorf("without output got %+v and %v", response.Events, err)
	}
	for _, size := range []int{0, 101} {
		if _, err := s.GetEventsByIDs(t.Context(), dto.GetEventsByIDsRequest{EventIDs: make([]string, size)}); err == nil {
			t.Errorf("%d ids must be refused", size)
		}
	}
}

func TestPublishedEventKeepsTheShapeOfTheQueue(t *testing.T) {
	s := newTestServer(t)
	s.saveMapping(`{"s":{"project_name":"shop"}}`)
	id := s.call("s", "one", "")
	if _, err := s.SessionEndHook(t.Context(), dto.SessionEndHookRequest{SessionID: "s"}); err != nil {
		t.Fatal(err)
	}
	saved, err := s.Service.(*service).repository.GetEventByID(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	response, err := s.GetEventsByIDs(t.Context(), dto.GetEventsByIDsRequest{EventIDs: []string{id}})
	if err != nil || len(response.Events) != 1 {
		t.Fatalf("got %+v and %v", response.Events, err)
	}
	before, err := utils.FromObjectToStringOrByteArray[any, string](saved)
	if err != nil {
		t.Fatal(err)
	}
	after, err := utils.FromObjectToStringOrByteArray[any, string](response.Events[0])
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Errorf("got  %s\nwant %s", after, before)
	}
}
