package uap

import (
	"sync"
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

var (
	sharedOnce sync.Once
	shared     *Parser
)

// parser compiles the uap-core regexes once for the package tests.
func parser(t testing.TB) *Parser {
	sharedOnce.Do(func() {
		var err error
		shared, err = New(100)
		require.NoError(t, err)
	})
	return shared
}

func TestParseMapsToCatalogNames(t *testing.T) {
	p := parser(t)
	for _, tt := range []struct {
		ua, browser, browserVer, os, osVer, make, model string
		dt                                              udetect.DeviceType
	}{
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1",
			"Mobile Safari", "18.1", "iOS", "18.1", "Apple", "iPhone", udetect.DeviceTypePhone},
		{"Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36",
			"Samsung Internet", "26.0", "Android", "14", "Samsung", "SM-S918B", udetect.DeviceTypeUnknown},
		{"Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
			"Chrome", "131.0.0", "Android", "10", "", "", udetect.DeviceTypeUnknown},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15",
			"Safari", "18.1", "macOS", "10.15.7", "Apple", "Mac", udetect.DeviceTypePC},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/130.0.6723.90 Mobile/15E148 Safari/604.1",
			"Chrome iOS", "130.0.6723", "iOS", "18.0", "Apple", "iPhone", udetect.DeviceTypePhone},
	} {
		r := p.Parse(tt.ua)
		require.Equal(t, tt.browser, r.BrowserName, tt.ua)
		require.Equal(t, tt.browserVer, r.BrowserVersion, tt.ua)
		require.Equal(t, tt.os, r.OSName, tt.ua)
		require.Equal(t, tt.osVer, r.OSVersion, tt.ua)
		require.Equal(t, tt.make, r.Make, tt.ua)
		require.Equal(t, tt.model, r.Model, tt.ua)
		require.Equal(t, tt.dt, r.DeviceType, tt.ua)
		require.False(t, r.Bot, tt.ua)
	}
}

func TestParseBotsAndUnknown(t *testing.T) {
	p := parser(t)
	require.True(t, p.Parse("Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)").Bot)
	r := p.Parse("totally-unknown-client")
	require.Empty(t, r.BrowserName)
	require.Empty(t, r.OSName)
	require.True(t, p.Parse("").IsEmpty())
}

func TestParseCaches(t *testing.T) {
	p := parser(t)
	const ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0"
	before := p.CacheLen()
	first := p.Parse(ua)
	require.Equal(t, before+1, p.CacheLen())
	require.Equal(t, first, p.Parse(ua))
	require.Equal(t, before+1, p.CacheLen(), "a repeated UA is served from the cache")
}

func TestConcurrentParse(t *testing.T) {
	p := parser(t)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 50 {
				_ = p.Parse("Mozilla/5.0 (Windows NT 10.0) Chrome/" + string(rune('0'+(i+j)%10)))
			}
		}()
	}
	wg.Wait()
}

func BenchmarkParseCached(b *testing.B) {
	p := parser(b)
	const ua = "Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36"
	p.Parse(ua)
	b.ResetTimer()
	for b.Loop() {
		p.Parse(ua)
	}
}
