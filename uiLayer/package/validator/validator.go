package validator

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/dto"
)

const (
	maxNameLength  = 80
	maxFieldLength = 500
	minSteps       = 2
	maxSteps       = 8
)

func ValidateSaveFunnelRequest(r dto.SaveFunnelRequest) error {
	if r.Funnel.Name == "" || utf8.RuneCountInString(r.Funnel.Name) > maxNameLength {
		return newValidationError("name must have between 1 and %d characters", maxNameLength)
	}
	if !slices.Contains([]string{"TASK", "SESSION"}, r.Funnel.Scope) {
		return newValidationError("scope %q is not known", r.Funnel.Scope)
	}
	if len(r.Funnel.Steps) < minSteps || len(r.Funnel.Steps) > maxSteps {
		return newValidationError("a funnel needs between %d and %d steps, got %d", minSteps, maxSteps, len(r.Funnel.Steps))
	}
	for i, step := range r.Funnel.Steps {
		if step == (dto.FunnelStep{}) {
			return newValidationError("step %d is empty", i+1)
		}
		if max(len(step.Tool), len(step.Target), len(step.Type), len(step.Result)) > maxFieldLength {
			return newValidationError("step %d is too long", i+1)
		}
	}
	return nil
}

func ValidateRemoveFunnelRequest(r dto.RemoveFunnelRequest) error {
	if r.ID == "" {
		return newValidationError("id cannot be empty")
	}
	return nil
}

func newValidationError(format string, arguments ...any) error {
	return validationError{message: fmt.Sprintf(format, arguments...)}
}
