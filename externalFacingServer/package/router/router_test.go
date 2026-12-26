package router

import (
	"testing"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/api_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/handler"
	"github.com/valyala/fasthttp"
)

type fakeHandler struct {
	handler.Handler
	called bool
}

func (h *fakeHandler) GetAnalysisFindings(*fasthttp.RequestCtx) { h.called = true }

func TestLocalOriginsAreAllowed(t *testing.T) {
	t.Parallel()
	api, err := apiCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		method, path string
		status       int
		isCalled     bool
	}{
		{"POST", "/analysis/findings/get-all", 200, true},
		{"OPTIONS", "/analysis/findings/get-all", 204, false},
		{"OPTIONS", "/hooks/stop", 204, false},
		{"GET", "/hooks/stop", 405, false},
		{"POST", "/unknown", 404, false},
		{"POST", "/analysis/sessions/get-all", 500, false},
	} {
		fake := &fakeHandler{}
		ctx := &fasthttp.RequestCtx{}
		ctx.Init(&fasthttp.Request{}, nil, nil)
		ctx.Request.Header.SetMethod(test.method)
		ctx.Request.SetRequestURI(test.path)
		ctx.Request.Header.Set("Origin", "http://localhost:5173")
		NewRouter(fake, api).(*router).server.Handler(ctx)
		if ctx.Response.StatusCode() != test.status || fake.called != test.isCalled {
			t.Errorf("%+v: got status %d, called %t", test, ctx.Response.StatusCode(), fake.called)
		}
		if got := string(ctx.Response.Header.Peek("Access-Control-Allow-Origin")); got != "http://localhost:5173" {
			t.Errorf("%+v: got allowed origin %q", test, got)
		}
		if test.status == 204 && (string(ctx.Response.Header.Peek("Access-Control-Allow-Methods")) != "POST" || string(ctx.Response.Header.Peek("Access-Control-Allow-Headers")) != "Content-Type") {
			t.Errorf("%+v: got headers %s", test, ctx.Response.Header.String())
		}
	}
}

func TestOtherWebsitesAreRefused(t *testing.T) {
	t.Parallel()
	api, err := apiCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	for origin, isAllowed := range map[string]bool{
		"":                                     true,
		"http://localhost":                     true,
		"http://LOCALHOST:3000":                true,
		"https://127.0.0.1:8443":               true,
		"http://[::1]:5173":                    true,
		"https://any.example":                  false,
		"http://localhost.any.example":         false,
		"http://127.0.0.1.any.example":         false,
		"http://any.example:12834":             false,
		"http://localhost@any.example":         false,
		"http://192.168.1.5:3000":              false,
		"null":                                 false,
		"file://":                              false,
		"chrome-extension://localhost":         false,
		"http://localhost:x":                   false,
		"https://any.example http://localhost": false,
	} {
		for _, method := range []string{"POST", "OPTIONS"} {
			fake := &fakeHandler{}
			ctx := &fasthttp.RequestCtx{}
			ctx.Init(&fasthttp.Request{}, nil, nil)
			ctx.Request.Header.SetMethod(method)
			ctx.Request.SetRequestURI("/analysis/findings/get-all")
			if origin != "" {
				ctx.Request.Header.Set("Origin", origin)
			}
			NewRouter(fake, api).(*router).server.Handler(ctx)
			if isRefused := ctx.Response.StatusCode() == 403; isRefused == isAllowed {
				t.Errorf("%s from %q: got status %d", method, origin, ctx.Response.StatusCode())
			}
			if fake.called != (isAllowed && method == "POST") {
				t.Errorf("%s from %q: called %t", method, origin, fake.called)
			}
			got := string(ctx.Response.Header.Peek("Access-Control-Allow-Origin"))
			if isAllowed && got != origin || !isAllowed && got != "" {
				t.Errorf("%s from %q: got allowed origin %q", method, origin, got)
			}
		}
	}
}
