package simple

import (
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

const (
	uaGSAiOS     = "Mozilla/5.0 (iPhone; CPU iPhone OS 27_2_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) GSA/448.4.1021463781 Mobile/15E148 Safari/604.1"
	uaGSAAndroid = "Mozilla/5.0 (Linux; Android 10; K; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/158.0.8127.86 Mobile Safari/537.36 GSA/16.42.38.sa.arm64"
)

func safariCatalog(extra ...*Item) *SimpleClient {
	browsers := append([]*Item{
		{ID: 3, Name: "Mobile Safari", Versions: []*VersionItem{
			{ID: 326, Min: ver("26.0"), Max: ver("27.0")},
			{ID: 327, Min: ver("27.0"), Max: ver("28.0")},
		}},
		{ID: 12, Name: "Android WebView", Versions: []*VersionItem{
			{ID: 1250, Min: ver("150.0"), Max: ver("160.0")},
		}},
		{ID: 2, Name: "Safari"},
	}, extra...)
	return New(browsers, []*Item{{ID: 32, Name: "iOS"}, {ID: 33, Name: "Android"}})
}

// Without a Google App family the iOS app resolves to Mobile Safari with the
// iOS version, not the WebKit build 604 from "Safari/604.1".
func TestGoogleAppIOSFallsBackToMobileSafari(t *testing.T) {
	d := detectFamilies(t, safariCatalog(), &udetect.Request{UA: uaGSAiOS})
	require.Equal(t, uint64(3), d.Browser.ID)
	require.Equal(t, uint64(327), d.Browser.VersionID)
	require.Equal(t, "Mobile Safari", d.Browser.Name)
	require.Equal(t, "27.2.1", d.Browser.Version)
	require.Equal(t, uint(32), d.OS.ID)
	require.Equal(t, udetect.DeviceTypePhone, d.DeviceType)
}

func TestGoogleAppAndroidFallsBackToWebView(t *testing.T) {
	d := detectFamilies(t, safariCatalog(), &udetect.Request{UA: uaGSAAndroid})
	require.Equal(t, uint64(12), d.Browser.ID)
	require.Equal(t, uint64(1250), d.Browser.VersionID)
	require.Equal(t, "158.0.8127.86", d.Browser.Version)
	require.Equal(t, int8(1), d.Browser.IsWebView)
}

// With a Google App family in the catalog the app is its own browser,
// with the app version.
func TestGoogleAppFamily(t *testing.T) {
	c := safariCatalog(&Item{ID: 50, Name: "Google App", Versions: []*VersionItem{
		{ID: 5440, Min: ver("440.0"), Max: ver("450.0")},
	}})
	d := detectFamilies(t, c, &udetect.Request{UA: uaGSAiOS})
	require.Equal(t, uint64(50), d.Browser.ID)
	require.Equal(t, uint64(5440), d.Browser.VersionID)
	require.Equal(t, "Google App", d.Browser.Name)
	require.Equal(t, "448.4", d.Browser.Version)
}

// The fallback version belongs to the rule's fallback only: other rules keep
// their own version for the parser-name fallback.
func TestFallbackVersionNotLeaked(t *testing.T) {
	c := New([]*Item{{ID: 1, Name: "Chrome", Versions: []*VersionItem{{ID: 130, Min: ver("130.0"), Max: ver("131.0")}}}}, nil)
	d := detectFamilies(t, c, &udetect.Request{UA: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/130.0.6723.90 Mobile/15E148 Safari/604.1"})
	require.Equal(t, uint64(1), d.Browser.ID, "Chrome iOS falls back to Chrome")
	require.Equal(t, uint64(130), d.Browser.VersionID, "with the CriOS version")
}
