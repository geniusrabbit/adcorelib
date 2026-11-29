package simple

import (
	"context"
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

func mustMatcher(t testing.TB, exp string) Matcher {
	t.Helper()
	m, err := NewMatcher(exp)
	require.NoError(t, err)
	return m
}

func testDevices(t testing.TB) *DeviceCatalog {
	return NewDeviceCatalog(
		[]*DeviceMaker{
			{Codename: "apple", Name: "Apple Inc.", Match: mustMatcher(t, `$re$(?i)\bApple\b|iPhone|iPad`)},
			{Codename: "samsung", Name: "Samsung Electronics", Match: mustMatcher(t, `$re$(?i)\bSamsung\b|\bGalaxy\b|^SM-`)},
			{Codename: "google", Name: "Google LLC", Match: mustMatcher(t, `$re$(?i)\bGoogle\b|\bPixel\b`)},
			{Codename: "xiaomi", Name: "Xiaomi Corporation", Match: mustMatcher(t, `$re$(?i)\bXiaomi\b|\bMi\b|\bRedmi\b|\bPoco\b`)},
			{Codename: "microsoft", Name: "Microsoft", Match: mustMatcher(t, `$re$(?i)\bMicrosoft\b|\bSurface\b`)},
		},
		[]*DeviceModel{
			{ID: 1, Codename: "iphone", Maker: "apple", Type: udetect.DeviceTypePhone, Match: mustMatcher(t, `$re$(?i)\biPhone`)},
			{ID: 2, Codename: "ipad", Maker: "apple", Type: udetect.DeviceTypeTablet, Match: mustMatcher(t, `$re$(?i)\biPad\b`)},
			{ID: 3, Codename: "pixel", Maker: "google", Type: udetect.DeviceTypePhone, Match: mustMatcher(t, `$re$(?i)\bPixel\b`)},
			{ID: 31, ParentID: 3, Codename: "pixel_1", Maker: "google", Type: udetect.DeviceTypePhone, Match: mustMatcher(t, `$re$(?i)Pixel 1\b`)},
			{ID: 37, ParentID: 3, Codename: "pixel_7", Maker: "google", Type: udetect.DeviceTypePhone, Match: mustMatcher(t, `$re$(?i)Pixel 7\b`)},
			{ID: 20, Codename: "ipad_air", ParentID: 2, Maker: "apple", Type: udetect.DeviceTypeTablet, Match: mustMatcher(t, `$re$(?i)iPad Air\b`)},
			{ID: 21, Codename: "ipad_air_2", ParentID: 2, Maker: "apple", Type: udetect.DeviceTypeTablet, Match: mustMatcher(t, `$re$(?i)iPad Air 2\b`)},
		},
	)
}

func TestNewMatcher(t *testing.T) {
	_, err := NewMatcher("")
	require.ErrorIs(t, err, ErrEmptyMatch)
	_, err = NewMatcher("$re$(")
	require.Error(t, err)

	m := mustMatcher(t, "Huawei")
	require.Positive(t, m.matchLen("HUAWEI P30"))
	require.Zero(t, m.matchLen("Honor"))

	m = mustMatcher(t, "$wc$SM-G9*B")
	require.Positive(t, m.matchLen("sm-g991b"))
	require.Zero(t, m.matchLen("SM-A515F"))
}

func TestDeviceCatalogDetect(t *testing.T) {
	c := testDevices(t)
	tests := []struct {
		name, make, model string
		modelID           uint
		maker             string
	}{
		{"pixel 7 child beats root", "", "Pixel 7", 37, "google"},
		{"pixel 10 is not pixel 1", "", "Pixel 10", 3, "google"},
		{"ipad air 2 longest match", "Apple", "iPad Air 2", 21, "apple"},
		{"iphone hw string", "Apple", "iPhone15,2", 1, "apple"},
		{"samsung code: maker only", "", "SM-S918B", 0, "samsung"},
		{"rtb make only", "Samsung", "", 0, "samsung"},
		{"microsoft is not xiaomi", "Microsoft", "", 0, "microsoft"},
		{"unknown", "Acme", "X1", 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := c.Detect(tt.make, tt.model)
			var id uint
			if got.model != nil {
				id = got.model.ID
			}
			require.Equal(t, tt.modelID, id)
			maker := ""
			if got.maker != nil {
				maker = got.maker.Codename
			}
			require.Equal(t, tt.maker, maker)
		})
	}
}

func TestDetectSetsDeviceID(t *testing.T) {
	c := rulesClient()
	c.SetDevices(testDevices(t))

	resp, err := c.Detect(context.Background(), &udetect.Request{
		UA: "Mozilla/5.0 (Linux; Android 14; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Mobile Safari/537.36",
	})
	require.NoError(t, err)
	require.Equal(t, uint(37), resp.Device.ID)
	require.Equal(t, "Google LLC", resp.Device.Make)

	// iPhone UA has no generation: the series root
	resp, _ = c.Detect(context.Background(), &udetect.Request{
		UA: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
	})
	require.Equal(t, uint(1), resp.Device.ID)

	// RTB make/model via hints; catalog type turns a "mobile" iPad into a tablet
	resp, _ = c.Detect(context.Background(), &udetect.Request{
		UA:          "Dalvik/2.1.0 (Linux; U; Android 11)",
		ClientHints: &udetect.ClientHints{Make: "Apple", Model: "iPad Air"},
	})
	require.Equal(t, uint(20), resp.Device.ID)
	require.Equal(t, "Apple", resp.Device.Make, "reported make is kept")
	require.Equal(t, udetect.DeviceTypeTablet, resp.Device.DeviceType)

	// Without a device catalog nothing is set
	c.SetDevices(nil)
	resp, _ = c.Detect(context.Background(), &udetect.Request{UA: "Mozilla/5.0 (Linux; Android 14; Pixel 7) AppleWebKit/537.36 Chrome/124.0 Mobile Safari/537.36"})
	require.Zero(t, resp.Device.ID)
}

func TestSeriesOf(t *testing.T) {
	c := NewDeviceCatalog(nil, []*DeviceModel{
		{ID: 1}, {ID: 2, ParentID: 1}, {ID: 3, ParentID: 2}, {ID: 4, ParentID: 99},
		{ID: 5, ParentID: 6}, {ID: 6, ParentID: 5}, // cycle
	})
	require.Zero(t, c.SeriesOf(1))
	require.Equal(t, uint(1), c.SeriesOf(2))
	require.Equal(t, uint(1), c.SeriesOf(3), "nested model resolves to the root")
	require.Zero(t, c.SeriesOf(4), "missing parent: treated as a root")
	_ = c.SeriesOf(5) // a cycle must terminate
	var nilCat *DeviceCatalog
	require.Zero(t, nilCat.SeriesOf(2))
}

func TestDetectSetsSeriesID(t *testing.T) {
	c := rulesClient()
	c.SetDevices(testDevices(t))
	resp, _ := c.Detect(context.Background(), &udetect.Request{UA: "Mozilla/5.0 (Linux; Android 14; Pixel 7) AppleWebKit/537.36 Chrome/124.0 Mobile Safari/537.36"})
	require.Equal(t, uint(37), resp.Device.ID)
	require.Equal(t, uint(3), resp.Device.SeriesID)
}
