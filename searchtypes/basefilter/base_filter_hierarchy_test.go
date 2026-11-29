package basefilter

import (
	"testing"

	"github.com/geniusrabbit/adcorelib/admodels/types"
	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

const (
	familyID      uint64 = 10
	versionID     uint64 = 100
	otherVersion  uint64 = 101
	otherFamilyID uint64 = 11
)

func TestOSExcludeListRejectsFamilyAndVersion(t *testing.T) {
	var family BaseFilter
	family.SetOS([]uint64{familyID}, false)
	require.ErrorIs(t, family.Test(osTarget(familyID, versionID)), ErrOSIDNotAllowed, "excluded family with detected version must be rejected")
	require.ErrorIs(t, family.Test(osTarget(familyID, 0)), ErrOSIDNotAllowed)
	require.NoError(t, family.Test(osTarget(otherFamilyID, 0)))
	require.NoError(t, family.Test(osTarget(0, 0)), "unknown OS passes an exclude list")

	var version BaseFilter
	version.SetOS([]uint64{versionID}, false)
	require.ErrorIs(t, version.Test(osTarget(familyID, versionID)), ErrOSIDNotAllowed, "excluded version must be rejected")
	require.NoError(t, version.Test(osTarget(familyID, otherVersion)))
	require.NoError(t, version.Test(osTarget(familyID, 0)))
}

func TestBrowserExcludeListRejectsFamilyAndVersion(t *testing.T) {
	var family BaseFilter
	family.SetBrowsers([]uint64{familyID}, false)
	require.ErrorIs(t, family.Test(browserTarget(familyID, versionID)), ErrBrowserIDNotAllowed)
	require.NoError(t, family.Test(browserTarget(otherFamilyID, versionID)))

	var version BaseFilter
	version.SetBrowsers([]uint64{versionID}, false)
	require.ErrorIs(t, version.Test(browserTarget(familyID, versionID)), ErrBrowserIDNotAllowed)
	require.NoError(t, version.Test(browserTarget(familyID, otherVersion)))
}

func TestIncludeFamilyExcludeVersion(t *testing.T) {
	var osf BaseFilter
	osf.SetOS([]uint64{familyID}, true)
	osf.SetExcludedOS([]uint64{versionID})
	require.ErrorIs(t, osf.Test(osTarget(familyID, versionID)), ErrOSIDNotAllowed)
	require.NoError(t, osf.Test(osTarget(familyID, otherVersion)))
	require.NoError(t, osf.Test(osTarget(familyID, 0)))
	require.ErrorIs(t, osf.Test(osTarget(otherFamilyID, 0)), ErrOSIDNotAllowed)

	var brf BaseFilter
	brf.SetBrowsers([]uint64{familyID}, true)
	brf.SetExcludedBrowsers([]uint64{versionID})
	require.ErrorIs(t, brf.Test(browserTarget(familyID, versionID)), ErrBrowserIDNotAllowed)
	require.NoError(t, brf.Test(browserTarget(familyID, otherVersion)))
}

func TestExcludedListWithoutInclude(t *testing.T) {
	var fl BaseFilter
	fl.SetExcludedOS([]uint64{familyID})
	require.ErrorIs(t, fl.Test(osTarget(familyID, versionID)), ErrOSIDNotAllowed)
	require.NoError(t, fl.Test(osTarget(otherFamilyID, versionID)))
	require.NoError(t, fl.Test(osTarget(0, 0)))
}

func TestResetClearsExcludedLists(t *testing.T) {
	var fl BaseFilter
	fl.SetExcludedOS([]uint64{1})
	fl.SetExcludedBrowsers([]uint64{2})
	fl.Reset()
	require.Empty(t, fl.ExcludedOS)
	require.Empty(t, fl.ExcludedBrowsers)
}

func deviceTarget(dt udetect.DeviceType) stubTarget {
	return stubTarget{device: &types.DeviceInfo{DeviceType: dt}}
}

func TestDeviceTypeEquivalents(t *testing.T) {
	tests := []struct {
		name    string
		filter  []uint64
		include bool
		target  udetect.DeviceType
		allowed bool
	}{
		{"mobile covers phone", []uint64{1}, true, udetect.DeviceTypePhone, true},
		{"mobile covers tablet", []uint64{1}, true, udetect.DeviceTypeTablet, true},
		{"phone covers UA mobile", []uint64{4}, true, udetect.DeviceTypeMobile, true},
		{"tablet does not cover phone", []uint64{5}, true, udetect.DeviceTypePhone, false},
		{"tablet does not cover generic mobile", []uint64{5}, true, udetect.DeviceTypeMobile, false},
		{"connected covers tv", []uint64{6}, true, udetect.DeviceTypeTV, true},
		{"connected covers set-top box", []uint64{6}, true, udetect.DeviceTypeSetTopBox, true},
		{"pc does not cover mobile", []uint64{2}, true, udetect.DeviceTypeMobile, false},
		{"unknown rejected by include", []uint64{1}, true, udetect.DeviceTypeUnknown, false},
		{"exclude mobile rejects phone", []uint64{1}, false, udetect.DeviceTypePhone, false},
		{"exclude phone rejects UA mobile", []uint64{4}, false, udetect.DeviceTypeMobile, false},
		{"exclude phone keeps tablet", []uint64{4}, false, udetect.DeviceTypeTablet, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var fl BaseFilter
			fl.SetDeviceTypes(tt.filter, tt.include)
			err := fl.Test(deviceTarget(tt.target))
			if tt.allowed {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ErrDeviceTypeNotAllowed)
			}
		})
	}
}

func TestSetDeviceTypesDoesNotModifyInput(t *testing.T) {
	in := []uint64{6, 1}
	var fl BaseFilter
	fl.SetDeviceTypes(in, true)
	require.Equal(t, []uint64{6, 1}, in)
	require.Len(t, fl.DeviceTypes, 6)
}

func modelTarget(id, series uint) stubTarget {
	return stubTarget{device: &types.DeviceInfo{ID: id, SeriesID: series}}
}

func TestDevicesSeriesCoversModels(t *testing.T) {
	const iphone, iphone13, pixel = 1, 113, 3

	var series BaseFilter
	series.SetDevices([]uint64{iphone}, true)
	require.NoError(t, series.Test(modelTarget(iphone13, iphone)), "series covers its model")
	require.NoError(t, series.Test(modelTarget(iphone, 0)))
	require.ErrorIs(t, series.Test(modelTarget(pixel, 0)), ErrDeviceIDNotAllowed)
	require.ErrorIs(t, series.Test(modelTarget(0, 0)), ErrDeviceIDNotAllowed, "undetected device is rejected by an include list")

	var model BaseFilter
	model.SetDevices([]uint64{iphone13}, true)
	require.NoError(t, model.Test(modelTarget(iphone13, iphone)))
	require.ErrorIs(t, model.Test(modelTarget(iphone, 0)), ErrDeviceIDNotAllowed, "a model does not cover its series root")
}
