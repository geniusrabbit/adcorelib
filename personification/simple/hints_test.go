package simple

import (
	"context"
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

const (
	uaChromeWin    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	uaChromeMac    = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	uaChromeAndroK = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Mobile Safari/537.36"
	uaChromeAndroT = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
)

func hintsClient() *SimpleClient {
	return New(
		[]*Item{
			{ID: 1, Name: "Chrome", Versions: []*VersionItem{{ID: 124, Min: ver("124.0"), Max: ver("125.0")}}},
			{ID: 2, Name: "Edge"},
			{ID: 3, Name: "Brave"},
			{ID: 4, Name: "Android WebView"},
			{ID: 5, Name: "YaBrowser"},
		},
		[]*Item{
			{ID: 10, Name: "Windows", Versions: []*VersionItem{
				{ID: 1010, Min: ver("10.0"), Max: ver("11.0")},
				{ID: 1011, Min: ver("11.0"), Max: ver("12.0")},
			}},
			{ID: 20, Name: "macOS", Versions: []*VersionItem{
				{ID: 2014, Min: ver("14.0"), Max: ver("15.0")},
			}},
			{ID: 30, Name: "Android", Versions: []*VersionItem{
				{ID: 3010, Min: ver("10.0"), Max: ver("11.0")},
				{ID: 3014, Min: ver("14.0"), Max: ver("15.0")},
			}},
			{ID: 40, Name: "Linux"},
		},
	)
}

func boolp(v bool) *bool { return &v }

func detect(t *testing.T, ua string, ch *udetect.ClientHints) *udetect.Device {
	t.Helper()
	resp, err := hintsClient().Detect(context.Background(), &udetect.Request{UA: ua, ClientHints: ch})
	require.NoError(t, err)
	return resp.Device
}

func TestDetectWithoutHintsUsesUA(t *testing.T) {
	d := detect(t, uaChromeWin, nil)
	require.Equal(t, uint(10), d.OS.ID)
	require.Equal(t, uint(1010), d.OS.VersionID, "frozen UA reports Windows 10")
	require.Equal(t, uint64(1), d.Browser.ID)
}

func TestDetectWindows11FromPlatformVersion(t *testing.T) {
	d := detect(t, uaChromeWin, &udetect.ClientHints{Platform: "Windows", PlatformVersion: "15.0.0"})
	require.Equal(t, uint(10), d.OS.ID)
	require.Equal(t, uint(1011), d.OS.VersionID)
	require.Equal(t, "11.0", d.OS.Version)

	d = detect(t, uaChromeWin, &udetect.ClientHints{Platform: "Windows", PlatformVersion: "10.0.0"})
	require.Equal(t, uint(1010), d.OS.VersionID)
}

func TestDetectMacOSVersionFromHints(t *testing.T) {
	d := detect(t, uaChromeMac, &udetect.ClientHints{Platform: "macOS", PlatformVersion: "14.4.1"})
	require.Equal(t, uint(20), d.OS.ID)
	require.Equal(t, uint(2014), d.OS.VersionID)

	// Platform without version keeps the UA version of the same family
	d = detect(t, uaChromeMac, &udetect.ClientHints{Platform: "macOS"})
	require.Equal(t, "10.15.7", d.OS.Version)
}

func TestDetectAndroidVersionAndTablet(t *testing.T) {
	d := detect(t, uaChromeAndroK, &udetect.ClientHints{Platform: "Android", PlatformVersion: "14.0.0", Mobile: boolp(true), Model: "Pixel 8"})
	require.Equal(t, uint(3014), d.OS.VersionID)
	require.Equal(t, udetect.DeviceTypePhone, d.DeviceType)
	require.Equal(t, "Pixel 8", d.Model)

	d = detect(t, uaChromeAndroT, &udetect.ClientHints{Platform: "Android", Mobile: boolp(false)})
	require.Equal(t, udetect.DeviceTypeTablet, d.DeviceType, "?0 on Android is a tablet")
	require.Empty(t, d.Model, "reduced UA model K is dropped")
}

func TestDetectBrowserFromBrands(t *testing.T) {
	tests := []struct {
		name   string
		brands []udetect.BrandVersion
		id     uint64
		verID  uint64
	}{
		{"chrome", []udetect.BrandVersion{{Brand: "Chromium", Version: "124"}, {Brand: "Google Chrome", Version: "124"}, {Brand: "Not-A.Brand", Version: "99"}}, 1, 124},
		{"edge", []udetect.BrandVersion{{Brand: "Microsoft Edge", Version: "124"}, {Brand: "Chromium", Version: "124"}, {Brand: "Not A(Brand", Version: "24"}}, 2, 0},
		{"brave", []udetect.BrandVersion{{Brand: "Brave", Version: "124"}, {Brand: "Chromium", Version: "124"}, {Brand: "Not:A-Brand", Version: "8"}}, 3, 0},
		{"webview", []udetect.BrandVersion{{Brand: "Android WebView", Version: "124"}, {Brand: "Chromium", Version: "124"}}, 4, 0},
		{"yandex", []udetect.BrandVersion{{Brand: "Chromium", Version: "122"}, {Brand: "Not(A:Brand", Version: "24"}, {Brand: "YaBrowser", Version: "24.4"}}, 5, 0},
		{"unknown brand falls back to UA", []udetect.BrandVersion{{Brand: "Not)A;Brand", Version: "8"}, {Brand: "Foo", Version: "1"}}, 1, 124},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := detect(t, uaChromeWin, &udetect.ClientHints{Brands: tt.brands})
			require.Equal(t, tt.id, d.Browser.ID)
			require.Equal(t, tt.verID, d.Browser.VersionID)
		})
	}
}

func TestDetectPlatformWithoutUA(t *testing.T) {
	// In-app / RTB traffic: no UA, SDK fields only
	d := detect(t, "", &udetect.ClientHints{Platform: "android", PlatformVersion: "14"})
	require.Equal(t, uint(30), d.OS.ID)
	require.Equal(t, uint(3014), d.OS.VersionID)
}

func TestPlatformVersionWindows(t *testing.T) {
	for in, want := range map[string]string{"0.1.0": "6.1", "0.2.0": "6.2", "0.3.0": "6.3", "1.0.0": "10.0", "10.0.0": "10.0", "13.0.0": "11.0", "19.0.0": "11.0"} {
		require.Equal(t, want, platformVersion("Windows", in), in)
	}
	require.Equal(t, "14.4", platformVersion("macOS", "14.4"))
}

func TestMobileHintDeviceType(t *testing.T) {
	for _, tt := range []struct {
		name   string
		dt     udetect.DeviceType
		os     string
		mobile bool
		want   udetect.DeviceType
	}{
		{"?1 on an unknown device is a phone", udetect.DeviceTypeUnknown, "", true, udetect.DeviceTypePhone},
		{"?1 refines a generic mobile", udetect.DeviceTypeMobile, "Android", true, udetect.DeviceTypePhone},
		{"?1 keeps a tablet", udetect.DeviceTypeTablet, "Android", true, udetect.DeviceTypeTablet},
		{"?1 does not make Windows a phone", udetect.DeviceTypePC, "Windows", true, udetect.DeviceTypePC},
		{"?1 does not make macOS a phone", udetect.DeviceTypeUnknown, "macOS", true, udetect.DeviceTypePC},
		{"?1 on a PC UA with an unknown OS is a phone", udetect.DeviceTypePC, "", true, udetect.DeviceTypePhone},
		{"?0 on Android is a tablet", udetect.DeviceTypePhone, "Android", false, udetect.DeviceTypeTablet},
		{"?0 on an unknown device is a PC", udetect.DeviceTypeUnknown, "", false, udetect.DeviceTypePC},
		{"TV is kept", udetect.DeviceTypeTV, "Tizen", true, udetect.DeviceTypeTV},
	} {
		require.Equal(t, tt.want, deviceTypeFromMobileHint(tt.dt, tt.os, tt.mobile), tt.name)
	}
}

func TestWindowsWithMobileHintStaysPC(t *testing.T) {
	d := detect(t, uaChromeWin, &udetect.ClientHints{Mobile: boolp(true)})
	require.Equal(t, udetect.DeviceTypePC, d.DeviceType)
}
