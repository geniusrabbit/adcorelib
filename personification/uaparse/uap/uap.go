// Package uap is a [uaparse.Parser] on github.com/ua-parser/uap-go, the Go
// port of the uap-core regexes.
//
// uap-core knows far more families and device models than the default
// parser, but a parse runs hundreds of regexes: about 0.5 ms per uncached
// UA against about 1.5 µs for [uaparse.Mileusna]. Results are kept in an LRU
// cache keyed by the UA string, so repeated UAs cost a map lookup. The
// detector uses it as the fallback for UAs whose family the primary parser
// did not resolve to the catalog, which keeps the expensive path rare.
package uap

import (
	"strings"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/ua-parser/uap-go/uaparser"

	"github.com/geniusrabbit/adcorelib/personification/uaparse"
	"github.com/geniusrabbit/udetect"
)

// DefaultCacheSize is the number of UAs kept when New gets size <= 0.
// One entry is the UA string plus a small result, a few hundred bytes.
const DefaultCacheSize = 20000

// Parser parses with uap-core and caches the results. It is safe for
// concurrent use.
type Parser struct {
	parser *uaparser.Parser
	cache  *lru.Cache[string, uaparse.Result]
}

var _ uaparse.Parser = (*Parser)(nil)

// New compiles the embedded uap-core regexes (it takes a moment, call it at
// startup) and returns a parser with an LRU cache of cacheSize UAs.
func New(cacheSize int) (*Parser, error) {
	if cacheSize <= 0 {
		cacheSize = DefaultCacheSize
	}
	// uap-go keeps its own cache per component; ours caches the mapped
	// result, so the library cache is kept minimal (it must be positive).
	p, err := uaparser.New(uaparser.WithCacheSize(1))
	if err != nil {
		return nil, err
	}
	cache, err := lru.New[string, uaparse.Result](cacheSize)
	if err != nil {
		return nil, err
	}
	return &Parser{parser: p, cache: cache}, nil
}

// Parse implements [uaparse.Parser].
func (p *Parser) Parse(ua string) uaparse.Result {
	if ua == "" {
		return uaparse.Result{}
	}
	if res, ok := p.cache.Get(ua); ok {
		return res
	}
	res := p.parse(ua)
	p.cache.Add(ua, res)
	return res
}

// CacheLen is the number of cached UAs.
func (p *Parser) CacheLen() int { return p.cache.Len() }

func (p *Parser) parse(ua string) uaparse.Result {
	client := p.parser.Parse(ua)
	res := uaparse.Result{}
	if client.UserAgent != nil && !isOther(client.UserAgent.Family) {
		res.BrowserName = mapName(browserNames, client.UserAgent.Family)
		res.BrowserVersion = joinVersion(client.UserAgent.Major, client.UserAgent.Minor, client.UserAgent.Patch)
	}
	if client.Os != nil && !isOther(client.Os.Family) {
		res.OSName = mapName(osNames, client.Os.Family)
		res.OSVersion = joinVersion(client.Os.Major, client.Os.Minor, client.Os.Patch)
	}
	if client.Device != nil {
		switch {
		case client.Device.Family == "Spider":
			res.Bot = true
		case !isOther(client.Device.Family):
			res.Make = cleanBrand(client.Device.Brand)
			res.Model = cleanModel(client.Device.Model)
			res.DeviceType = deviceType(client.Device)
		}
	}
	return res
}

// deviceType is what the uap device tells for sure. uap-core has no device
// type field, so only the unambiguous Apple families are typed; the
// detector's own rules decide the rest.
func deviceType(d *uaparser.Device) udetect.DeviceType {
	if d.Brand != "Apple" {
		return udetect.DeviceTypeUnknown
	}
	switch {
	case strings.HasPrefix(d.Model, "iPhone"), strings.HasPrefix(d.Model, "iPod"):
		return udetect.DeviceTypePhone
	case strings.HasPrefix(d.Model, "iPad"):
		return udetect.DeviceTypeTablet
	case d.Model == "Mac":
		return udetect.DeviceTypePC
	case strings.HasPrefix(d.Model, "AppleTV"):
		return udetect.DeviceTypeSetTopBox
	}
	return udetect.DeviceTypeUnknown
}

func isOther(family string) bool {
	return family == "" || family == "Other"
}

func mapName(table map[string]string, family string) string {
	if name, ok := table[strings.ToLower(family)]; ok {
		return name
	}
	return family
}

func joinVersion(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p == "" {
			break
		}
		out = append(out, p)
	}
	return strings.Join(out, ".")
}

func cleanBrand(b string) string {
	switch b {
	case "", "Generic", "Generic_Android", "Generic_Inettv", "Spider":
		return ""
	}
	return b
}

func cleanModel(m string) string {
	switch m {
	case "", "K", "Smartphone", "Tablet", "Feature Phone":
		return ""
	}
	return m
}

// browserNames maps uap-core browser families onto the detector's catalog
// names (match_name_exp). A family missing here is passed through; a catalog
// row can still match it by match_names.
var browserNames = map[string]string{
	"chrome mobile":              "Chrome",
	"chrome mobile ios":          "Chrome iOS",
	"chrome mobile webview":      "Android WebView",
	"chrome webview":             "Android WebView",
	"headlesschrome":             "Chrome",
	"firefox mobile":             "Firefox",
	"firefox ios":                "Firefox iOS",
	"mobile safari":              "Mobile Safari",
	"mobile safari ui/wkwebview": "Mobile Safari",
	"edge mobile":                "Edge",
	"ie":                         "Internet Explorer",
	"ie mobile":                  "Internet Explorer",
	"opera mobile":               "Opera",
	"opera touch":                "Opera",
	"duckduckgo mobile":          "DuckDuckGo",
	"qq browser mobile":          "QQ Browser",
	"miuibrowser":                "MIUI Browser",
	"coccoc":                     "Coc Coc",
	"android":                    "Android Browser",
	"facebook messenger":         "Facebook",
	"google":                     "Google App",
}

// osNames maps uap-core OS families onto the catalog names.
var osNames = map[string]string{
	"mac os x": "macOS",
	"mac os":   "macOS",
	"cpu os":   "iOS",
	"iphone":   "iOS",
	"red hat":  "RHEL",
	"suse":     "SUSE Linux",
	"kindle":   "Fire OS",
}
