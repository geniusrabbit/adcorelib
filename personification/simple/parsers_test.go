package simple

import (
	"context"
	"regexp"
	"sync/atomic"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	"github.com/geniusrabbit/adcorelib/personification/uaparse"
	"github.com/geniusrabbit/udetect"
)

// countingParser returns a fixed result and counts calls.
type countingParser struct {
	res   uaparse.Result
	calls atomic.Int32
}

func (p *countingParser) Parse(string) uaparse.Result {
	p.calls.Add(1)
	return p.res
}

func parsersClient() *SimpleClient {
	return New(
		[]*Item{
			{ID: 1, Name: "Chrome", UAPattern: regexp.MustCompile(`Chrome`)},
			{ID: 2, Name: "Puffin"},
		},
		[]*Item{
			{ID: 10, Name: "Android", UAPattern: regexp.MustCompile(`Android`)},
			{ID: 11, Name: "BlackBerry"},
		},
	)
}

const uaUnknownBrowser = "Mozilla/5.0 (Linux; Android 13) AppleWebKit/537.36 (KHTML, like Gecko) Puffin/10.0 Chrome/120.0.0.0 Mobile Safari/537.36"

// unknownPrimary is a primary parser that knows the OS but names a browser
// the catalog does not have, so the tests do not depend on what a real
// parser library recognises.
var unknownPrimary = uaparse.ParserFunc(func(ua string) uaparse.Result {
	if ua == "" {
		return uaparse.Result{}
	}
	return uaparse.Result{BrowserName: "Weird", OSName: "Android"}
})

func detectWith(t *testing.T, c *SimpleClient, ua string) *udetect.Device {
	t.Helper()
	resp, err := c.Detect(context.Background(), &udetect.Request{UA: ua})
	require.NoError(t, err)
	return resp.Device
}

func TestFallbackParserRunsBeforePatterns(t *testing.T) {
	c := parsersClient()
	fb := &countingParser{res: uaparse.Result{BrowserName: "Puffin", BrowserVersion: "10.0", Make: "CloudMosa", Model: "Puffin Phone"}}
	c.SetUAParsers(unknownPrimary, fb)

	d := detectWith(t, c, uaUnknownBrowser)
	require.Equal(t, int32(1), fb.calls.Load())
	require.Equal(t, uint64(2), d.Browser.ID, "the fallback family wins over the generic Chrome pattern")
	require.Equal(t, "Puffin", d.Browser.Name)
	require.Equal(t, "10.0", d.Browser.Version)
	require.Equal(t, uint(10), d.OS.ID, "the OS was resolved by name, the fallback does not replace it")
	require.Equal(t, "CloudMosa", d.Make, "make and model from the fallback when the primary had none")
}

func TestFallbackParserSkipped(t *testing.T) {
	c := parsersClient()
	fb := &countingParser{res: uaparse.Result{BrowserName: "Puffin"}}
	c.SetUAParsers(nil, fb)

	// Both families resolved by name: no fallback call
	detectWith(t, c, "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36")
	// Bots and empty UAs never reach the fallback
	detectWith(t, c, "python-requests/2.31.0")
	detectWith(t, c, "")
	require.Zero(t, fb.calls.Load())
}

func TestFallbackParserUnknownFamilyFallsThroughToPatterns(t *testing.T) {
	c := parsersClient()
	c.SetUAParsers(unknownPrimary, &countingParser{res: uaparse.Result{BrowserName: "Not In Catalog"}})
	d := detectWith(t, c, uaUnknownBrowser)
	require.Equal(t, uint64(1), d.Browser.ID, "the catalog pattern still applies")
}

func TestFallbackParserBot(t *testing.T) {
	c := parsersClient()
	c.SetUAParsers(nil, &countingParser{res: uaparse.Result{Bot: true}})
	d := detectWith(t, c, "SomeCrawler/1.0 (+https://example.com/bot)")
	require.Equal(t, int8(1), d.Browser.IsRobot)
}

// The primary parser is replaceable without touching the detector logic.
func TestPrimaryParserReplaceable(t *testing.T) {
	c := parsersClient()
	c.SetUAParsers(uaparse.ParserFunc(func(string) uaparse.Result {
		return uaparse.Result{BrowserName: "Puffin", OSName: "BlackBerry", DeviceType: udetect.DeviceTypePhone}
	}), nil)
	d := detectWith(t, c, "anything")
	require.Equal(t, uint64(2), d.Browser.ID)
	require.Equal(t, uint(11), d.OS.ID)
	require.Equal(t, udetect.DeviceTypePhone, d.DeviceType)

	// nil primary keeps mileusna
	c.SetUAParsers(nil, nil)
	d = detectWith(t, c, "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36")
	require.Equal(t, uint64(1), d.Browser.ID)
}

func TestResolveMetrics(t *testing.T) {
	c := parsersClient()
	reg := prometheus.NewRegistry()
	require.NoError(t, c.SetMetrics(reg))
	require.NoError(t, c.SetMetrics(reg), "registering twice reuses the collector")
	fb := &countingParser{res: uaparse.Result{BrowserName: "Puffin"}}
	c.SetUAParsers(unknownPrimary, fb)
	detectWith(t, c, uaUnknownBrowser) // browser: fallback_parser, os: name

	fb.res = uaparse.Result{}
	detectWith(t, c, uaUnknownBrowser)       // browser: pattern (Chrome), os: name
	detectWith(t, c, "Mozilla/5.0 (Weird)")  // browser: miss, os: name
	detectWith(t, c, "python-requests/2.31") // bot: browser miss, os: name

	count := func(axis, step string) float64 {
		return counterValue(t, reg, axis, step)
	}
	require.Equal(t, 1.0, count("browser", "fallback_parser"))
	require.Equal(t, 1.0, count("browser", "pattern"))
	require.Equal(t, 2.0, count("browser", "miss"))
	require.Equal(t, 4.0, count("os", "name"))
	require.Equal(t, 0.0, count("os", "miss"))
}

// counterValue reads person_detect_resolve_total{axis, step} from reg.
func counterValue(t *testing.T, reg *prometheus.Registry, axis, step string) float64 {
	t.Helper()
	families, err := reg.Gather()
	require.NoError(t, err)
	for _, f := range families {
		if f.GetName() != "person_detect_resolve_total" {
			continue
		}
		for _, m := range f.GetMetric() {
			labels := map[string]string{}
			for _, l := range m.GetLabel() {
				labels[l.GetName()] = l.GetValue()
			}
			if labels["axis"] == axis && labels["step"] == step {
				return m.GetCounter().GetValue()
			}
		}
	}
	return 0
}
