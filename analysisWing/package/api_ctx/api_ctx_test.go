package apiCtx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/validator"
)

func decodeStrictly(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func checkCurl[Request, Response any](t *testing.T, port uint, curl CurlInformation, endpoint string, validate func(Request) error) {
	t.Helper()
	if curl.Endpoint != endpoint || curl.Description == "" {
		t.Errorf("%s: got endpoint %q and description %q", endpoint, curl.Endpoint, curl.Description)
	}
	if !strings.Contains(curl.SampleCurl, fmt.Sprintf("'http://127.0.0.1:%d%s'", port, endpoint)) || strings.Contains(curl.SampleCurl, "{{") || !strings.Contains(curl.SampleCurl, "-H 'Origin: http://127.0.0.1:12834'") {
		t.Errorf("%s: got curl %s", endpoint, curl.SampleCurl)
	}

	_, body, _ := strings.Cut(curl.SampleCurl, "-d '")
	var request Request
	if err := decodeStrictly([]byte(strings.TrimSuffix(body, "'")), &request); err != nil {
		t.Errorf("%s: sample request: %v", endpoint, err)
	}
	if err := validate(request); err != nil {
		t.Errorf("%s: sample request: %v", endpoint, err)
	}

	for _, status := range []uint{200, 400, 403, 500} {
		sample, err := json.Marshal(curl.SampleResponses[status])
		if err != nil {
			t.Fatal(err)
		}
		if status != 200 {
			var failure struct {
				Error string `json:"error"`
			}
			if err := decodeStrictly(sample, &failure); err != nil || failure.Error == "" {
				t.Errorf("%s: sample %d response %s: %v", endpoint, status, sample, err)
			}
			continue
		}
		var response Response
		if err := decodeStrictly(sample, &response); err != nil {
			t.Errorf("%s: sample response: %v", endpoint, err)
		}
		encoded, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}
		var want, got any
		if err := json.Unmarshal(sample, &want); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(encoded, &got); err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(want) != fmt.Sprint(got) {
			t.Errorf("%s: sample response has missing fields:\n%v\n%v", endpoint, want, got)
		}
	}
}

func TestSamplesMatchTheStructs(t *testing.T) {
	t.Parallel()
	context, err := NewContext()
	if err != nil {
		t.Fatal(err)
	}
	if context.Port() != 12835 || context.AllowedOrigin() != "http://127.0.0.1:12834" {
		t.Fatalf("got port %d and origin %q", context.Port(), context.AllowedOrigin())
	}
	checkCurl[dto.GetSessionsRequest, dto.GetSessionsResponse](t, context.Port(), context.GetSessionsCurl(), "/sessions/get-all", validator.ValidateGetSessionsRequest)
	checkCurl[dto.GetSessionByIDRequest, dto.GetSessionByIDResponse](t, context.Port(), context.GetSessionByIDCurl(), "/sessions/get-by-id", validator.ValidateGetSessionByIDRequest)
	checkCurl[dto.GetSessionFactsRequest, dto.GetSessionFactsResponse](t, context.Port(), context.GetSessionFactsCurl(), "/sessions/get-facts", validator.ValidateGetSessionFactsRequest)
	checkCurl[dto.GetFindingsRequest, dto.GetFindingsResponse](t, context.Port(), context.GetFindingsCurl(), "/findings/get-all", validator.ValidateGetFindingsRequest)
	checkCurl[dto.DismissFindingRequest, dto.DismissFindingResponse](t, context.Port(), context.DismissFindingCurl(), "/findings/dismiss", validator.ValidateDismissFindingRequest)
	checkCurl[dto.GetModelsRequest, dto.GetModelsResponse](t, context.Port(), context.GetModelsCurl(), "/models/get-all", func(dto.GetModelsRequest) error { return nil })
	checkCurl[dto.CompareModelsRequest, dto.CompareModelsResponse](t, context.Port(), context.CompareModelsCurl(), "/models/compare", validator.ValidateCompareModelsRequest)
}
