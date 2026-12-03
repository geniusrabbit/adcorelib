package basefilter

import (
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

func TestDeviceTypeCovers(t *testing.T) {
	u := func(dt udetect.DeviceType) uint64 { return uint64(dt) }
	for _, tt := range []struct {
		target, actual udetect.DeviceType
		want           bool
	}{
		{udetect.DeviceTypeMobile, udetect.DeviceTypePhone, true},
		{udetect.DeviceTypeMobile, udetect.DeviceTypeTablet, true},
		{udetect.DeviceTypeMobile, udetect.DeviceTypeMobile, true},
		{udetect.DeviceTypePhone, udetect.DeviceTypeMobile, true},
		{udetect.DeviceTypePhone, udetect.DeviceTypeTablet, false},
		{udetect.DeviceTypeTablet, udetect.DeviceTypePhone, false},
		{udetect.DeviceTypeTablet, udetect.DeviceTypeMobile, false},
		{udetect.DeviceTypeConnected, udetect.DeviceTypeTV, true},
		{udetect.DeviceTypeConnected, udetect.DeviceTypeSetTopBox, true},
		{udetect.DeviceTypePC, udetect.DeviceTypePhone, false},
	} {
		require.Equal(t, tt.want, DeviceTypeCovers(u(tt.target), u(tt.actual)), "%v covers %v", tt.target, tt.actual)
	}
	require.ElementsMatch(t, []uint64{u(udetect.DeviceTypeMobile)}, DeviceTypesCovering(u(udetect.DeviceTypePhone)))
	require.ElementsMatch(t, []uint64{u(udetect.DeviceTypeMobile)}, DeviceTypesCovering(u(udetect.DeviceTypeTablet)))
	require.ElementsMatch(t, []uint64{u(udetect.DeviceTypePhone)}, DeviceTypesCovering(u(udetect.DeviceTypeMobile)))
	require.ElementsMatch(t, []uint64{u(udetect.DeviceTypeConnected)}, DeviceTypesCovering(u(udetect.DeviceTypeTV)))
	require.Empty(t, DeviceTypesCovering(u(udetect.DeviceTypePC)))
}
