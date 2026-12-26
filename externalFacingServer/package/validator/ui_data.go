package validator

import "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"

func ValidateGetLatestEventsRequest(r dto.GetLatestEventsRequest) error {
	if r.Limit > maxEventsLimit {
		return newValidationError("limit must be at most %d, got %d", maxEventsLimit, r.Limit)
	}
	return nil
}

func ValidateGetPredictionsRequest(r dto.GetPredictionsRequest) error {
	return validateRequired("project_id", r.ProjectID)
}
