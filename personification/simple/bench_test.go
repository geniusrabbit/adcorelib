package simple

import (
	"context"
	"testing"

	"github.com/geniusrabbit/udetect"
)

func BenchmarkDetectChromeWindows(b *testing.B) {
	c := rulesClient()
	req := &udetect.Request{UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = c.Detect(context.Background(), req)
	}
}

func BenchmarkApplyUARules(b *testing.B) {
	ua := "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Mobile Safari/537.36"
	b.ReportAllocs()
	for b.Loop() {
		d := detected{osName: "Android", deviceType: udetect.DeviceTypeMobile}
		applyUARules(&d, ua)
		_ = isBotUA(ua)
	}
}
