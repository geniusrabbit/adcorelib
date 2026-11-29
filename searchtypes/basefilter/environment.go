package basefilter

import (
	"strings"

	"github.com/geniusrabbit/adcorelib/admodels/types"
	"github.com/geniusrabbit/udetect"
)

// Environment is where an ad is shown. A request has exactly one.
type Environment uint8

// Environments. The values are bits so a filter can hold a set.
const (
	EnvironmentWeb     Environment = 1 << iota // a site in a regular browser
	EnvironmentApp                             // in-app inventory (the request carries an app)
	EnvironmentWebView                         // a site opened in an in-app WebView
	EnvironmentCTV                             // connected TV, set-top box, console
)

var environmentNames = map[string]Environment{
	"web":     EnvironmentWeb,
	"app":     EnvironmentApp,
	"webview": EnvironmentWebView,
	"ctv":     EnvironmentCTV,
}

// ParseEnvironment returns the environment for a code (web, app, webview, ctv).
func ParseEnvironment(code string) (Environment, bool) {
	env, ok := environmentNames[strings.ToLower(strings.TrimSpace(code))]
	return env, ok
}

// EnvironmentSet builds a set from codes and reports the codes it did not know.
func EnvironmentSet(codes []string) (set Environment, unknown []string) {
	for _, c := range codes {
		if env, ok := ParseEnvironment(c); ok {
			set |= env
		} else {
			unknown = append(unknown, c)
		}
	}
	return set, unknown
}

// RequestEnvironment classifies a request. TV-class devices are CTV, then a
// request with an app is in-app, then a WebView browser is webview; the rest
// is web.
func RequestEnvironment(t types.TargetPointer) Environment {
	if dev := t.DeviceInfo(); dev != nil {
		switch dev.DeviceType {
		case udetect.DeviceTypeTV, udetect.DeviceTypeSetTopBox, udetect.DeviceTypeConnected:
			return EnvironmentCTV
		}
	}
	if t.AppID() != 0 {
		return EnvironmentApp
	}
	if app := t.AppInfo(); app != nil && (app.Bundle != "" || app.ExtID != "" || app.StoreURL != "") {
		return EnvironmentApp
	}
	if brw := t.BrowserInfo(); brw != nil && brw.IsWebView == 1 {
		return EnvironmentWebView
	}
	return EnvironmentWeb
}
