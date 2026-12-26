package externalFacingServerClient

import (
	"errors"
	"net/http"
)

type responseError struct {
	message    string
	statusCode int
}

func (e responseError) Error() string {
	return e.message
}

func IsRefused(err error) bool {
	response, ok := errors.AsType[responseError](err)
	return ok && response.statusCode == http.StatusBadRequest
}
