package simple

import (
	"strconv"
	"strings"

	"github.com/geniusrabbit/udetect"

	"github.com/geniusrabbit/adcorelib/personification"
)

// detected is the OS, browser and device type of one request before catalog lookup.
type detected struct {
	osName, osVersion string
	brName, brVersion string
	// osFallback and brFallback are looked up when the catalog has no row for
	// osName / brName. A rule names the specific family (Chrome iOS) and keeps
	// what the parser said (Chrome), so a catalog without the specific row
	// still resolves the family as before.
	osFallback, brFallback string
	// brFallbackVersion is the version for brFallback when it differs from
	// brVersion (Google App on iOS: the app version vs the Safari version).
	brFallbackVersion string
	deviceType        udetect.DeviceType
	make, model       string
	webView           bool
}

// applyClientHints overrides UA-derived values with Client Hints / OpenRTB sua.
// The UA string is frozen in Chromium (Windows 11 reports NT 10.0, macOS
// 10.15.7, Android 10 / model "K") and does not tell Brave or Edge apart,
// so the hints win where they are set. Browser brands are resolved against
// the catalog by the caller, see [SimpleClient.browserFromHints].
func applyClientHints(d *detected, ch *udetect.ClientHints) {
	if ch == nil {
		return
	}
	platform := normalizePlatform(ch.Platform)
	switch {
	case platform != "" && d.osFallback != "" && strings.EqualFold(platform, d.osFallback):
		// The hint names the generic family of what the UA rules found
		// (Linux for Ubuntu, Android for HarmonyOS): keep the specific one.
		// The platform version belongs to the generic family, so it is not used.
	case platform != "":
		sameFamily := strings.EqualFold(platform, d.osName)
		d.osName = platform
		if !sameFamily {
			d.osFallback = ""
		}
		switch {
		case ch.PlatformVersion != "":
			d.osVersion = platformVersion(platform, ch.PlatformVersion)
		case !sameFamily:
			d.osVersion = ""
		}
	case ch.PlatformVersion != "":
		// Without a family the version cannot be mapped to a catalog row,
		// but it is kept on the device (modirect os_ver with a bare UA).
		d.osVersion = platformVersion(d.osName, ch.PlatformVersion)
	}
	if ch.Model != "" {
		d.model = ch.Model
	}
	if ch.Make != "" {
		d.make = ch.Make
	}
	if ch.Mobile != nil {
		d.deviceType = deviceTypeFromMobileHint(d.deviceType, d.osName, *ch.Mobile)
	}
	for _, b := range ch.Brands {
		if strings.EqualFold(b.Brand, "Android WebView") {
			d.webView = true
		}
	}
}

// deviceTypeFromMobileHint refines the UA device type with Sec-CH-UA-Mobile.
// Chrome on an Android tablet sends ?0 while its UA still looks like a phone.
// ?1 means a phone (tablets send ?0). It does not turn a desktop OS into a
// phone: a wrong mobile flag from a partner is more likely than a phone
// running Windows.
func deviceTypeFromMobileHint(dt udetect.DeviceType, osName string, mobile bool) udetect.DeviceType {
	switch dt {
	case udetect.DeviceTypeTV, udetect.DeviceTypeSetTopBox, udetect.DeviceTypeConnected,
		udetect.DeviceTypeWatch, udetect.DeviceTypeGlasses, udetect.DeviceTypeOOH:
		return dt
	}
	if mobile {
		switch {
		case personification.IsDesktopOS(osName):
			if dt == udetect.DeviceTypeUnknown {
				return udetect.DeviceTypePC
			}
			return dt
		case dt == udetect.DeviceTypePC, dt == udetect.DeviceTypeUnknown, dt == udetect.DeviceTypeMobile:
			return udetect.DeviceTypePhone
		}
		return dt
	}
	if strings.EqualFold(osName, "Android") {
		return udetect.DeviceTypeTablet
	}
	if dt == udetect.DeviceTypeUnknown {
		return udetect.DeviceTypePC
	}
	return dt
}

// platformNames maps Sec-CH-UA-Platform and OpenRTB device.os spellings to
// the mileusna names the catalog is keyed by.
var platformNames = map[string]string{
	"windows":     "Windows",
	"android":     "Android",
	"macos":       "macOS",
	"mac os":      "macOS",
	"mac os x":    "macOS",
	"os x":        "macOS",
	"osx":         "macOS",
	"ios":         "iOS",
	"ipados":      "iPadOS",
	"chrome os":   "ChromeOS",
	"chromeos":    "ChromeOS",
	"chromium os": "ChromeOS",
	"linux":       "Linux",
	"harmonyos":   "HarmonyOS",
	"tvos":        "tvOS",
	"tizen":       "Tizen",
	"webos":       "webOS",
	"fire os":     "Fire OS",
	"fireos":      "Fire OS",
	"kaios":       "KaiOS",
	"unknown":     "",
}

// normalizePlatform maps a platform hint to a catalog-friendly OS name.
// Unknown values are returned trimmed, so a catalog row or alias can still match.
func normalizePlatform(p string) string {
	p = strings.TrimSpace(p)
	if name, ok := platformNames[strings.ToLower(p)]; ok {
		return name
	}
	return p
}

// platformVersion converts a platform version hint to the version scheme of
// the catalog rows for that OS. Windows rows use NT versions (10.0 = Windows
// 10, 11.0 = Windows 11), while Sec-CH-UA-Platform-Version on Windows is
// 0.1/0.2/0.3 for 7/8/8.1, 1-10 for Windows 10 and 13+ for Windows 11.
func platformVersion(osName, version string) string {
	if !strings.EqualFold(osName, "Windows") {
		return version
	}
	major, minor := versionMajorMinor(version)
	switch {
	case major >= 13:
		return "11.0"
	case major >= 1:
		return "10.0"
	case major == 0 && minor == 3:
		return "6.3"
	case major == 0 && minor == 2:
		return "6.2"
	case major == 0 && minor == 1:
		return "6.1"
	}
	return version
}

func versionMajorMinor(v string) (major, minor int) {
	parts := strings.SplitN(v, ".", 3)
	major, _ = strconv.Atoi(parts[0])
	if len(parts) > 1 {
		minor, _ = strconv.Atoi(parts[1])
	}
	return major, minor
}

// brandAliases maps Sec-CH-UA brands to the mileusna names the catalog uses.
// A brand is tried as is first, then through this map.
var brandAliases = map[string]string{
	"google chrome":   "Chrome",
	"microsoft edge":  "Edge",
	"opera gx":        "Opera",
	"yandex":          "YaBrowser",
	"samsung browser": "Samsung Browser",
}

// isGreaseBrand reports whether b is a GREASE brand ("Not A;Brand",
// "Not_A Brand", "Not)A;Brand", ...), which carries no information.
func isGreaseBrand(b string) bool {
	l := strings.ToLower(b)
	return strings.HasPrefix(l, "not") && strings.Contains(l, "brand")
}

// brandCandidates returns the brands to look up, most specific first:
// vendor brands before "Chromium", GREASE dropped.
func brandCandidates(brands []udetect.BrandVersion) []udetect.BrandVersion {
	var vendor, generic []udetect.BrandVersion
	for _, b := range brands {
		switch {
		case b.Brand == "" || isGreaseBrand(b.Brand):
		case strings.EqualFold(b.Brand, "Chromium"):
			generic = append(generic, b)
		default:
			vendor = append(vendor, b)
		}
	}
	return append(vendor, generic...)
}
