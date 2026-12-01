package pixeltracker

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/fasthttp/router"
	"github.com/geniusrabbit/notificationcenter/v2/dummy"
	"github.com/stretchr/testify/assert"
	"github.com/valyala/fasthttp"
	"go.uber.org/zap"

	"github.com/geniusrabbit/adcorelib/eventtraking/eventgenerator"
	"github.com/geniusrabbit/adcorelib/eventtraking/eventstream"
	"github.com/geniusrabbit/adcorelib/httpserver/wrappers/httphandler"
)

func newDirectTestExtension(opts ...Option[*TestEvent]) *Extension[*TestEvent] {
	eventGenerator := eventgenerator.New("test",
		func() *TestEvent { return &TestEvent{} },
		func() *TestUserInfo { return &TestUserInfo{} },
	)
	base := []Option[*TestEvent]{
		WithHTTPHandlerWrapper[*TestEvent](&httphandler.HTTPHandlerWrapper{}),
		WithEventStream[*TestEvent](eventstream.New(&dummy.Publisher{}, &dummy.Publisher{}, eventGenerator)),
		WithEventAllocator(func() *TestEvent { return &TestEvent{} }),
	}
	return NewExtension(append(base, opts...)...)
}

func serveDirect(ext *Extension[*TestEvent], target string) *fasthttp.RequestCtx {
	var rctx fasthttp.RequestCtx
	uri := DirectPixelPath + "?i=AQID"
	if target != "" {
		uri += "&u=" + url.QueryEscape(target)
	}
	rctx.Request.SetRequestURI(uri)
	ext.eventDirectHandler(true)(context.Background(), &rctx)
	return &rctx
}

func TestEventDirectHandler(t *testing.T) {
	const image = "http://localhost:8080/object/image/2026/08/5/d/5d88/w640.jpg"

	t.Run("redirects to the target", func(t *testing.T) {
		rctx := serveDirect(newDirectTestExtension(), image)
		assert.Equal(t, http.StatusFound, rctx.Response.StatusCode())
		assert.Equal(t, image, string(rctx.Response.Header.Peek("Location")))
		assert.Contains(t, string(rctx.Response.Header.Peek("Cache-Control")), "no-store")
	})

	t.Run("rejects a missing or non-http target", func(t *testing.T) {
		ext := newDirectTestExtension()
		for _, target := range []string{"", "javascript:alert(1)", "//evil.example/x", "/relative.png"} {
			rctx := serveDirect(ext, target)
			assert.Equal(t, http.StatusBadRequest, rctx.Response.StatusCode(), "target %q", target)
		}
	})

	t.Run("limits redirect hosts", func(t *testing.T) {
		ext := newDirectTestExtension(WithDirectHosts[*TestEvent]("LOCALHOST:8080", " "))
		assert.Equal(t, http.StatusFound, serveDirect(ext, image).Response.StatusCode())
		assert.Equal(t, http.StatusBadRequest, serveDirect(ext, "https://evil.example/x.jpg").Response.StatusCode())
	})
}

func TestEventDirectHeadRoute(t *testing.T) {
	const image = "http://localhost:8080/object/image/w640.jpg"
	var allocated int
	ext := newDirectTestExtension(
		WithHTTPHandlerWrapper[*TestEvent](httphandler.NewHTTPHandlerWrapper(nil, nil, zap.NewNop())),
		WithEventAllocator(func() *TestEvent {
			allocated++
			return &TestEvent{}
		}))
	r := router.New()
	ext.InitRouter(context.Background(), r, nil)

	serve := func(method string) *fasthttp.RequestCtx {
		var rctx fasthttp.RequestCtx
		rctx.Request.Header.SetMethod(method)
		rctx.Request.SetRequestURI(DirectPixelPath + "?i=AQID&u=" + url.QueryEscape(image))
		r.Handler(&rctx)
		return &rctx
	}

	head := serve(fasthttp.MethodHead)
	assert.Equal(t, http.StatusFound, head.Response.StatusCode())
	assert.Equal(t, image, string(head.Response.Header.Peek("Location")))
	assert.Equal(t, 0, allocated, "HEAD must not record an event")

	get := serve(fasthttp.MethodGet)
	assert.Equal(t, http.StatusFound, get.Response.StatusCode())
	assert.Equal(t, 1, allocated, "GET records one event")
}
