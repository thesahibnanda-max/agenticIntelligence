package validator

import (
	"math"
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
)

const (
	maxTimeTakenMs = uint64(365 * 24 * time.Hour / time.Millisecond)
	maxLimit       = 100
	maxOffset      = math.MaxInt32
	maxTokens      = math.MaxInt32

	maxSearchLength = 200
	maxBuckets      = 500
	minFunnelSteps  = 2
	maxFunnelSteps  = 8
	minFlowDepth    = 2
	maxFlowDepth    = 8
)

func ValidateEvent(event dto.Event) error {
	if err := validateRequired("id", event.ID); err != nil {
		return err
	}
	if err := validateRequired("session_id", event.SessionID); err != nil {
		return err
	}
	if err := validateRequired("project_id", event.ProjectID); err != nil {
		return err
	}
	if err := validateRequired("type", string(event.Type)); err != nil {
		return err
	}
	startedAt, err := utils.TimestampToMicroseconds(event.StartedAt)
	if err != nil {
		return newValidationError("started_at must be an RFC 3339 timestamp")
	}
	if startedAt <= 0 {
		return newValidationError("started_at must be after 1970")
	}
	if event.TimeTakenMs != nil && *event.TimeTakenMs > maxTimeTakenMs {
		return newValidationError("time_taken_ms must be at most %d, got %d", maxTimeTakenMs, *event.TimeTakenMs)
	}
	if event.UsefulnessPercentage != nil && *event.UsefulnessPercentage > 100 {
		return newValidationError("usefulness_percentage must be between 0 and 100, got %d", *event.UsefulnessPercentage)
	}
	if max(event.InputTokens, event.OutputTokens, event.CacheReadTokens, event.CacheWriteTokens) > maxTokens {
		return newValidationError("token counts must be at most %d", maxTokens)
	}
	return nil
}

func ValidateGetSessionsRequest(r dto.GetSessionsRequest) error {
	return validatePage(r.Offset, r.Limit)
}

func ValidateGetSessionByIDRequest(r dto.GetSessionByIDRequest) error {
	return validateRequired("session_id", r.SessionID)
}

func ValidateGetSessionFactsRequest(r dto.GetSessionFactsRequest) error {
	if err := validateRequired("session_id", r.SessionID); err != nil {
		return err
	}
	return validatePage(r.Offset, r.Limit)
}

func ValidateGetFindingsRequest(r dto.GetFindingsRequest) error {
	return validatePage(r.Offset, r.Limit)
}

func ValidateDismissFindingRequest(r dto.DismissFindingRequest) error {
	return validateRequired("finding_id", r.FindingID)
}

func ValidateCompareModelsRequest(r dto.CompareModelsRequest) error {
	if err := validateRequired("project_id", r.ProjectID); err != nil {
		return err
	}
	if err := validateRequired("first_model", r.FirstModel); err != nil {
		return err
	}
	if err := validateRequired("second_model", r.SecondModel); err != nil {
		return err
	}
	if r.FirstModel == r.SecondModel {
		return newValidationError("first_model and second_model are both %q", r.FirstModel)
	}
	return nil
}

func ValidateSearchCallsRequest(r dto.SearchCallsRequest) error {
	if r.Order != "" && !r.Order.IsValid() {
		return newValidationError("order %q is not known", r.Order)
	}
	if err := validateCallFilter(r.Filter); err != nil {
		return err
	}
	return validatePage(r.Offset, r.Limit)
}

func ValidateGetFacetsRequest(r dto.GetFacetsRequest) error {
	for _, field := range r.Fields {
		if !field.IsValid() {
			return newValidationError("field %q is not known", field)
		}
	}
	return validateCallFilter(r.Filter)
}

func ValidateGetSummaryRequest(r dto.GetSummaryRequest) error {
	return validateCallFilter(r.Filter)
}

func ValidateGetSeriesRequest(r dto.GetSeriesRequest) error {
	if r.GroupBy != "" && !r.GroupBy.IsValid() {
		return newValidationError("group_by %q is not known", r.GroupBy)
	}
	return validateBuckets(r.Filter, r.Buckets)
}

func ValidateGetDurationsRequest(r dto.GetDurationsRequest) error {
	return validateBuckets(r.Filter, r.Buckets)
}

func ValidateGetHeatmapRequest(r dto.GetHeatmapRequest) error {
	return validateBuckets(r.Filter, r.Buckets)
}

func ValidateGetToolsRequest(r dto.GetToolsRequest) error {
	return validateCallFilter(r.Filter)
}

func ValidateComputeFunnelRequest(r dto.ComputeFunnelRequest) error {
	if len(r.Steps) < minFunnelSteps || len(r.Steps) > maxFunnelSteps {
		return newValidationError("steps must have between %d and %d steps, got %d", minFunnelSteps, maxFunnelSteps, len(r.Steps))
	}
	for i, step := range r.Steps {
		if step == (dto.FunnelStep{}) {
			return newValidationError("step %d needs a tool, target, type or result", i+1)
		}
		if step.Result != "" && !step.Result.IsValid() {
			return newValidationError("result %q of step %d is not known", step.Result, i+1)
		}
	}
	if r.Scope != "" && !r.Scope.IsValid() {
		return newValidationError("scope %q is not known", r.Scope)
	}
	return validateCallFilter(r.Filter)
}

func ValidateGetFlowRequest(r dto.GetFlowRequest) error {
	if r.Depth != 0 && (r.Depth < minFlowDepth || r.Depth > maxFlowDepth) {
		return newValidationError("depth must be between %d and %d, got %d", minFlowDepth, maxFlowDepth, r.Depth)
	}
	return validateCallFilter(r.Filter)
}

func ValidateSearchSessionsRequest(r dto.SearchSessionsRequest) error {
	if r.Order != "" && !r.Order.IsValid() {
		return newValidationError("order %q is not known", r.Order)
	}
	if err := validateCallFilter(r.Filter); err != nil {
		return err
	}
	return validatePage(r.Offset, r.Limit)
}

func ValidateSearchFindingsRequest(r dto.SearchFindingsRequest) error {
	if err := validateCallFilter(r.Filter); err != nil {
		return err
	}
	return validatePage(r.Offset, r.Limit)
}
