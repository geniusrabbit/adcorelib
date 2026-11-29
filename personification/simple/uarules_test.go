package simple

import (
	"context"
	"regexp"
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

func rulesClient() *SimpleClient {
	return New(
		[]*Item{
			{ID: 1, Name: "Chrome"},
			{ID: 2, Name: "Android WebView"},
			{ID: 3, Name: "Whale"},
			{ID: 4, Name: "Coc Coc"},
			{ID: 5, Name: "Amazon Silk"},
			{ID: 6, Name: "Samsung Browser"},
			{ID: 7, Name: "Opera Mini", UAPattern: regexp.MustCompile(`Opera Mini`)},
		},
		[]*Item{
			{ID: 10, Name: "Android"},
			{ID: 11, Name: "Linux"},
			{ID: 12, Name: "Tizen"},
			{ID: 13, Name: "webOS"},
			{ID: 14, Name: "Fire OS"},
			{ID: 15, Name: "Android TV"},
			{ID: 16, Name: "tvOS"},
			{ID: 17, Name: "PlayStation"},
			{ID: 18, Name: "KaiOS", UAPattern: regexp.MustCompile(`KAIOS`)},
			{ID: 19, Name: "Windows"},
			{ID: 20, Name: "Weird OS", UAPattern: regexp.MustCompile(`WeirdOS`)},
		},
	)
}

func TestUARules(t *testing.T) {
	tests := []struct {
		name    string
		ua      string
		os      uint
		browser uint64
		dt      udetect.DeviceType
	}{
		{"android webview", "Mozilla/5.0 (Linux; Android 13; Pixel 7 Build/TQ3A; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/120.0.6099.230 Mobile Safari/537.36", 10, 2, udetect.DeviceTypeMobile},
		{"android chrome phone", "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Mobile Safari/537.36", 10, 1, udetect.DeviceTypeMobile},
		{"android chrome tablet", "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36", 10, 1, udetect.DeviceTypeTablet},
		{"samsung tablet", "Mozilla/5.0 (Linux; Android 13; SM-X700) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/23.0 Chrome/115.0.0.0 Safari/537.36", 10, 6, udetect.DeviceTypeTablet},
		{"dalvik in-app stays mobile", "Dalvik/2.1.0 (Linux; U; Android 11; SM-G991B Build/RP1A.200720.012)", 10, 0, udetect.DeviceTypeMobile},
		{"whale", "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36 Whale/3.24.0.0", 10, 3, udetect.DeviceTypeMobile},
		{"coc coc", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) coc_coc_browser/120.0.0 Chrome/120.0.0.0 Safari/537.36", 19, 4, udetect.DeviceTypePC},
		{"tizen tv", "Mozilla/5.0 (SMART-TV; LINUX; Tizen 6.0) AppleWebKit/537.36 (KHTML, like Gecko) 76.0.3809.146/6.0 TV Safari/537.36", 12, 0, udetect.DeviceTypeTV},
		{"webos tv", "Mozilla/5.0 (Web0S; Linux/SmartTV) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/79.0.3945.79 Safari/537.36 WebAppManager", 13, 1, udetect.DeviceTypeTV},
		{"fire tv", "Mozilla/5.0 (Linux; Android 9; AFTKA Build/PS7633) AppleWebKit/537.36 (KHTML, like Gecko) Silk/112.5.1 like Chrome/112.0.5615.213 Safari/537.36", 14, 5, udetect.DeviceTypeSetTopBox},
		{"android tv", "Mozilla/5.0 (Linux; Android 12; BRAVIA 4K VH2 Build/STT1.211025.001.Z4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36", 15, 1, udetect.DeviceTypeTV},
		{"apple tv", "AppleCoreMedia/1.0.0.21J354 (Apple TV; U; CPU OS 17_0 like Mac OS X; en_us) AppleTV/17.0", 16, 0, udetect.DeviceTypeSetTopBox},
		{"roku", "Roku/DVP-12.5 (12.5.0.4174-46)", 0, 0, udetect.DeviceTypeSetTopBox},
		{"chromecast", "Mozilla/5.0 (X11; Linux armv7l) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36 CrKey/1.56.500000", 11, 0, udetect.DeviceTypeSetTopBox},
		{"playstation", "Mozilla/5.0 (PlayStation; PlayStation 5/6.50) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.4 Safari/605.1.15", 17, 0, udetect.DeviceTypeSetTopBox},
		{"kaios", "Mozilla/5.0 (Mobile; LYF/F300B/LYF-F300B-001-01-15-130718-i;Android; rv:48.0) Gecko/48.0 Firefox/48.0 KAIOS/2.5", 18, 0, udetect.DeviceTypeMobile},
		{"ua pattern fallback", "Mozilla/5.0 (WeirdOS 3; Mobile) Gecko/1.0", 20, 0, udetect.DeviceTypeMobile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := rulesClient().Detect(context.Background(), &udetect.Request{UA: tt.ua})
			require.NoError(t, err)
			d := resp.Device
			require.Equal(t, tt.os, d.OS.ID, "os %q", d.OS.Name)
			require.Equal(t, tt.browser, d.Browser.ID, "browser %q", d.Browser.Name)
			require.Equal(t, tt.dt, d.DeviceType)
		})
	}
}

func TestBotUA(t *testing.T) {
	for _, ua := range []string{
		"python-requests/2.31.0",
		"Go-http-client/1.1",
		"curl/8.4.0",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (compatible; Baiduspider/2.0; +http://www.baidu.com/search/spider.html)",
		"Apache-HttpClient/4.5.13 (Java/17.0.2)",
	} {
		resp, err := rulesClient().Detect(context.Background(), &udetect.Request{UA: ua})
		require.NoError(t, err)
		require.Equal(t, int8(1), resp.Device.Browser.IsRobot, ua)
	}
	for _, ua := range []string{
		"",
		"okhttp/4.12.0",
		"Dalvik/2.1.0 (Linux; U; Android 11; SM-G991B Build/RP1A.200720.012)",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
	} {
		resp, err := rulesClient().Detect(context.Background(), &udetect.Request{UA: ua})
		require.NoError(t, err)
		require.Equal(t, int8(0), resp.Device.Browser.IsRobot, ua)
	}
}

func TestLookupIndexFirstNameWins(t *testing.T) {
	c := New([]*Item{{ID: 1, Name: "Chrome"}, {ID: 2, Name: "chrome"}}, nil)
	id, _ := c.browserGet("CHROME", "")
	require.Equal(t, uint(1), id)

	// A zero client has an empty catalog
	var zero SimpleClient
	id, _ = zero.browserGet("edge", "")
	require.Zero(t, id)

	// SetCatalog swaps the lists
	c.SetCatalog([]*Item{{ID: 3, Name: "Edge"}}, nil)
	id, _ = c.browserGet("edge", "")
	require.Equal(t, uint(3), id)
}

func TestWebViewFlag(t *testing.T) {
	for ua, want := range map[string]bool{
		"Mozilla/5.0 (Linux; Android 13; Pixel 7 Build/TQ3A; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/120.0 Mobile Safari/537.36": true,
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148":                                     true,
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 [FBAN/FBIOS;FBAV/450.0]":           true,
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1":           false,
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/120.0 Mobile/15E148 Safari/604.1":            false,
		"Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Mobile Safari/537.36":                                  false,
	} {
		resp, err := rulesClient().Detect(context.Background(), &udetect.Request{UA: ua})
		require.NoError(t, err)
		require.Equal(t, b2i[int8](want), resp.Device.Browser.IsWebView, ua)
	}
	resp, _ := rulesClient().Detect(context.Background(), &udetect.Request{
		UA:          "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 Chrome/124.0 Mobile Safari/537.36",
		ClientHints: &udetect.ClientHints{Brands: []udetect.BrandVersion{{Brand: "Android WebView", Version: "124"}}},
	})
	require.Equal(t, int8(1), resp.Device.Browser.IsWebView)
}
