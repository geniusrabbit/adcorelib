package simple

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/geniusrabbit/adcorelib/personification/uaparse/uap"
	"github.com/geniusrabbit/udetect"
)

func benchClientWithUAP(b *testing.B, cacheSize int) *SimpleClient {
	b.Helper()
	c := New(
		[]*Item{{ID: 1, Name: "Chrome"}, {ID: 2, Name: "Samsung Internet"}, {ID: 3, Name: "Mobile Safari"}},
		[]*Item{{ID: 10, Name: "Android"}, {ID: 11, Name: "iOS"}, {ID: 12, Name: "Windows"}},
	)
	fb, err := uap.New(cacheSize)
	if err != nil {
		b.Fatal(err)
	}
	c.SetUAParsers(nil, fb)
	return c
}

// A UA whose browser the primary parser resolves: the fallback is not called.
func BenchmarkDetectWithFallbackNotNeeded(b *testing.B) {
	c := benchClientWithUAP(b, 1000)
	req := &udetect.Request{UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"}
	for b.Loop() {
		_, _ = c.Detect(context.Background(), req)
	}
}

// A UA the primary parser misses, served from the fallback cache.
func BenchmarkDetectWithFallbackCached(b *testing.B) {
	c := benchClientWithUAP(b, 1000)
	req := &udetect.Request{UA: "Mozilla/5.0 (X11; FooOS 1.0) BarBrowser/2.0"}
	for b.Loop() {
		_, _ = c.Detect(context.Background(), req)
	}
}

// Every UA new: the full uap-core parse on each call.
func BenchmarkDetectWithFallbackUncached(b *testing.B) {
	c := benchClientWithUAP(b, 1)
	uas := []string{"Mozilla/5.0 (X11; FooOS 1.0) BarBrowser/2.0", "Mozilla/5.0 (X11; FooOS 2.0) BazBrowser/3.0"}
	i := 0
	for b.Loop() {
		_, _ = c.Detect(context.Background(), &udetect.Request{UA: uas[i%2]})
		i++
	}
}

func TestUAPStartupCost(t *testing.T) {
	if testing.Short() {
		t.Skip("measures startup")
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	p, err := uap.New(1)
	if err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	runtime.GC()
	runtime.ReadMemStats(&after)
	t.Logf("uap.New: %v, heap +%.1f MiB", elapsed, float64(after.HeapAlloc-before.HeapAlloc)/(1<<20))
	runtime.KeepAlive(p)
}
