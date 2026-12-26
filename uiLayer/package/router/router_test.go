package router

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/api_ctx"
	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/handler"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/service"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/web"
	"github.com/valyala/fasthttp"
)

type fakeClient struct {
	forwarded []string
	status    int
	body      string
	err       error
}

func (c *fakeClient) Forward(_ context.Context, request externalFacingServerClient.ForwardRequest) (externalFacingServerClient.ForwardResponse, error) {
	c.forwarded = append(c.forwarded, request.Endpoint+" "+string(request.Body))
	return externalFacingServerClient.ForwardResponse{StatusCode: c.status, Body: []byte(c.body)}, c.err
}

func (c *fakeClient) Close() error {
	return nil
}

type fakeWeb struct{}

func (fakeWeb) Open(path string) (web.File, bool) {
	return web.File{Content: []byte("page " + path), ContentType: "text/html", IsUnchanged: path == "/assets/a.js"}, path != "/missing.js"
}

func newTestRouter(t *testing.T) (fasthttp.RequestHandler, *fakeClient) {
	t.Helper()
	api, err := apiCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := repository.NewRepository(filepath.Join(t.TempDir(), "ui", "funnels.json"))
	if err != nil {
		t.Fatal(err)
	}
	client := &fakeClient{status: http.StatusOK, body: `{"answer":1}`}
	return NewRouter(handler.NewHandler(service.NewService(api, saved, client), api, fakeWeb{}), api).(*router).server.Handler, client
}

func send(serve fasthttp.RequestHandler, method string, path string, body string, headers map[string]string) (status int, answer string, response *fasthttp.Response) {
	ctx := &fasthttp.RequestCtx{}
	ctx.Request.Header.SetMethod(method)
	ctx.Request.SetRequestURI(path)
	ctx.Request.Header.SetHost("127.0.0.1:12837")
	ctx.Request.Header.SetContentType("application/json")
	for name, value := range headers {
		ctx.Request.Header.Set(name, value)
	}
	ctx.Request.SetBodyString(body)
	serve(ctx)
	content, _ := io.ReadAll(strings.NewReader(string(ctx.Response.Body())))
	return ctx.Response.StatusCode(), string(content), &ctx.Response
}

func TestOnlyThisPageMayCall(t *testing.T) {
	t.Parallel()
	serve, client := newTestRouter(t)
	for _, test := range []struct {
		headers map[string]string
		status  int
	}{
		{nil, http.StatusOK},
		{map[string]string{"Origin": "http://127.0.0.1:12837"}, http.StatusOK},
		{map[string]string{"Host": "localhost:12837", "Origin": "http://localhost:12837"}, http.StatusOK},
		{map[string]string{"Origin": "http://localhost:12837"}, http.StatusForbidden},
		{map[string]string{"Origin": "http://evil.com"}, http.StatusForbidden},
		{map[string]string{"Origin": "null"}, http.StatusForbidden},
		{map[string]string{"Origin": "http://127.0.0.1:12834"}, http.StatusForbidden},
		{map[string]string{"Host": "evil.com:12837"}, http.StatusForbidden},
		{map[string]string{"Host": "127.0.0.1:12837.evil.com"}, http.StatusForbidden},
		{map[string]string{"Content-Type": "text/plain"}, http.StatusUnsupportedMediaType},
		{map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, http.StatusUnsupportedMediaType},
	} {
		client.forwarded = nil
		status, _, response := send(serve, http.MethodPost, "/api/projects/get-all", "{}", test.headers)
		if status != test.status || (len(client.forwarded) == 1) != (status == http.StatusOK) {
			t.Errorf("%v: got status %d and calls %v, want %d", test.headers, status, client.forwarded, test.status)
		}
		if !strings.Contains(string(response.Header.Peek("Content-Security-Policy")), "script-src 'self';") {
			t.Errorf("%v: the content security policy is missing", test.headers)
		}
	}
}

func TestOnlyKnownEndpointsAreForwarded(t *testing.T) {
	t.Parallel()
	serve, client := newTestRouter(t)
	for _, path := range []string{"/api/hooks/post-tool-use", "/api/hooks/session-end", "/api/", "/api", "/api/projects/get-all/", "/api/projects/../hooks/session-end", "/api/projects/get-all%2f..", "/api/analysis"} {
		if status, _, _ := send(serve, http.MethodPost, path, "{}", nil); status == http.StatusOK || len(client.forwarded) != 0 {
			t.Errorf("%s: got status %d and calls %v", path, status, client.forwarded)
		}
	}
	if status, _, _ := send(serve, http.MethodPut, "/api/projects/get-all", "{}", nil); status != http.StatusMethodNotAllowed {
		t.Errorf("got status %d", status)
	}
	status, answer, response := send(serve, http.MethodPost, "/api/analysis/calls/search", `{"limit":5}`, nil)
	if status != http.StatusOK || answer != `{"answer":1}` || client.forwarded[0] != `/analysis/calls/search {"limit":5}` || string(response.Header.Peek("Cache-Control")) != "no-store" {
		t.Errorf("got %d %s after %v", status, answer, client.forwarded)
	}
	client.body = `{"error":"call analysisWing, is it running?: dial tcp 127.0.0.1:12835"}`
	for given, want := range map[int]int{http.StatusInternalServerError: http.StatusServiceUnavailable, http.StatusBadGateway: http.StatusServiceUnavailable, http.StatusBadRequest: http.StatusBadRequest, http.StatusNotFound: http.StatusBadRequest} {
		client.status = given
		if status, answer, _ := send(serve, http.MethodPost, "/api/projects/get-all", "{}", nil); status != want || strings.Contains(answer, "Wing") || strings.Contains(answer, "127.0.0.1") || !strings.Contains(answer, `"error"`) {
			t.Errorf("status %d: got %d %s", given, status, answer)
		}
	}
	client.err = fmt.Errorf("call externalFacingServer, is it running?")
	if status, answer, _ := send(serve, http.MethodPost, "/api/projects/get-all", "{}", nil); status != http.StatusServiceUnavailable || strings.Contains(answer, "externalFacingServer") {
		t.Errorf("got %d %s", status, answer)
	}
}

func TestPageAndFunnels(t *testing.T) {
	t.Parallel()
	serve, _ := newTestRouter(t)
	for path, want := range map[string]int{"/": 200, "/explorer": 200, "/sessions/abc": 200, "/assets/a.js": 200, "/missing.js": 404} {
		if status, _, _ := send(serve, http.MethodGet, path, "", nil); status != want {
			t.Errorf("%s: got status %d, want %d", path, status, want)
		}
	}
	if status, answer, _ := send(serve, http.MethodPost, "/ui/get-config", "{}", nil); status != 200 || !strings.Contains(answer, `"search_calls":"/analysis/calls/search"`) || strings.Contains(answer, "12834") {
		t.Errorf("got %d %s", status, answer)
	}
	good := `{"funnel":{"name":" Tests ","scope":"TASK","steps":[{"tool":"Edit"},{"tool":"Bash","result":"SUCCEEDED"}]}}`
	status, answer, _ := send(serve, http.MethodPost, "/ui/funnels/save", good, nil)
	if status != 200 || !strings.Contains(answer, `"name":"Tests"`) {
		t.Fatalf("got %d %s", status, answer)
	}
	id := strings.Split(strings.Split(answer, `"id":"`)[1], `"`)[0]
	renamed := strings.Replace(strings.Replace(good, " Tests ", "Better", 1), `"name"`, `"id":"`+id+`","name"`, 1)
	if status, _, _ := send(serve, http.MethodPost, "/ui/funnels/save", renamed, nil); status != 200 {
		t.Errorf("got status %d", status)
	}
	if _, answer, _ := send(serve, http.MethodPost, "/ui/funnels/get-all", "{}", nil); strings.Count(answer, `"id"`) != 1 || !strings.Contains(answer, "Better") {
		t.Errorf("got %s", answer)
	}
	for _, broken := range []string{"", "{}", strings.Replace(good, " Tests ", " ", 1), strings.Replace(good, "TASK", "X", 1), strings.Replace(good, `{"tool":"Edit"},`, "", 1), strings.Replace(good, `{"tool":"Edit"}`, "{}", 1)} {
		if status, answer, _ := send(serve, http.MethodPost, "/ui/funnels/save", broken, nil); status != 400 {
			t.Errorf("%s: got %d %s", broken, status, answer)
		}
	}
	for _, want := range []string{"true", "false"} {
		if _, answer, _ := send(serve, http.MethodPost, "/ui/funnels/remove", `{"id":"`+id+`"}`, nil); answer != `{"removed":`+want+`}` {
			t.Errorf("got %s, want %s", answer, want)
		}
	}
}
