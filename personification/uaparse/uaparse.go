// Package uaparse is the User-Agent parsing step of the person detector.
//
// A [Parser] turns a raw User-Agent string into a [Result]: browser and OS
// family with versions, device type, make and model, and a bot flag. The
// detector (personification/simple) only works with this interface: it maps
// the result onto the catalog, applies Client Hints and protocol data, and
// never looks at a concrete parser library. Switching libraries, or using one
// as the primary parser and another as a fallback, needs no detector change.
//
// Implementations:
//   - [Mileusna]: github.com/mileusna/useragent. Fast (about 1-2 µs), small,
//     knows the common families. The default primary parser.
//   - uaparse/uap: github.com/ua-parser/uap-go (uap-core regexes). Wide
//     coverage and device brand/model, but about 0.5 ms per uncached UA,
//     so it is used with an LRU cache, usually as the fallback.
package uaparse

import "github.com/geniusrabbit/udetect"

// Parser parses a User-Agent string. Implementations must be safe for
// concurrent use. An empty UA gives an empty Result.
type Parser interface {
	Parse(ua string) Result
}

// Result is what a parser read from a User-Agent. Empty fields are unknown.
// Names are the parser's best family names; the detector maps them onto
// catalog rows (match_name_exp / match_names), so a parser should use the
// common spellings ("Chrome", "Firefox", "Windows", "iOS", "macOS").
type Result struct {
	BrowserName    string
	BrowserVersion string
	OSName         string
	OSVersion      string
	DeviceType     udetect.DeviceType
	Make           string // device maker, e.g. "Samsung"
	Model          string // device model, e.g. "SM-S918B"
	Bot            bool   // crawler, script or headless client
}

// IsEmpty reports whether the parser recognised nothing.
func (r Result) IsEmpty() bool {
	return r.BrowserName == "" && r.OSName == "" && r.DeviceType == udetect.DeviceTypeUnknown &&
		r.Make == "" && r.Model == "" && !r.Bot
}

// ParserFunc adapts a function to [Parser].
type ParserFunc func(ua string) Result

// Parse calls f(ua).
func (f ParserFunc) Parse(ua string) Result { return f(ua) }
