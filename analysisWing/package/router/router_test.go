package router

import (
	"net"
	"strings"
	"testing"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/api_ctx"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/handler"
	"github.com/valyala/fasthttp"
)

type fakeHandler struct {
	handler.Handler
	called string
}

func (h *fakeHandler) GetSessions(*fasthttp.RequestCtx)     { h.called = "/sessions/get-all" }
func (h *fakeHandler) GetSessionByID(*fasthttp.RequestCtx)  { h.called = "/sessions/get-by-id" }
func (h *fakeHandler) GetSessionFacts(*fasthttp.RequestCtx) { h.called = "/sessions/get-facts" }
func (h *fakeHandler) GetFindings(*fasthttp.RequestCtx)     { h.called = "/findings/get-all" }
func (h *fakeHandler) GetModels(*fasthttp.RequestCtx)       { h.called = "/models/get-all" }
func (h *fakeHandler) CompareModels(*fasthttp.RequestCtx)   { h.called = "/models/compare" }
func (h *fakeHandler) SearchCalls(*fasthttp.RequestCtx)     { h.called = "/calls/search" }
func (h *fakeHandler) ComputeFunnel(*fasthttp.RequestCtx)   { h.called = "/funnels/compute" }
func (h *fakeHandler) DismissFinding(*fasthttp.RequestCtx)  { panic("broken") }

func TestRoutes(t *testing.T) {
	t.Parallel()
	api, err := apiCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	const server = "http://127.0.0.1:12834"
	for _, test := range []struct {
		method, path, origin string
		status               int
		isCalled             bool
	}{
		{"POST", "/sessions/get-all", server, 200, true},
		{"POST", "/sessions/get-by-id", server, 200, true},
		{"POST", "/sessions/get-facts", server, 200, true},
		{"POST", "/findings/get-all", server, 200, true},
		{"POST", "/models/get-all", server, 200, true},
		{"POST", "/models/compare", server, 200, true},
		{"POST", "/calls/search", server, 200, true},
		{"POST", "/funnels/compute", server, 200, true},
		{"POST", "/funnels/compute", "", 403, false},
		{"POST", "/findings/dismiss", server, 500, false},
		{"GET", "/sessions/get-all", server, 405, false},
		{"POST", "/unknown", server, 404, false},
		{"OPTIONS", "/sessions/get-all", server, 204, false},
		{"POST", "/sessions/get-all", "", 403, false},
		{"POST", "/sessions/get-all", "null", 403, false},
		{"POST", "/sessions/get-all", server + ".evil.example", 403, false},
		{"OPTIONS", "/sessions/get-all", "https://evil.example", 403, false},
	} {
		fake := &fakeHandler{}
		ctx := &fasthttp.RequestCtx{}
		ctx.Init(&fasthttp.Request{}, nil, nil)
		ctx.Request.Header.SetMethod(test.method)
		ctx.Request.SetRequestURI(test.path)
		if test.origin != "" {
			ctx.Request.Header.Set("Origin", test.origin)
		}
		NewRouter(fake, api).(*router).server.Handler(ctx)

		if ctx.Response.StatusCode() != test.status || (fake.called == test.path) != test.isCalled {
			t.Errorf("%+v: got status %d, called %q", test, ctx.Response.StatusCode(), fake.called)
		}
		if got := string(ctx.Response.Header.Peek("Access-Control-Allow-Origin")); got != server {
			t.Errorf("%+v: got allowed origin %q", test, got)
		}
		if test.status >= 400 && !strings.HasPrefix(string(ctx.Response.Body()), `{"error":"`) {
			t.Errorf("%+v: got body %s", test, ctx.Response.Body())
		}
	}
}

func TestSecondCopyCannotListen(t *testing.T) {
	t.Parallel()
	api, err := apiCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	first := NewRouter(&fakeHandler{}, fakePort{api}).(*router)
	if err := first.Close(); err != nil {
		t.Fatalf("closing before listening: %v", err)
	}
	if err := first.Listen(); err != nil {
		t.Fatal(err)
	}
	second := NewRouter(&fakeHandler{}, usedPort{api, first}).(*router)
	if err := second.Listen(); err == nil {
		t.Fatal("want an error")
	}
	if err := first.Close(); err != nil {
		t.Fatalf("closing before serving: %v", err)
	}
	if err := first.Serve(); err != nil {
		t.Fatalf("serving after closing should just end: %v", err)
	}
	if err := second.Listen(); err != nil {
		t.Fatalf("the port should be free again: %v", err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
}

type fakePort struct{ apiCtx.Context }

func (fakePort) Port() uint { return 0 }

type usedPort struct {
	apiCtx.Context
	router *router
}

func (p usedPort) Port() uint { return uint(p.router.listener.Addr().(*net.TCPAddr).Port) }
