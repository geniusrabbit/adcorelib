package personification

import (
	"strings"

	"github.com/geniusrabbit/udetect"
)

// desktopOS are OS families that only run on desktops and laptops. Names
// are the catalog / detector spellings, compared case-insensitively.
var desktopOS = map[string]struct{}{
	"windows": {}, "macos": {}, "mac os x": {}, "linux": {}, "chrome os": {}, "chromeos": {},
	"ubuntu": {}, "debian": {}, "fedora": {}, "centos": {}, "rhel": {}, "suse linux": {},
	"freebsd": {}, "openbsd": {}, "netbsd": {},
}

// IsDesktopOS reports an OS family that runs only on desktops and laptops.
// Android, iOS, iPadOS and the TV systems are not desktop OSes.
func IsDesktopOS(name string) bool {
	_, ok := desktopOS[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

// ReconcileDeviceType picks the device type of a request from the detected
// device and the type the protocol reported (OpenRTB devicetype; 0 when
// unset). It is the one place that decides between them:
//
//   - no protocol type: the detected one;
//   - a CTV-class protocol type (TV, set-top box, connected device) wins:
//     TV boxes often send a plain Linux browser UA;
//   - a detected desktop (PC on a desktop OS) stays PC: supply often sends
//     devicetype 1 for all traffic;
//   - protocol 1 ("mobile/tablet, general") is refined to the detected
//     phone (4) or tablet (5);
//   - otherwise the protocol type wins: SDK traffic often has a UA that
//     says little ("Dalvik/2.1.0", "okhttp").
func ReconcileDeviceType(detected *udetect.Device, requested udetect.DeviceType) udetect.DeviceType {
	var (
		dt     = udetect.DeviceTypeUnknown
		osName string
	)
	if detected != nil {
		dt = detected.DeviceType
		if detected.OS != nil {
			osName = detected.OS.Name
		}
	}
	switch {
	case requested == udetect.DeviceTypeUnknown:
		return dt
	case requested == udetect.DeviceTypeTV, requested == udetect.DeviceTypeSetTopBox, requested == udetect.DeviceTypeConnected:
		return requested
	case dt == udetect.DeviceTypePC && IsDesktopOS(osName):
		return udetect.DeviceTypePC
	case requested == udetect.DeviceTypeMobile && (dt == udetect.DeviceTypePhone || dt == udetect.DeviceTypeTablet):
		return dt
	}
	return requested
}
