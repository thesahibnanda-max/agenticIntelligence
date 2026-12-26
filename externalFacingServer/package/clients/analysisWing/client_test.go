package analysisWingClient

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"resty.dev/v3"
)

func TestRefusedRequests(t *testing.T) {
	t.Parallel()
	status := http.StatusBadRequest
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(`{"error":"both are the same"}`))
	}))
	defer server.Close()
	c := &client{resty: resty.New().SetBaseURL(server.URL)}
	defer c.Close()

	for _, status = range []int{http.StatusBadRequest, http.StatusForbidden, http.StatusInternalServerError} {
		_, err := c.CompareModels(t.Context(), CompareModelsRequest{})
		if err == nil || err.Error() != "analysisWing: both are the same" || IsRefused(err) != (status == http.StatusBadRequest) {
			t.Errorf("status %d: got %v, refused %t", status, err, IsRefused(err))
		}
	}
	if IsRefused(nil) {
		t.Error("no error is not a refusal")
	}
}
