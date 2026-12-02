package pixeltracker

import (
	"bytes"
	"hash/maphash"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Direct pixel results (the result label of the requests counter).
const (
	directRecorded    = "recorded"     // GET: event sent
	directBadTarget   = "bad_target"   // missing, non-http(s) or not allowed `u`: HTTP 400
	directUnpackError = "unpack_error" // GET: `i` could not be unpacked; redirected anyway
	directSendError   = "send_error"   // GET: the event stream refused the event; redirected anyway
	directProbe       = "probe"        // HEAD: redirected, nothing recorded
)

// directMetrics observes the direct pixel (/go/m). A nil value records nothing.
//
// The direct pixel is the impression signal of push ads, where the push network
// loads the image. These counters show whether that signal is sane: how many
// loads record an event, how many are probes or server fetches, how many repeat
// an event already seen, and how long after the bid the image is loaded.
type directMetrics struct {
	requests *prometheus.CounterVec
	repeats  prometheus.Counter
	delay    prometheus.Histogram
	seen     *recentSet
}

func newDirectMetrics(reg prometheus.Registerer) *directMetrics {
	m := &directMetrics{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "direct_pixel_requests_total",
			Help: "Direct pixel (/go/m) requests by method, result and user agent class.",
		}, []string{"method", "result", "ua"}),
		repeats: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "direct_pixel_repeats_total",
			Help: "Recorded direct pixel GETs whose event this instance already recorded within the last 30-60 minutes (approximate, per instance).",
		}),
		delay: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "direct_pixel_since_event_seconds",
			Help:    "Time from the event generation (the bid) to the recorded direct pixel GET.",
			Buckets: []float64{.1, .5, 1, 2, 5, 10, 30, 60, 300, 900, 3600, 14400},
		}),
		seen: newRecentSet(30*time.Minute, 100_000),
	}
	reg.MustRegister(m.requests, m.repeats, m.delay)
	return m
}

func (m *directMetrics) request(method, result, ua string) {
	if m != nil {
		m.requests.WithLabelValues(method, result, ua).Inc()
	}
}

// recorded counts a sent event: its delay since the bid and whether the same
// packed event was recorded before. eventTime is zero when unknown.
func (m *directMetrics) recorded(pixelData []byte, eventTime, now time.Time) {
	if m == nil {
		return
	}
	if !eventTime.IsZero() {
		m.delay.Observe(max(now.Sub(eventTime).Seconds(), 0))
	}
	if m.seen.add(pixelData, now) {
		m.repeats.Inc()
	}
}

// userAgentClass sorts a user agent into browser, server or empty. Push
// networks that fetch images themselves show up as server.
func userAgentClass(ua []byte) string {
	if len(bytes.TrimSpace(ua)) == 0 {
		return "empty"
	}
	lower := bytes.ToLower(ua)
	if !bytes.HasPrefix(lower, []byte("mozilla/")) {
		return "server"
	}
	for _, marker := range serverUAMarkers {
		if bytes.Contains(lower, marker) {
			return "server"
		}
	}
	return "browser"
}

var serverUAMarkers = [][]byte{
	[]byte("bot"), []byte("crawl"), []byte("spider"), []byte("headless"),
	[]byte("preview"), []byte("http-client"), []byte("fetch"),
}

// recentSet remembers keys for one to two windows: keys go into the current
// generation, which becomes the previous one when the window ends or it holds
// limit keys; after two windows without a rotation both are dropped. Shards
// rotate lazily on access. It is sharded so concurrent pixels do not share one lock.
type recentSet struct {
	seed   maphash.Seed
	window time.Duration
	limit  int
	shards [16]recentShard
}

type recentShard struct {
	mu        sync.Mutex
	cur, prev map[uint64]struct{}
	started   time.Time
}

func newRecentSet(window time.Duration, limit int) *recentSet {
	return &recentSet{seed: maphash.MakeSeed(), window: window, limit: max(limit/16, 1)}
}

// add stores key and reports whether it was already there.
func (s *recentSet) add(key []byte, now time.Time) bool {
	h := maphash.Bytes(s.seed, key)
	sh := &s.shards[h%uint64(len(s.shards))]
	sh.mu.Lock()
	defer sh.mu.Unlock()
	switch elapsed := now.Sub(sh.started); {
	case sh.cur == nil || elapsed >= 2*s.window:
		sh.prev, sh.cur, sh.started = nil, make(map[uint64]struct{}), now
	case elapsed >= s.window || len(sh.cur) >= s.limit:
		sh.prev, sh.cur, sh.started = sh.cur, make(map[uint64]struct{}, len(sh.cur)), now
	}
	if _, ok := sh.cur[h]; ok {
		return true
	}
	_, inPrev := sh.prev[h]
	sh.cur[h] = struct{}{}
	return inPrev
}
