package utils

import (
	"fmt"

	sonic "github.com/bytedance/sonic"
)

var (
	_json = sonic.Config{
		NoValidateJSONMarshaler: true,
		NoValidateJSONSkip:      true,
		ValidateString:          true,
	}.Froze()
)

func FromStringOrByteArrayToObject[T any, s stringOrByteArray](data s) (T, error) {
	if len([]byte(data)) == 0 {
		var result T
		return result, fmt.Errorf("empty string")
	}
	var result T
	err := _json.Unmarshal([]byte(data), &result)
	return result, err
}

func FromStringOrByteArrayIntoObject[s stringOrByteArray](data s, target any) error {
	if len(data) == 0 {
		return fmt.Errorf("empty string")
	}
	return _json.Unmarshal([]byte(data), target)
}

func FromObjectToStringOrByteArray[T any, s stringOrByteArray](data T) (s, error) {
	bytes, err := _json.Marshal(data)
	if err != nil {
		var result s
		return result, err
	}
	var result s
	switch any(result).(type) {
	case string:
		result = s(string(bytes))
	case []byte:
		result = s(bytes)
	}
	return result, nil
}
