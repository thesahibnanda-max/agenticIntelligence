package utils

import "github.com/oklog/ulid/v2"

func NewULID() string {
	return ulid.Make().String()
}

func ParseULID(id string) (string, error) {
	parsed, err := ulid.ParseStrict(id)
	if err != nil {
		return "", err
	}
	return parsed.String(), nil
}
