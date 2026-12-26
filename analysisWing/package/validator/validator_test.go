package validator

import (
	"errors"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

func newEvent(change func(event *dto.Event)) dto.Event {
	event := dto.Event{ID: "e", SessionID: "s", ProjectID: "p", Type: enums.CLICallType, StartedAt: "2026-12-26T10:00:05.1Z"}
	change(&event)
	return event
}

func TestValidateEvent(t *testing.T) {
	t.Parallel()
	hundred, tooUseful, tooLong := uint(100), uint(101), uint64(1<<63)
	for name, change := range map[string]func(event *dto.Event){
		"minimal":           func(event *dto.Event) {},
		"new type":          func(event *dto.Event) { event.Type = "SOMETHING_NEW" },
		"most useful":       func(event *dto.Event) { event.UsefulnessPercentage = &hundred },
		"another time zone": func(event *dto.Event) { event.StartedAt = "2026-12-26T15:30:05+05:30" },
	} {
		if err := ValidateEvent(newEvent(change)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, change := range map[string]func(event *dto.Event){
		"id":         func(event *dto.Event) { event.ID = " " },
		"session":    func(event *dto.Event) { event.SessionID = "" },
		"project":    func(event *dto.Event) { event.ProjectID = "" },
		"type":       func(event *dto.Event) { event.Type = "" },
		"no start":   func(event *dto.Event) { event.StartedAt = "" },
		"bad start":  func(event *dto.Event) { event.StartedAt = "yesterday" },
		"zero start": func(event *dto.Event) { event.StartedAt = "0001-01-01T00:00:00Z" },
		"time taken": func(event *dto.Event) { event.TimeTakenMs = &tooLong },
		"usefulness": func(event *dto.Event) { event.UsefulnessPercentage = &tooUseful },
	} {
		if err := ValidateEvent(newEvent(change)); !IsValidationError(err) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if IsValidationError(nil) || IsValidationError(errors.New("other")) {
		t.Error("only validation errors should count")
	}
}
