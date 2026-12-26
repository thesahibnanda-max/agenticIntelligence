package validator

import "errors"

type validationError struct {
	message string
}

func (e validationError) Error() string {
	return e.message
}

func IsValidationError(err error) bool {
	if err == nil {
		return false
	}
	_, ok := errors.AsType[validationError](err)
	return ok
}
