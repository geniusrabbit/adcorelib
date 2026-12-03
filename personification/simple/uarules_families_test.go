package simple

import (
	"context"
	"regexp"
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

// familiesClient mirrors the production catalog names (match_name_exp).
func familiesClient() *SimpleClient {
	return New(
		[]*Item{
			{ID: 1, Name: "Chrome", UAPattern: regexp.MustCompile(`Chrome`)},
			{ID: 2, Name: "Safari", UAPattern: regexp.MustCompile(`Safari`)},
			{ID: 3, Name: "Mobile Safari", UAPattern: regexp.MustCompile(`(?:iPhone|iPad|iPod).*Safari/`)},
			{ID: 4, Name: "Chrome iOS", UAPattern: regexp.MustCompile(`CriOS`)},
			{ID: 5, Name: "Firefox iOS"},
			{ID: 6, Name: "Firefox"},
			{ID: 7, Name: "Edge"},
			{ID: 8, Name: "Yandex Browser", UAPattern: regexp.MustCompile(`YaBrowser`), Versions: []*VersionItem{
				{ID: 824, Min: ver("24.0"), Max: ver("25.0")},
			}},
			{ID: 9, Name: "DuckDuckGo"},
			{ID: 10, Name: "Instagram"},
			{ID: 11, Name: "Facebook"},
			{ID: 12, Name: "Android WebView"},
			{ID: 13, Name: "Samsung Internet"},
			{ID: 14, Name: "UC Browser"},
			{ID: 15, Name: "Opera Mini"},
			{ID: 16, Name: "Opera"},
			{ID: 17, Name: "Chromium"},
		},
		[]*Item{
			{ID: 30, Name: "Windows"},
			{ID: 31, Name: "macOS"},
			{ID: 32, Name: "iOS", Versions: []*VersionItem{
				{ID: 3212, Min: ver("12.0"), Max: ver("13.0")},
				{ID: 3216, Min: ver("16.0"), Max: ver("17.0")},
			}},
			{ID: 33, Name: "Android"},
			{ID: 34, Name: "Linux"},
			{ID: 35, Name: "Ubuntu"},
			{ID: 36, Name: "Chrome OS"},
			{ID: 37, Name: "HarmonyOS"},
		},
	)
}

func detectFamilies(t *testing.T, c *SimpleClient, req *udetect.Request) *udetect.Device {
	t.Helper()
	resp, err := c.Detect(context.Background(), req)
	require.NoError(t, err)
	return resp.Device
}

func TestBrowserFamilyRules(t *testing.T) {
	tests := []struct {
		name    string
		ua      string
		browser uint64
		version string
	}{
		{"ios safari is mobile safari", "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1", 3, "18.1"},
		{"macos safari stays safari", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15", 2, "18.1"},
		{"chrome ios", "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/130.0.6723.90 Mobile/15E148 Safari/604.1", 4, "130.0.6723.90"},
		{"firefox ios", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) FxiOS/132.0 Mobile/15E148 Safari/605.1.15", 5, "132.0"},
		{"edge android", "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36 EdgA/131.0.0.0", 7, "131.0.0.0"},
		{"yandex android", "Mozilla/5.0 (Linux; Android 12; M2101K6G) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.6533.103 YaBrowser/24.7.6.103.00 SA/3 Mobile Safari/537.36", 8, "24.7.6.103.00"},
		{"yandex desktop", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36", 8, "24.12.0.0"},
		{"duckduckgo macos", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Safari/605.1.15 Ddg/17.4", 9, "17.4"},
		{"instagram android webview", "Mozilla/5.0 (Linux; Android 14; Pixel 8 Build/AP2A.240905.003; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.6778.39 Mobile Safari/537.36 Instagram 356.0.0.41.101 Android", 10, "356.0.0.41.101"},
		{"samsung internet", "Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36", 13, "26.0"},
		{"uc mobile", "Mozilla/5.0 (Linux; Android 13; en-US; SM-G988U Build/TP1A.220624.014) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.6312.80 UCMobile/15.0.7.1383 Mobile Safari/537.36", 14, "15.0.7.1383"},
		{"opera mini j2me", "Opera/9.80 (J2ME/MIDP; Opera Mini; U; en) Presto/2.8.119 Version/11.10", 15, ""},
		{"plain android webview", "Mozilla/5.0 (Linux; Android 13; Pixel 7 Build/TQ3A; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/120.0.6099.230 Mobile Safari/537.36", 12, "120.0.6099.230"},
	}
	c := familiesClient()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := detectFamilies(t, c, &udetect.Request{UA: tt.ua})
			require.Equal(t, tt.browser, d.Browser.ID, "browser %q", d.Browser.Name)
			require.Equal(t, tt.version, d.Browser.Version)
		})
	}
}

func TestBrowserRuleFallsBackToParserName(t *testing.T) {
	// A catalog without "Chrome iOS" keeps the mileusna family (Chrome)
	// instead of losing the browser.
	c := New([]*Item{{ID: 1, Name: "Chrome"}, {ID: 2, Name: "Safari"}}, []*Item{{ID: 10, Name: "iOS"}})
	d := detectFamilies(t, c, &udetect.Request{UA: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/130.0.6723.90 Mobile/15E148 Safari/604.1"})
	require.Equal(t, uint64(1), d.Browser.ID)
	require.Equal(t, "Chrome", d.Browser.Name)

	// No Mobile Safari row: iOS Safari stays on Safari
	d = detectFamilies(t, c, &udetect.Request{UA: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1"})
	require.Equal(t, uint64(2), d.Browser.ID)
}

func TestOSFamilyRules(t *testing.T) {
	tests := []struct {
		name      string
		ua        string
		os        uint
		osVersion string
		dt        udetect.DeviceType
	}{
		{"ubuntu", "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0", 35, "", udetect.DeviceTypePC},
		// mileusna reports the architecture as the Linux version
		{"plain linux", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36", 34, "x86_64", udetect.DeviceTypePC},
		{"chrome os", "Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36", 36, "", udetect.DeviceTypePC},
		{"old chrome os", "Mozilla/5.0 (X11; CrOS i686 4319.74.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/29.0.1547.57 Safari/537.36", 36, "", udetect.DeviceTypeUnknown},
		{"harmonyos", "Mozilla/5.0 (Linux; Android 12; HarmonyOS; NOH-AN00; HMSCore 6.13.0.302) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.5735.196 HuaweiBrowser/15.0.4.312 Mobile Safari/537.36", 37, "", udetect.DeviceTypeMobile},
		{"ios app cfnetwork", "MyApp/70 CFNetwork/1410.0.3 Darwin/22.6.0", 32, "16.0", udetect.DeviceTypeUnknown},
		{"ios app token", "ViaFree-DK/3.8.3 (com.MTGx.ViaFree.dk; build:7383; iOS 12.1.0) Alamofire/4.7.0", 32, "12.1.0", udetect.DeviceTypeUnknown},
		{"macos cfnetwork is not ios", "MyApp/1.0 CFNetwork/1410.0.3 Darwin/22.6.0 (x86_64)", 0, "", udetect.DeviceTypeUnknown},
		{"ipad desktop mode", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1", 32, "", udetect.DeviceTypeTablet},
	}
	c := familiesClient()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := detectFamilies(t, c, &udetect.Request{UA: tt.ua})
			require.Equal(t, tt.os, d.OS.ID, "os %q", d.OS.Name)
			require.Equal(t, tt.osVersion, d.OS.Version)
			require.Equal(t, tt.dt, d.DeviceType)
		})
	}

	// iPad desktop mode: the browser is Mobile Safari, not macOS Safari
	d := detectFamilies(t, c, &udetect.Request{UA: tests[len(tests)-1].ua})
	require.Equal(t, uint64(3), d.Browser.ID)
}

func TestPlatformHintKeepsSpecificOS(t *testing.T) {
	c := familiesClient()
	ua := "Mozilla/5.0 (X11; Ubuntu; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	d := detectFamilies(t, c, &udetect.Request{UA: ua, ClientHints: &udetect.ClientHints{Platform: "Linux"}})
	require.Equal(t, uint(35), d.OS.ID, "the Linux hint must not replace Ubuntu")

	d = detectFamilies(t, c, &udetect.Request{UA: ua, ClientHints: &udetect.ClientHints{Platform: "Windows"}})
	require.Equal(t, uint(30), d.OS.ID, "a different family in the hint still wins")
}

func TestChromiumBrandDoesNotOverrideUA(t *testing.T) {
	c := familiesClient()
	brands := []udetect.BrandVersion{{Brand: "Not)A;Brand", Version: "99"}, {Brand: "Chromium", Version: "130"}}

	yandex := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36"
	d := detectFamilies(t, c, &udetect.Request{UA: yandex, ClientHints: &udetect.ClientHints{Brands: brands}})
	require.Equal(t, uint64(8), d.Browser.ID, "a bare Chromium brand must not replace Yandex")

	// With no UA family, Chromium fills the gap
	d = detectFamilies(t, c, &udetect.Request{UA: "", ClientHints: &udetect.ClientHints{Brands: brands}})
	require.Equal(t, uint64(17), d.Browser.ID)

	// A vendor brand still wins over the UA
	d = detectFamilies(t, c, &udetect.Request{UA: yandex, ClientHints: &udetect.ClientHints{
		Brands: append(brands, udetect.BrandVersion{Brand: "Microsoft Edge", Version: "130"}),
	}})
	require.Equal(t, uint64(7), d.Browser.ID)
}

func TestPatternFallbackPrefersSpecificFamily(t *testing.T) {
	// Catalog order puts the generic Chrome pattern first. A UA whose name
	// the catalog does not know must still land on Yandex, with the version
	// read after the matched token.
	c := New([]*Item{
		{ID: 1, Name: "Google Chrome", UAPattern: regexp.MustCompile(`Chrome`)},
		{ID: 2, Name: "Safari Browser", UAPattern: regexp.MustCompile(`Safari`)},
		{ID: 8, Name: "Yandex", UAPattern: regexp.MustCompile(`YaBrowser`), Versions: []*VersionItem{
			{ID: 824, Min: ver("24.0"), Max: ver("25.0")},
		}},
	}, nil)
	d := detectFamilies(t, c, &udetect.Request{UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36"})
	require.Equal(t, uint64(8), d.Browser.ID)
	require.Equal(t, uint64(824), d.Browser.VersionID)
	require.Equal(t, "Yandex", d.Browser.Name)
	require.Equal(t, "24.12.0.0", d.Browser.Version)

	// A plain Chrome UA falls back to Chrome, not Safari
	d = detectFamilies(t, c, &udetect.Request{UA: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"})
	require.Equal(t, uint64(1), d.Browser.ID)
	require.Equal(t, "131.0.0.0", d.Browser.Version)
}

func TestVersionAfter(t *testing.T) {
	for in, want := range map[string]string{
		"/131.0.6778.39 Safari": "131.0.6778.39",
		" 356.0.0.41 Android":   "356.0.0.41",
		"/24.":                  "24",
		"; wv)":                 "",
		"":                      "",
		".5":                    "",
	} {
		require.Equal(t, want, versionAfter(in), in)
	}
}

func TestPrivateBrowsingAndExtensionsCopied(t *testing.T) {
	ext := []udetect.Extension{{Name: "adblock"}}
	d := detectFamilies(t, familiesClient(), &udetect.Request{UA: "curl/8.0", PrivateBrowsing: 1, Extensions: ext})
	require.Equal(t, int8(1), d.Browser.PrivateBrowsing)
	require.Equal(t, ext, d.Browser.Extensions)
}
