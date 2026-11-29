package basefilter

import (
	"testing"

	"github.com/geniusrabbit/adcorelib/admodels/types"
	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

func mustRange(t *testing.T, family uint64, minV, maxV string) VersionRange {
	t.Helper()
	r, err := NewVersionRange(family, minV, maxV)
	require.NoError(t, err)
	return r
}

func TestVersionRangeContains(t *testing.T) {
	v := types.MustParseVersion
	r := mustRange(t, 1, "15", "17")
	require.True(t, r.Contains(1, v("15.0")))
	require.True(t, r.Contains(1, v("17.4.1")), "max 17 covers every 17.x")
	require.False(t, r.Contains(1, v("18.0")))
	require.False(t, r.Contains(1, v("14.8")))
	require.False(t, r.Contains(2, v("16.0")), "other family")
	require.False(t, r.Contains(1, types.Version{}), "unknown version")

	r = mustRange(t, 1, "", "17.2")
	require.True(t, r.Contains(1, v("17.2.9")))
	require.False(t, r.Contains(1, v("17.3")))
	require.True(t, r.Contains(1, v("1.0")))

	r = mustRange(t, 1, "12", "")
	require.True(t, r.Contains(1, v("99.0")))

	for _, bad := range [][3]string{{"0", "1", ""}, {"1", "x", ""}, {"1", "", "y"}, {"1", "18", "17"}} {
		fam := uint64(1)
		if bad[0] == "0" {
			fam = 0
		}
		_, err := NewVersionRange(fam, bad[1], bad[2])
		require.ErrorIs(t, err, ErrInvalidVersionRange, bad)
	}
}

func osVerTarget(id uint, version string) stubTarget {
	return stubTarget{os: &types.OSInfo{ID: id, Version: version}}
}

func TestOSVersionRangesFilter(t *testing.T) {
	const android, ios = 10, 20
	var fl BaseFilter
	fl.SetOSVersionRanges([]VersionRange{mustRange(t, android, "12", "")})
	require.NoError(t, fl.Test(osVerTarget(android, "14")))
	require.ErrorIs(t, fl.Test(osVerTarget(android, "11")), ErrOSIDNotAllowed)
	require.ErrorIs(t, fl.Test(osVerTarget(android, "")), ErrOSIDNotAllowed, "unknown version")
	require.ErrorIs(t, fl.Test(osVerTarget(ios, "17")), ErrOSIDNotAllowed, "ranges alone are an include list")

	// list OR ranges: any iOS, or Android >= 12
	fl.SetOS([]uint64{ios}, true)
	require.NoError(t, fl.Test(osVerTarget(ios, "10")))
	require.NoError(t, fl.Test(osVerTarget(android, "13")))
	require.ErrorIs(t, fl.Test(osVerTarget(android, "9")), ErrOSIDNotAllowed)

	// exclude still wins
	fl.SetExcludedOS([]uint64{android})
	require.ErrorIs(t, fl.Test(osVerTarget(android, "13")), ErrOSIDNotAllowed)
}

func TestBrowserVersionRangesFilter(t *testing.T) {
	var fl BaseFilter
	fl.SetBrowserVersionRanges([]VersionRange{mustRange(t, 5, "120", "")})
	require.NoError(t, fl.Test(stubTarget{browser: &types.BrowserInfo{ID: 5, Version: "124.0.6367.91"}}))
	require.ErrorIs(t, fl.Test(stubTarget{browser: &types.BrowserInfo{ID: 5, Version: "109.0"}}), ErrBrowserIDNotAllowed)
}

func TestEnvironmentFilter(t *testing.T) {
	web := stubTarget{}
	webview := stubTarget{browser: &types.BrowserInfo{IsWebView: 1}}
	app := stubTarget{appExt: "com.example.app"}
	ctv := stubTarget{device: &types.DeviceInfo{DeviceType: udetect.DeviceTypeTV}}

	require.Equal(t, EnvironmentWeb, RequestEnvironment(web))
	require.Equal(t, EnvironmentWebView, RequestEnvironment(webview))
	require.Equal(t, EnvironmentApp, RequestEnvironment(app))
	require.Equal(t, EnvironmentCTV, RequestEnvironment(ctv))

	var fl BaseFilter
	fl.SetEnvironments(EnvironmentWeb|EnvironmentApp, 0)
	require.NoError(t, fl.Test(web))
	require.NoError(t, fl.Test(app))
	require.ErrorIs(t, fl.Test(webview), ErrEnvironmentNotAllowed)
	require.ErrorIs(t, fl.Test(ctv), ErrEnvironmentNotAllowed)

	fl.SetEnvironments(0, EnvironmentWebView)
	require.NoError(t, fl.Test(web))
	require.ErrorIs(t, fl.Test(webview), ErrEnvironmentNotAllowed)

	set, unknown := EnvironmentSet([]string{"web", "CTV", "tv"})
	require.Equal(t, EnvironmentWeb|EnvironmentCTV, set)
	require.Equal(t, []string{"tv"}, unknown)
}
