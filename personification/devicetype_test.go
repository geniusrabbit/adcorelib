package personification

import (
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

func TestReconcileDeviceType(t *testing.T) {
	dev := func(dt udetect.DeviceType, os string) *udetect.Device {
		return &udetect.Device{DeviceType: dt, OS: &udetect.OS{Name: os}}
	}
	for _, tt := range []struct {
		name      string
		detected  *udetect.Device
		requested udetect.DeviceType
		want      udetect.DeviceType
	}{
		{"no protocol type keeps detection", dev(udetect.DeviceTypePhone, "Android"), 0, udetect.DeviceTypePhone},
		{"windows desktop with devicetype 1 stays PC", dev(udetect.DeviceTypePC, "Windows"), udetect.DeviceTypeMobile, udetect.DeviceTypePC},
		{"macos desktop with devicetype 4 stays PC", dev(udetect.DeviceTypePC, "macOS"), udetect.DeviceTypePhone, udetect.DeviceTypePC},
		{"chrome os stays PC", dev(udetect.DeviceTypePC, "Chrome OS"), udetect.DeviceTypeTablet, udetect.DeviceTypePC},
		{"general mobile refined to phone", dev(udetect.DeviceTypePhone, "Android"), udetect.DeviceTypeMobile, udetect.DeviceTypePhone},
		{"general mobile refined to tablet", dev(udetect.DeviceTypeTablet, "iOS"), udetect.DeviceTypeMobile, udetect.DeviceTypeTablet},
		{"protocol tablet wins over UA phone", dev(udetect.DeviceTypePhone, "Android"), udetect.DeviceTypeTablet, udetect.DeviceTypeTablet},
		{"protocol CTV wins over a Linux UA", dev(udetect.DeviceTypePC, "Linux"), udetect.DeviceTypeTV, udetect.DeviceTypeTV},
		{"protocol CTV wins over unknown", dev(udetect.DeviceTypeUnknown, ""), udetect.DeviceTypeTV, udetect.DeviceTypeTV},
		{"PC type on a non-desktop OS follows the protocol", dev(udetect.DeviceTypePC, ""), udetect.DeviceTypePhone, udetect.DeviceTypePhone},
		{"nil detection takes the protocol", nil, udetect.DeviceTypeSetTopBox, udetect.DeviceTypeSetTopBox},
	} {
		require.Equal(t, tt.want, ReconcileDeviceType(tt.detected, tt.requested), tt.name)
	}
}

func TestIsDesktopOS(t *testing.T) {
	for _, os := range []string{"Windows", "macOS", "Linux", "Chrome OS", "ChromeOS", "ubuntu"} {
		require.True(t, IsDesktopOS(os), os)
	}
	for _, os := range []string{"", "Android", "iOS", "iPadOS", "Tizen", "HarmonyOS"} {
		require.False(t, IsDesktopOS(os), os)
	}
}
