package pixeltracker

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fasthttp/router"
	"github.com/opentracing/opentracing-go"
	"github.com/valyala/fasthttp"
	"go.uber.org/zap"

	"github.com/geniusrabbit/adcorelib/context/ctxlogger"
	"github.com/geniusrabbit/adcorelib/eventtraking/eventgenerator"
	"github.com/geniusrabbit/adcorelib/eventtraking/events"
	"github.com/geniusrabbit/adcorelib/eventtraking/eventstream"
	"github.com/geniusrabbit/adcorelib/fasttime"
	"github.com/geniusrabbit/adcorelib/gtracing"
	"github.com/geniusrabbit/adcorelib/httpserver/wrappers/httphandler"
)

const (
	trakingGIFPixel = "\x47\x49\x46\x38\x39\x61\x01\x00\x01\x00\x80\x00" +
		"\x00\x00\x00\x00\x00\x00\x00\x21\xF9\x04\x01\x00\x00\x00\x00\x2C" +
		"\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02\x44\x01\x00\x3B"
	trakingJSCode = "var __traking_time=new Date();"
)

// EventType object for event basic type interface
type EventType = eventgenerator.EventType

// Extension of the server
type Extension[EventT EventType] struct {
	// Wrapper of extended handler to default
	handlerWrapper *httphandler.HTTPHandlerWrapper

	// Event stream interface sends data into the queue
	eventStream eventstream.Stream

	// Event allocator
	eventAllocator eventgenerator.Allocator[EventT]

	// directHosts limits the hosts the direct pixel may redirect to. Empty allows any http(s) host.
	directHosts map[string]struct{}
}

// NewExtension with options
func NewExtension[EventT EventType](opts ...Option[EventT]) *Extension[EventT] {
	ext := &Extension[EventT]{}
	for _, opt := range opts {
		opt(ext)
	}
	return ext
}

// InitRouter of the HTTP server
func (ext *Extension[EventT]) InitRouter(ctx context.Context, router *router.Router, tracer opentracing.Tracer) {
	// Pixel traking section
	router.GET("/t/px.gif",
		ext.handlerWrapper.Metrics("traking.pixel.gif", ext.eventSimpleHandler("gif")))
	router.GET("/t/px.js",
		ext.handlerWrapper.Metrics("traking.pixel.js", ext.eventSimpleHandler("js")))
	// Direct pixel: registers the event and redirects to `u` (see PixelGenerator.EventDirect)
	router.GET(DirectPixelPath,
		ext.handlerWrapper.Metrics("traking.pixel.direct", ext.eventDirectHandler(true)))
	// HEAD probes (image checks by push networks and proxies) get the same
	// redirect but record no event, so they are not counted as views.
	router.HEAD(DirectPixelPath,
		ext.handlerWrapper.Metrics("traking.pixel.direct.head", ext.eventDirectHandler(false)))
}

// DirectPixelPath is the route of the redirecting pixel built by PixelGenerator.EventDirect.
const DirectPixelPath = "/go/m"

// eventDirectHandler registers the packed event from `i` and answers 302 to `u`.
// The redirect happens even when the event cannot be unpacked or sent, so the
// visitor still gets the target (an image, for example). A missing or
// non-http(s) `u`, or a host outside WithDirectHosts, is HTTP 400.
// With record false (HEAD) the event is not sent.
func (ext *Extension[EventT]) eventDirectHandler(record bool) httphandler.ExtHTTPHandler {
	const name = "direct"
	return func(ctx context.Context, rctx *fasthttp.RequestCtx) {
		span, _ := gtracing.StartSpanFromFastContext(rctx, "postback.event."+name)
		if span != nil {
			defer span.Finish()
		}

		target, ok := ext.directTarget(string(rctx.QueryArgs().Peek("u")))
		if !ok {
			rctx.SetStatusCode(http.StatusBadRequest)
			return
		}

		if record {
			ext.sendPixelEvent(ctx, name, rctx.QueryArgs().Peek("i"))
		}

		rctx.Response.Header.Set("Cache-Control", "no-store, no-cache, must-revalidate")
		rctx.Response.Header.Set("Pragma", "no-cache")
		rctx.Redirect(target, http.StatusFound)
	}
}

// directTarget validates the redirect URL: absolute http(s) and, when
// WithDirectHosts is set, one of the allowed hosts.
func (ext *Extension[EventT]) directTarget(raw string) (string, bool) {
	if raw == "" {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", false
	}
	if len(ext.directHosts) > 0 {
		if _, ok := ext.directHosts[strings.ToLower(u.Host)]; !ok {
			return "", false
		}
	}
	return u.String(), true
}

// sendPixelEvent unpacks the event code and sends it to the stream. Errors are logged.
func (ext *Extension[EventT]) sendPixelEvent(ctx context.Context, name string, pixelData []byte) {
	event := ext.eventAllocator()
	if err := event.Unpack(pixelData, decodeEvents); err != nil {
		ctxlogger.Get(ctx).Error("unpack event handler",
			zap.String("handler", name),
			zap.String("event", event.EventType().String()),
			zap.Error(err),
		)
		return
	}
	event.SetDateTime(int64(fasttime.UnixTimestampNano()))
	if err := ext.eventStream.SendEvent(ctx, &event); err != nil {
		ctxlogger.Get(ctx).Error("send event handler",
			zap.String("handler", name),
			zap.String("event", event.EventType().String()),
			zap.Error(err),
		)
	}
}

func (ext *Extension[EventT]) eventSimpleHandler(name string) httphandler.ExtHTTPHandler {
	handlerCode := "postback.event." + name
	return func(ctx context.Context, rctx *fasthttp.RequestCtx) {
		var (
			span, _  = gtracing.StartSpanFromFastContext(rctx, handlerCode)
			dataCode []byte
		)

		if span != nil {
			defer span.Finish()
		}

		ext.sendPixelEvent(ctx, name, rctx.QueryArgs().Peek("i"))

		switch name {
		case "js":
			rctx.SetContentType("application/javascript")
			dataCode = []byte(trakingJSCode)
		case "gif":
			rctx.SetContentType("image/gif")
			dataCode = []byte(trakingGIFPixel)
		}
		rctx.SetStatusCode(http.StatusOK)
		rctx.Response.Header.Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		rctx.Response.Header.Set("Expires", "Wed, 11 Nov 1998 11:11:11 GMT")
		rctx.Response.Header.Set("Cache-Control", "no-store, no-cache, must-revalidate, post-check=0, pre-check=0")
		rctx.Response.Header.Set("Pragma", "no-cache")
		_, _ = rctx.Write(dataCode)
	}
}

func decodeEvents(code events.Code) events.Code {
	return code.URLDecode().Decompress()
}
