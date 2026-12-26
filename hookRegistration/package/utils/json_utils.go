package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type RawJSON = json.RawMessage

func FromStringOrByteArrayToObject[T any, s stringOrByteArray](data s) (T, error) {
	var result T
	if len(data) == 0 {
		return result, fmt.Errorf("empty string")
	}
	err := json.Unmarshal([]byte(data), &result)
	return result, err
}

func FromObjectToStringOrByteArray[T any, s stringOrByteArray](data T) (s, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(data); err != nil {
		var result s
		return result, err
	}
	return s(bytes.TrimRight(buffer.Bytes(), "\n")), nil
}

func IndentJSON(data []byte, prefix string, indent string) ([]byte, error) {
	var buffer bytes.Buffer
	if err := json.Indent(&buffer, data, prefix, indent); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func NewJSONTokens(data []byte) *json.Decoder {
	tokens := json.NewDecoder(bytes.NewReader(data))
	tokens.UseNumber()
	return tokens
}
