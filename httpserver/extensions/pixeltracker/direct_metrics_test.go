package pixeltracker

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/geniusrabbit/notificationcenter/v2/dummy"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valyala/fasthttp"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/geniusrabbit/adcorelib/context/ctxlogger"
	"github.com/geniusrabbit/adcorelib/eventtraking/eventgenerator"
	"github.com/geniusrabbit/adcorelib/eventtraking/eventstream"
	"github.com/geniusrabbit/adcorelib/httpserver/wrappers/httphandler"
)

// timedEvent is a test event that knows its generation time and can fail to unpack.
type timedEvent struct {
	eventgenerator.TestEvent
	at        time.Time
	unpackErr error
}

func (e *timedEvent) DateTime() time.Time { return e.at }

func (e *timedEvent) Unpack(data []byte, _ ...eventgenerator.EventUnpacFunc) error {
	return e.unpackErr
}

type failingPublisher struct{}

func (failingPublisher) Publish(context.Context, ...any) error { return errors.New("queue down") }

func (failingPublisher) Close() error { return nil }

type directFixture struct {
	reg       *prometheus.Registry
	ext       *Extension[*timedEvent]
	at        time.Time
	unpackErr error
}

func newDirectFixture(t *testing.T, failSend bool) *directFixture {
	t.Helper()
	f := &directFixture{reg: prometheus.NewRegistry()}
	gen := eventgenerator.New("test",
		func() *eventgenerator.TestEvent { return &eventgenerator.TestEvent{} },
		func() *TestUserInfo { return &TestUserInfo{} },
	)
	stream := eventstream.New(&dummy.Publisher{}, &dummy.Publisher{}, gen)
	if failSend {
		stream = eventstream.New(failingPublisher{}, failingPublisher{}, gen)
	}
	f.ext = NewExtension(
		WithHTTPHandlerWrapper[*timedEvent](&httphandler.HTTPHandlerWrapper{}),
		WithEventStream[*timedEvent](stream),
		WithEventAllocator(func() *timedEvent { return &timedEvent{at: f.at, unpackErr: f.unpackErr} }),
		WithDirectHosts[*timedEvent]("cdn.example"),
		WithDirectMetrics[*timedEvent](f.reg),
	)
	return f
}

func (f *directFixture) serve(record bool, event, target, ua string) *fasthttp.RequestCtx {
	var rctx fasthttp.RequestCtx
	rctx.Request.SetRequestURI(DirectPixelPath + "?i=" + event + "&u=" + url.QueryEscape(target))
	rctx.Request.Header.SetUserAgent(ua)
	f.ext.eventDirectHandler(record)(context.Background(), &rctx)
	return &rctx
}

func (f *directFixture) count(method, result, ua string) float64 {
	return testutil.ToFloat64(f.ext.direct.requests.WithLabelValues(method, result, ua))
}

const (
	testImage     = "https://cdn.example/image.png"
	testBrowserUA = "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/131.0 Mobile Safari/537.36"
)

func TestDirectMetricsResults(t *testing.T) {
	f := newDirectFixture(t, false)
	f.serve(true, "AQID", testImage, testBrowserUA)
	f.serve(true, "AQID", "https://evil.example/x.png", testBrowserUA)
	f.serve(false, "AQID", testImage, "Go-http-client/1.1")
	f.unpackErr = errors.New("bad code")
	f.serve(true, "AQIE", testImage, "")

	assert.Equal(t, 1.0, f.count("get", directRecorded, "browser"))
	assert.Equal(t, 1.0, f.count("get", directBadTarget, "browser"))
	assert.Equal(t, 1.0, f.count("head", directProbe, "server"))
	assert.Equal(t, 1.0, f.count("get", directUnpackError, "empty"))

	failing := newDirectFixture(t, true)
	rctx := failing.serve(true, "AQID", testImage, testBrowserUA)
	assert.Equal(t, fasthttp.StatusFound, rctx.Response.StatusCode(), "a send error still redirects")
	assert.Equal(t, 1.0, failing.count("get", directSendError, "browser"))

	problems, err := testutil.GatherAndLint(f.reg)
	require.NoError(t, err)
	assert.Empty(t, problems)
}

func TestDirectMetricsDelayAndRepeats(t *testing.T) {
	f := newDirectFixture(t, false)
	f.at = time.Now().Add(-3 * time.Second)
	f.serve(true, "AQID", testImage, testBrowserUA)
	f.serve(true, "AQID", testImage, testBrowserUA) // the same event loaded again
	f.serve(true, "AQIE", testImage, testBrowserUA)
	f.serve(false, "AQIE", testImage, testBrowserUA) // a HEAD is neither delay nor repeat

	assert.Equal(t, 1.0, testutil.ToFloat64(f.ext.direct.repeats))
	count, sum := histSamples(t, f.ext.direct.delay)
	assert.Equal(t, uint64(3), count)
	assert.InDelta(t, 9.0, sum, 1.0, "three GETs about 3s after the event")

	// An event without a generation time is counted but not timed.
	g := newDirectFixture(t, false)
	g.serve(true, "AQID", testImage, testBrowserUA)
	assert.Equal(t, 1.0, g.count("get", directRecorded, "browser"))
	count, _ = histSamples(t, g.ext.direct.delay)
	assert.Equal(t, uint64(0), count)
}

func histSamples(t *testing.T, h prometheus.Histogram) (count uint64, sum float64) {
	t.Helper()
	var m dto.Metric
	require.NoError(t, h.Write(&m))
	return m.GetHistogram().GetSampleCount(), m.GetHistogram().GetSampleSum()
}

func TestDirectWithoutMetrics(t *testing.T) {
	ext := newDirectTestExtension()
	assert.Nil(t, ext.direct)
	assert.Equal(t, fasthttp.StatusFound, serveDirect(ext, "http://localhost/x.png").Response.StatusCode())
}

func TestUserAgentClass(t *testing.T) {
	for ua, want := range map[string]string{
		"":            "empty",
		"   ":         "empty",
		testBrowserUA: "browser",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/17.0 Safari/605.1.15": "browser",
		"Go-http-client/1.1": "server",
		"curl/8.4.0":         "server",
		"okhttp/4.12.0":      "server",
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)": "server",
		"Mozilla/5.0 (X11; Linux x86_64) HeadlessChrome/120.0":                     "server",
	} {
		assert.Equal(t, want, userAgentClass([]byte(ua)), "ua %q", ua)
	}
}

func TestRecentSet(t *testing.T) {
	start := time.Now()
	s := newRecentSet(time.Minute, 16*4)
	assert.False(t, s.add([]byte("a"), start))
	assert.True(t, s.add([]byte("a"), start.Add(10*time.Second)))
	// One window later "a" is in the previous generation: still a repeat.
	assert.True(t, s.add([]byte("a"), start.Add(70*time.Second)))
	// Two windows without access drop both generations.
	assert.False(t, s.add([]byte("a"), start.Add(4*time.Minute)))
	assert.False(t, s.add([]byte("b"), start.Add(4*time.Minute)))

	// A full generation rotates early: limit 64 over 16 shards is 4 per shard.
	full := newRecentSet(time.Hour, 64)
	for i := range 400 {
		full.add([]byte{byte(i), byte(i >> 8)}, start)
	}
	for i := range full.shards {
		assert.LessOrEqual(t, len(full.shards[i].cur), 4, "shard %d", i)
	}
}

func TestDirectDebugLog(t *testing.T) {
	f := newDirectFixture(t, false)
	f.at = time.Now().Add(-2 * time.Second)
	core, logs := observer.New(zap.DebugLevel)
	ctx := ctxlogger.WithLogger(context.Background(), zap.New(core))

	var rctx fasthttp.RequestCtx
	rctx.Request.SetRequestURI(DirectPixelPath + "?i=AQID&u=" + url.QueryEscape(testImage))
	rctx.Request.Header.SetUserAgent("Go-http-client/1.1")
	rctx.Request.Header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.1")
	f.ext.eventDirectHandler(true)(ctx, &rctx)

	entries := logs.FilterMessage("direct pixel").All()
	require.Len(t, entries, 1)
	fields := entries[0].ContextMap()
	assert.Equal(t, "Go-http-client/1.1", fields["ua"])
	assert.Equal(t, "server", fields["ua_class"])
	assert.Equal(t, "203.0.113.7", fields["ip"])
	assert.InDelta(t, float64(2*time.Second), float64(fields["since_event"].(time.Duration)), float64(time.Second))

	// Above debug level nothing is logged.
	core, logs = observer.New(zap.InfoLevel)
	f.ext.eventDirectHandler(true)(ctxlogger.WithLogger(context.Background(), zap.New(core)), &rctx)
	assert.Zero(t, logs.Len())
}
