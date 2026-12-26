package validator

import (
	"fmt"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
)

func newValidationError(format string, arguments ...any) error {
	return validationError{message: fmt.Sprintf(format, arguments...)}
}

func validateRequired(field string, value string) error {
	if strings.TrimSpace(value) == "" {
		return newValidationError("%s cannot be empty", field)
	}
	return nil
}

func validatePage(offset uint, limit uint) error {
	if limit > maxLimit {
		return newValidationError("limit must be at most %d, got %d", maxLimit, limit)
	}
	if offset > maxOffset {
		return newValidationError("offset must be at most %d, got %d", maxOffset, offset)
	}
	return nil
}

func validateCallFilter(filter dto.CallFilter) error {
	if filter.Result != "" && !filter.Result.IsValid() {
		return newValidationError("result %q is not known", filter.Result)
	}
	if len(filter.Search) > maxSearchLength {
		return newValidationError("search must be at most %d characters", maxSearchLength)
	}
	if filter.MinUsefulness != nil && *filter.MinUsefulness > 100 || filter.MaxUsefulness != nil && *filter.MaxUsefulness > 100 {
		return newValidationError("usefulness must be between 0 and 100")
	}
	if filter.MinTimeMs != nil && *filter.MinTimeMs > maxTimeTakenMs || filter.MaxTimeMs != nil && *filter.MaxTimeMs > maxTimeTakenMs {
		return newValidationError("time must be at most %d ms", maxTimeTakenMs)
	}
	times := map[string]int64{}
	for name, value := range map[string]string{"from": filter.From, "to": filter.To} {
		if value == "" {
			continue
		}
		parsed, err := utils.TimestampToMicroseconds(value)
		if err != nil || parsed <= 0 {
			return newValidationError("%s must be an RFC 3339 timestamp after 1970", name)
		}
		times[name] = parsed
	}
	if len(times) == 2 && times["from"] >= times["to"] {
		return newValidationError("from must be before to")
	}
	return nil
}

func validateBuckets(filter dto.CallFilter, buckets uint) error {
	if err := validateRequired("from", filter.From); err != nil {
		return err
	}
	if err := validateRequired("to", filter.To); err != nil {
		return err
	}
	if buckets < 1 || buckets > maxBuckets {
		return newValidationError("buckets must be between 1 and %d, got %d", maxBuckets, buckets)
	}
	return validateCallFilter(filter)
}
