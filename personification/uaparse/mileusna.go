package uaparse

import (
	"strings"

	"github.com/geniusrabbit/udetect"
	useragent "github.com/mileusna/useragent"
)

// Mileusna parses with github.com/mileusna/useragent. The zero value is
// ready to use and safe for concurrent use.
type Mileusna struct{}

// Parse implements [Parser].
func (Mileusna) Parse(ua string) Result {
	if ua == "" {
		return Result{}
	}
	p := useragent.Parse(ua)
	return Result{
		BrowserName:    p.Name,
		BrowserVersion: p.Version,
		OSName:         p.OS,
		OSVersion:      p.OSVersion,
		DeviceType:     mileusnaDeviceType(&p),
		Model:          mileusnaModel(p.Device),
		Bot:            p.Bot || p.Name == "curl" || p.Name == useragent.HeadlessChrome,
	}
}

func mileusnaDeviceType(ua *useragent.UserAgent) udetect.DeviceType {
	switch {
	case ua.Mobile:
		// mileusna marks phones and Android tablets; the detector's UA
		// rules tell the tablets apart
		return udetect.DeviceTypePhone
	case ua.Tablet:
		return udetect.DeviceTypeTablet
	case ua.Desktop:
		return udetect.DeviceTypePC
	case strings.Contains(ua.Name, "AppleTV"):
		return udetect.DeviceTypeTV
	case strings.Contains(ua.String, "PlayStation") || strings.Contains(ua.String, "Xbox"):
		return udetect.DeviceTypeSetTopBox
	}
	return udetect.DeviceTypeUnknown
}

// mileusnaModel drops the placeholder model of Chrome's reduced UA
// ("Android 10; K").
func mileusnaModel(m string) string {
	if m == "K" {
		return ""
	}
	return m
}
