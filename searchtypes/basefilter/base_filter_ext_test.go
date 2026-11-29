package basefilter

import (
	"testing"
	"time"

	"github.com/geniusrabbit/adcorelib/admodels/types"
	"github.com/geniusrabbit/adcorelib/billing"
	"github.com/geniusrabbit/adcorelib/searchtypes"
	"github.com/geniusrabbit/gosql/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnsortedTrafficSourceIncludeExclude(t *testing.T) {
	var include BaseFilter
	include.SetTrafficSources([]uint64{5, 1}, true)
	require.NoError(t, include.Test(stubTarget{sourceID: 1}))
	require.ErrorIs(t, include.Test(stubTarget{sourceID: 2}), ErrTrafficSourceNotAllowed)

	var exclude BaseFilter
	exclude.SetTrafficSources([]uint64{5, 1}, false)
	require.ErrorIs(t, exclude.Test(stubTarget{sourceID: 1}), ErrTrafficSourceNotAllowed)
	require.NoError(t, exclude.Test(stubTarget{sourceID: 2}))
}

func TestSetExtZonesExclude(t *testing.T) {
	var fl BaseFilter
	fl.SetExtZones(gosql.NullableStringArray{"tspop-zone-2", "other"}, false)
	assert.Equal(t, gosql.StringArray{"tspop-zone-2", "other"}, fl.ExtZones)
	assert.NotZero(t, fl.excludeMask&(1<<FieldExtZones))
}

func TestSetExtAppsInclude(t *testing.T) {
	var fl BaseFilter
	fl.SetExtApps(gosql.NullableStringArray{"34002", "app-b"}, true)
	assert.Equal(t, gosql.StringArray{"34002", "app-b"}, fl.ExtApps)
	assert.Zero(t, fl.excludeMask&(1<<FieldExtApps))
}

func TestSetExtZonesEmpty(t *testing.T) {
	var fl BaseFilter
	fl.SetExtZones(nil, true)
	assert.Empty(t, fl.ExtZones)
	assert.Zero(t, fl.excludeMask&(1<<FieldExtZones))
}

func TestResetClearsExtFilters(t *testing.T) {
	var fl BaseFilter
	fl.SetExtZones(gosql.NullableStringArray{"z1"}, false)
	fl.SetExtApps(gosql.NullableStringArray{"a1"}, false)
	fl.Reset()
	assert.Empty(t, fl.ExtZones)
	assert.Empty(t, fl.ExtApps)
	assert.Zero(t, fl.excludeMask)
}

func TestExtZonesExcludeBlocksExternalTargetID(t *testing.T) {
	var fl BaseFilter
	fl.SetExtZones(gosql.NullableStringArray{"tspop-zone-2"}, false)
	err := fl.Test(stubTarget{zoneExt: "tspop-zone-2"})
	require.ErrorIs(t, err, ErrTargetNotAllowed)
	err = fl.Test(stubTarget{zoneExt: "other-zone"})
	require.NoError(t, err)
}

func TestExtAppsIncludeMatchesAppThenSiteExtID(t *testing.T) {
	var fl BaseFilter
	fl.SetExtApps(gosql.NullableStringArray{"34002"}, true)
	err := fl.Test(stubTarget{appExt: "34002"})
	require.NoError(t, err)
	err = fl.Test(stubTarget{siteExt: "34002"})
	require.NoError(t, err)
	err = fl.Test(stubTarget{appExt: "other"})
	require.ErrorIs(t, err, ErrAppNotAllowed)
}

func TestOSAndBrowserIncludeMatchesFamilyOrVersion(t *testing.T) {
	const (
		parentID     uint64 = 10
		versionID    uint64 = 100
		otherVersion uint64 = 101
		otherParent  uint64 = 11
	)

	var osVersion BaseFilter
	osVersion.SetOS([]uint64{versionID}, true)
	require.NoError(t, osVersion.Test(osTarget(parentID, versionID)))
	require.ErrorIs(t, osVersion.Test(osTarget(parentID, otherVersion)), ErrOSIDNotAllowed)
	require.ErrorIs(t, osVersion.Test(osTarget(parentID, 0)), ErrOSIDNotAllowed)

	var osFamily BaseFilter
	osFamily.SetOS([]uint64{parentID}, true)
	require.NoError(t, osFamily.Test(osTarget(parentID, versionID)))
	require.NoError(t, osFamily.Test(osTarget(parentID, otherVersion)))
	require.NoError(t, osFamily.Test(osTarget(parentID, 0)))
	require.ErrorIs(t, osFamily.Test(osTarget(otherParent, versionID)), ErrOSIDNotAllowed)

	var browserVersion BaseFilter
	browserVersion.SetBrowsers([]uint64{versionID}, true)
	require.NoError(t, browserVersion.Test(browserTarget(parentID, versionID)))
	require.ErrorIs(t, browserVersion.Test(browserTarget(parentID, otherVersion)), ErrBrowserIDNotAllowed)
	require.ErrorIs(t, browserVersion.Test(browserTarget(parentID, 0)), ErrBrowserIDNotAllowed)

	var browserFamily BaseFilter
	browserFamily.SetBrowsers([]uint64{parentID}, true)
	require.NoError(t, browserFamily.Test(browserTarget(parentID, versionID)))
	require.NoError(t, browserFamily.Test(browserTarget(parentID, otherVersion)))
	require.NoError(t, browserFamily.Test(browserTarget(parentID, 0)))
	require.ErrorIs(t, browserFamily.Test(browserTarget(otherParent, versionID)), ErrBrowserIDNotAllowed)
}

func osTarget(id, versionID uint64) stubTarget {
	return stubTarget{os: &types.OSInfo{ID: uint(id), VersionID: uint(versionID)}}
}

func browserTarget(id, versionID uint64) stubTarget {
	return stubTarget{browser: &types.BrowserInfo{ID: id, VersionID: versionID}}
}

type stubTarget struct {
	appExt   string
	siteExt  string
	zoneExt  string
	sourceID uint64
	os       *types.OSInfo
	browser  *types.BrowserInfo
	device   *types.DeviceInfo
}

type emptyFormats struct{}

func (emptyFormats) List() []*types.Format                   { return nil }
func (emptyFormats) Bitset() *searchtypes.NumberBitset[uint] { return nil }
func (emptyFormats) TypeMask() types.FormatTypeBitset        { return 0 }

func (s stubTarget) Formats() types.BidFormater { return emptyFormats{} }
func (stubTarget) Size() (int, int)             { return 0, 0 }
func (stubTarget) IsDebug() bool                { return false }
func (stubTarget) IsSecure() bool               { return false }
func (stubTarget) IsAdBlock() bool              { return false }
func (stubTarget) IsPrivateBrowsing() bool      { return false }
func (stubTarget) IsRobot() bool                { return false }
func (stubTarget) IsProxy() bool                { return false }
func (stubTarget) IsIPv6() bool                 { return false }
func (stubTarget) IsInterstitial() bool         { return false }
func (stubTarget) IsPush() bool                 { return false }
func (s stubTarget) DeviceInfo() *types.DeviceInfo {
	if s.device == nil {
		return &types.DeviceInfo{}
	}
	return s.device
}
func (s stubTarget) BrowserInfo() *types.BrowserInfo {
	if s.browser == nil {
		return &types.BrowserInfo{}
	}
	return s.browser
}
func (s stubTarget) OSInfo() *types.OSInfo {
	if s.os == nil {
		return &types.OSInfo{}
	}
	return s.os
}
func (s stubTarget) TrafficSourceID() uint64 { return s.sourceID }
func (stubTarget) AppID() uint64             { return 0 }
func (s stubTarget) AppInfo() *types.AppInfo {
	if s.appExt == "" {
		return nil
	}
	return &types.AppInfo{ExtID: s.appExt}
}
func (s stubTarget) SiteInfo() *types.SiteInfo {
	if s.siteExt == "" {
		return nil
	}
	return &types.SiteInfo{ExtID: s.siteExt}
}
func (stubTarget) Domain() []string                { return nil }
func (stubTarget) DomainName() string              { return "" }
func (stubTarget) GeoID() uint64                   { return 0 }
func (stubTarget) GeoInfo() *types.GeoInfo         { return &types.GeoInfo{} }
func (stubTarget) CountryCode() string             { return "" }
func (stubTarget) CarrierInfo() *types.CarrierInfo { return nil }
func (stubTarget) LanguageID() uint64              { return 0 }
func (stubTarget) LanguageCode() string            { return "" }
func (stubTarget) TargetID() uint64                { return 0 }
func (s stubTarget) ExtarnalTargetID() string      { return s.zoneExt }
func (stubTarget) AuctionType() types.AuctionType  { return 0 }
func (stubTarget) Sex() uint                       { return 0 }
func (stubTarget) Age() uint                       { return 0 }
func (stubTarget) Tags() []string                  { return nil }
func (stubTarget) CategoryIDs() []uint64           { return nil }
func (stubTarget) CategoryCodes() []string         { return nil }
func (stubTarget) MinECPM() billing.Money          { return 0 }
func (stubTarget) Time() time.Time                 { return time.Time{} }
func (stubTarget) CurrentGeoTime() time.Time       { return time.Time{} }
