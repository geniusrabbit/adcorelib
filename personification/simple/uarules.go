package simple

import (
	"regexp"
	"strings"
	"unsafe"

	"github.com/geniusrabbit/udetect"
)

// applyUARules fixes what mileusna/useragent gets wrong or does not detect.
// Names set here are the catalog names (match_name_exp / match_names).
// It runs before Client Hints, which still win where they are set.
func applyUARules(d *detected, ua string) {
	if ua == "" {
		return
	}
	applyTVRules(d, ua)
	applyBrowserRules(d, ua)
	d.webView = d.webView || isWebViewUA(ua)
	if d.deviceType == udetect.DeviceTypeMobile && isAndroidTabletUA(d.osName, ua) {
		d.deviceType = udetect.DeviceTypeTablet
	}
}

var (
	reTizenVersion = regexp.MustCompile(`Tizen[ /](\d+(?:\.\d+)*)`)
	reFireTV       = regexp.MustCompile(`\bAFT[A-Z0-9]+\b`)
	reKindle       = regexp.MustCompile(`\bKF[A-Z]{2,}\b`)
	reKaiOSVersion = regexp.MustCompile(`KAIOS/(\d+(?:\.\d+)*)`)
)

// applyTVRules detects smart TVs, streaming sticks and consoles. mileusna
// reports Tizen TVs as Android phones, webOS TVs as Linux desktops and Fire
// TV as an Android phone.
func applyTVRules(d *detected, ua string) {
	switch {
	case strings.Contains(ua, "KAIOS"):
		// KaiOS feature phones send an "Android;" token
		d.osName, d.osVersion = "KaiOS", ""
		if m := reKaiOSVersion.FindStringSubmatch(ua); m != nil {
			d.osVersion = m[1]
		}
	case strings.Contains(ua, "Tizen"):
		d.osName = "Tizen"
		d.osVersion = ""
		if m := reTizenVersion.FindStringSubmatch(ua); m != nil {
			d.osVersion = m[1]
		}
		if strings.Contains(ua, "SMART-TV") || strings.Contains(ua, "SmartTV") || strings.Contains(ua, " TV") {
			d.deviceType = udetect.DeviceTypeTV
		}
	case strings.Contains(ua, "Web0S") || strings.Contains(ua, "webOS") || strings.Contains(ua, "NetCast"):
		d.osName = "webOS"
		d.osVersion = ""
		if strings.Contains(ua, "Web0S") || strings.Contains(ua, "SmartTV") || strings.Contains(ua, "NetCast") {
			d.deviceType = udetect.DeviceTypeTV
		}
	case strings.Contains(ua, "AFT") && reFireTV.MatchString(ua):
		// Fire OS versions do not follow the Android version in the UA
		d.osName, d.osVersion = "Fire OS", ""
		d.deviceType = udetect.DeviceTypeSetTopBox
	case strings.Contains(ua, "Silk/") && reKindle.MatchString(ua):
		d.osName, d.osVersion = "Fire OS", ""
		d.deviceType = udetect.DeviceTypeTablet
	case strings.Contains(ua, "Android TV") || strings.Contains(ua, "GoogleTV") || strings.Contains(ua, "BRAVIA"):
		d.osName = "Android TV"
		d.deviceType = udetect.DeviceTypeTV
	case strings.Contains(ua, "AppleTV") || strings.Contains(ua, "tvOS"):
		d.osName = "tvOS"
		d.deviceType = udetect.DeviceTypeSetTopBox
	case strings.Contains(ua, "Roku"):
		d.osName, d.osVersion = "Roku", ""
		d.deviceType = udetect.DeviceTypeSetTopBox
	case strings.Contains(ua, "CrKey"):
		d.deviceType = udetect.DeviceTypeSetTopBox
	case strings.Contains(ua, "PlayStation"):
		d.osName = "PlayStation"
		d.deviceType = udetect.DeviceTypeSetTopBox
	case strings.Contains(ua, "Xbox"):
		d.osName = "Xbox"
		d.deviceType = udetect.DeviceTypeSetTopBox
	}
}

// browserTokens are vendor browsers that mileusna reports as "Chrome".
// The first token found wins. Values are catalog names.
var browserTokens = []struct {
	token, name string
	version     *regexp.Regexp
}{
	{"; wv)", "Android WebView", regexp.MustCompile(`Chrome/(\d+(?:\.\d+)*)`)},
	{"Whale/", "Whale", regexp.MustCompile(`Whale/(\d+(?:\.\d+)*)`)},
	{"coc_coc_browser/", "Coc Coc", regexp.MustCompile(`coc_coc_browser/(\d+(?:\.\d+)*)`)},
	{"Silk/", "Amazon Silk", regexp.MustCompile(`Silk/(\d+(?:\.\d+)*)`)},
}

func applyBrowserRules(d *detected, ua string) {
	for _, bt := range browserTokens {
		if !strings.Contains(ua, bt.token) {
			continue
		}
		d.brName, d.brVersion = bt.name, ""
		if m := bt.version.FindStringSubmatch(ua); m != nil {
			d.brVersion = m[1]
		}
		return
	}
}

// isAndroidTabletUA reports an Android browser UA without the "Mobile"
// token, which is how Android tablets identify (mileusna marks every Android
// as mobile unless the UA says "tablet"). In-app UAs such as
// "Dalvik/2.1.0 (Linux; U; Android 11; ...)" never carry "Mobile", so only
// browser UAs (AppleWebKit or Gecko) are considered.
func isAndroidTabletUA(osName, ua string) bool {
	if !strings.EqualFold(osName, "Android") {
		return false
	}
	if !strings.Contains(ua, "AppleWebKit") && !strings.Contains(ua, "Gecko") {
		return false
	}
	return !strings.Contains(ua, "Mobile")
}

// botTokens are lower-case UA fragments of HTTP clients and crawlers that
// mileusna does not flag. okhttp is left out: Android SDKs send it for real users.
var botTokens = []string{
	"python-requests", "python-urllib", "aiohttp", "httpx", "go-http-client",
	"wget/", "curl/", "libwww-perl", "scrapy", "phantomjs", "headlesschrome",
	"apache-httpclient", "java/", "node-fetch", "axios/", "spider", "crawler",
	"lighthouse", "pagespeed", "pingdom", "uptimerobot",
}

// isBotUA reports a crawler or script UA. An empty UA is not a bot: SDK and
// server-to-server traffic often has none.
func isBotUA(ua string) bool {
	if ua == "" {
		return false
	}
	// Lower-case into a stack buffer: no allocation for usual UA lengths
	var (
		buf [512]byte
		l   string
	)
	if len(ua) <= len(buf) {
		b := buf[:len(ua)]
		for i := 0; i < len(ua); i++ {
			c := ua[i]
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			b[i] = c
		}
		l = unsafe.String(&b[0], len(b))
	} else {
		l = strings.ToLower(ua)
	}
	for _, t := range botTokens {
		if strings.Contains(l, t) {
			return true
		}
	}
	return false
}

// isWebViewUA reports an in-app WebView: Android's "; wv)" marker, the
// Facebook/Instagram in-app browsers, or an iOS WebKit UA without the
// "Safari/" token (WKWebView inside an app; Safari and the iOS browsers
// built on it keep the token).
func isWebViewUA(ua string) bool {
	switch {
	case strings.Contains(ua, "; wv)"),
		strings.Contains(ua, "FBAN/"), strings.Contains(ua, "FBAV/"), strings.Contains(ua, "FB_IAB"),
		strings.Contains(ua, "Instagram "):
		return true
	}
	isIOS := strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad") || strings.Contains(ua, "iPod")
	return isIOS && strings.Contains(ua, "AppleWebKit") && strings.Contains(ua, "Mobile/") && !strings.Contains(ua, "Safari/")
}
