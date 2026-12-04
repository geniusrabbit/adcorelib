package simple

import (
	"regexp"
	"strconv"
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
	applyOSRules(d, ua)
	applyBrowserRules(d, ua)
	d.webView = d.webView || isWebViewUA(ua)
	if d.deviceType == udetect.DeviceTypePhone && isAndroidTabletUA(d.osName, ua) {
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

// browserRule is a browser that mileusna reports under another name
// (usually "Chrome" or "Safari") or under a name the catalog does not use.
type browserRule struct {
	tokens  []string // any of them selects the rule
	name    string   // catalog match_name_exp
	version *regexp.Regexp
	// fallback optionally picks the catalog family (and its version) used
	// when the catalog has no row for name. Without it the name mileusna
	// gave is the fallback, with the rule's version.
	fallback func(d *detected, ua string) (name, version string)
}

func verRe(prefix string) *regexp.Regexp {
	return regexp.MustCompile(prefix + `(\d+(?:\.\d+)*)`)
}

// browserRules run in order and the first match wins. In-app browsers come
// first (they also carry "; wv)" or a vendor token), the generic Android
// WebView marker comes last. Names are catalog match_name_exp values; the
// name mileusna gave is kept as the fallback.
var browserRules = []browserRule{
	{[]string{"Instagram "}, "Instagram", verRe(`Instagram `), nil},
	{[]string{"FBAN/", "FBAV/", "FB_IAB"}, "Facebook", verRe(`FBAV/`), nil},
	// Google App build numbers ("448.4.1021463781") overflow a version part:
	// keep major.minor.
	{[]string{"GSA/"}, "Google App", regexp.MustCompile(`GSA/(\d+(?:\.\d+)?)`), googleAppFallback},
	{[]string{"CriOS/"}, "Chrome iOS", verRe(`CriOS/`), nil},
	{[]string{"FxiOS/"}, "Firefox iOS", verRe(`FxiOS/`), nil},
	{[]string{"EdgiOS/", "EdgA/"}, "Edge", verRe(`Edg(?:iOS|A)/`), nil},
	{[]string{"Opera Mini"}, "Opera Mini", verRe(`Opera Mini/`), nil},
	{[]string{"OPiOS/"}, "Opera", verRe(`OPiOS/`), nil},
	{[]string{"Brave/", "Brave "}, "Brave", verRe(`Brave/`), nil},
	{[]string{"YaBrowser/", "YaSearchBrowser/"}, "Yandex Browser", verRe(`Ya(?:Search)?Browser/`), nil},
	{[]string{"Ddg/", "DuckDuckGo/"}, "DuckDuckGo", verRe(`(?:Ddg|DuckDuckGo)/`), nil},
	{[]string{"SamsungBrowser/"}, "Samsung Internet", verRe(`SamsungBrowser/`), nil},
	{[]string{"UCBrowser/", "UCMobile/", "UCWEB"}, "UC Browser", verRe(`UC(?:Browser|Mobile)/`), nil},
	{[]string{"MQQBrowser/", "QQBrowser/"}, "QQ Browser", verRe(`M?QQBrowser/`), nil},
	{[]string{"HuaweiBrowser/"}, "Huawei Browser", verRe(`HuaweiBrowser/`), nil},
	{[]string{"MiuiBrowser/"}, "MIUI Browser", verRe(`MiuiBrowser/`), nil},
	{[]string{"Whale/"}, "Whale", verRe(`Whale/`), nil},
	{[]string{"coc_coc_browser/"}, "Coc Coc", verRe(`coc_coc_browser/`), nil},
	{[]string{"Silk/"}, "Amazon Silk", verRe(`Silk/`), nil},
	{[]string{"; wv)"}, "Android WebView", verRe(`Chrome/`), nil},
}

func (r *browserRule) match(ua string) bool {
	for _, t := range r.tokens {
		if strings.Contains(ua, t) {
			return true
		}
	}
	return false
}

func applyBrowserRules(d *detected, ua string) {
	for i := range browserRules {
		r := &browserRules[i]
		if !r.match(ua) {
			continue
		}
		setBrowser(d, r.name, "")
		if m := r.version.FindStringSubmatch(ua); m != nil {
			d.brVersion = m[1]
		}
		if r.fallback != nil {
			if name, version := r.fallback(d, ua); name != "" {
				d.brFallback, d.brFallbackVersion = name, version
			}
		}
		return
	}
	// iOS Safari: mileusna calls it "Safari", the catalog has Mobile Safari.
	// Other iOS browsers are handled by the tokens above.
	if strings.EqualFold(d.brName, "Safari") && (isIOSDeviceUA(ua) || strings.EqualFold(d.osName, "iOS")) {
		setBrowser(d, "Mobile Safari", d.brVersion)
	}
}

// googleAppFallback maps the Google app (GSA) onto the browser engine it
// embeds when the catalog has no "Google App" family. On iOS it is a WebKit
// view whose Safari version is the iOS version; the UA only carries the
// WebKit build ("Safari/604.1"), so the OS version is used. On Android it is
// a Chrome WebView.
func googleAppFallback(d *detected, ua string) (name, version string) {
	switch {
	case isIOSDeviceUA(ua) || strings.EqualFold(d.osName, "iOS"):
		return "Mobile Safari", d.osVersion
	case strings.Contains(ua, "; wv)"):
		if m := reChromeVersion.FindStringSubmatch(ua); m != nil {
			return "Android WebView", m[1]
		}
		return "Android WebView", ""
	}
	return "", ""
}

var reChromeVersion = verRe(`Chrome/`)

// setBrowser replaces the browser name and keeps the previous one as the
// catalog fallback.
func setBrowser(d *detected, name, version string) {
	if d.brName != "" && !strings.EqualFold(d.brName, name) {
		d.brFallback, d.brFallbackVersion = d.brName, ""
	}
	d.brName, d.brVersion = name, version
}

// setOS replaces the OS name and keeps the previous one as the catalog fallback.
func setOS(d *detected, name, version string) {
	if d.osName != "" && !strings.EqualFold(d.osName, name) {
		d.osFallback = d.osName
	}
	d.osName, d.osVersion = name, version
}

func isIOSDeviceUA(ua string) bool {
	return strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad") || strings.Contains(ua, "iPod")
}

var (
	reIOSVersion    = regexp.MustCompile(`(?:iPhone|CPU) (?:iPhone )?OS (\d+(?:[_.]\d+)*)`)
	reIOSToken      = regexp.MustCompile(`\biOS[ /]?(\d+(?:\.\d+)*)`)
	reDarwin        = regexp.MustCompile(`CFNetwork/[\d.]+ Darwin/(\d+)`)
	reUbuntuVersion = regexp.MustCompile(`Ubuntu[/ ](\d+(?:\.\d+)*)`)
)

// isIPadDesktopUA reports an iPad in "desktop site" mode: a Macintosh UA
// with the iOS "Mobile/" build token or an iOS-only browser token. Real
// macOS browsers send neither.
func isIPadDesktopUA(ua string) bool {
	if !strings.Contains(ua, "Macintosh") {
		return false
	}
	return strings.Contains(ua, " Mobile/") || strings.Contains(ua, "CriOS/") ||
		strings.Contains(ua, "FxiOS/") || strings.Contains(ua, "EdgiOS/")
}

// iosFromAppUA finds iOS in UAs mileusna does not parse: old "iPhone OS 7_0"
// browsers, app UAs with an "iOS 12.1" token, and CFNetwork/Darwin system
// UAs (Darwin 18 is iOS 12, the offset holds since iOS 7). CFNetwork on
// macOS carries an architecture or "Macintosh", so those are skipped.
func iosFromAppUA(ua string) (name, version string, ok bool) {
	if m := reIOSVersion.FindStringSubmatch(ua); m != nil && isIOSDeviceUA(ua) {
		return "iOS", strings.ReplaceAll(m[1], "_", "."), true
	}
	if m := reIOSToken.FindStringSubmatch(ua); m != nil {
		return "iOS", m[1], true
	}
	if m := reDarwin.FindStringSubmatch(ua); m != nil &&
		!strings.Contains(ua, "Macintosh") && !strings.Contains(ua, "x86_64") && !strings.Contains(ua, "arm64") {
		if darwin, err := strconv.Atoi(m[1]); err == nil && darwin >= 13 {
			return "iOS", strconv.Itoa(darwin-6) + ".0", true
		}
	}
	if isIOSDeviceUA(ua) {
		return "iOS", "", true
	}
	return "", "", false
}

// linuxDistros are Linux UA tokens with their catalog names. They only
// refine an OS that mileusna reports as Linux (or not at all).
var linuxDistros = []struct{ token, name string }{
	{"Ubuntu", "Ubuntu"},
	{"Fedora", "Fedora"},
	{"Debian", "Debian"},
	{"CentOS", "CentOS"},
	{"Red Hat", "RHEL"},
	{"SUSE", "SUSE Linux"},
}

// applyOSRules fixes OS families mileusna misses or reports too broadly.
// It runs after the TV rules, which own their OS names.
func applyOSRules(d *detected, ua string) {
	switch {
	case strings.Contains(ua, "CrOS"):
		// mileusna reports "ChromeOS" for current UAs and nothing for old ones.
		// The fallback keeps the mileusna spelling.
		if !strings.EqualFold(d.osName, "Chrome OS") {
			setOS(d, "Chrome OS", "")
			if d.osFallback == "" {
				d.osFallback = "ChromeOS"
			}
		}
		return
	case strings.Contains(ua, "HarmonyOS"):
		setOS(d, "HarmonyOS", "")
		return
	}
	if isIPadDesktopUA(ua) {
		// iPadOS Safari / Chrome "desktop site" sends a macOS UA
		setOS(d, "iOS", "")
		d.deviceType = udetect.DeviceTypeTablet
		return
	}
	if d.osName == "" {
		if name, version, ok := iosFromAppUA(ua); ok {
			setOS(d, name, version)
			return
		}
	}
	if d.osName != "" && !strings.EqualFold(d.osName, "Linux") {
		return
	}
	for _, dist := range linuxDistros {
		if !strings.Contains(ua, dist.token) {
			continue
		}
		setOS(d, dist.name, "")
		if d.osFallback == "" {
			d.osFallback = "Linux"
		}
		if dist.name == "Ubuntu" {
			if m := reUbuntuVersion.FindStringSubmatch(ua); m != nil {
				d.osVersion = m[1]
			}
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
