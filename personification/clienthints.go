package personification

import (
	"strings"

	"github.com/geniusrabbit/udetect"
	"github.com/valyala/fasthttp"
)

// AcceptCHValue lists the User-Agent Client Hints the ad server asks browsers
// for (Accept-CH response header). Low-entropy hints (Sec-CH-UA,
// Sec-CH-UA-Mobile, Sec-CH-UA-Platform) are sent anyway; the others arrive on
// later requests from browsers that honour Accept-CH for this origin.
const AcceptCHValue = "Sec-CH-UA, Sec-CH-UA-Mobile, Sec-CH-UA-Platform, " +
	"Sec-CH-UA-Platform-Version, Sec-CH-UA-Full-Version-List, Sec-CH-UA-Model"

// ClientHintsFromHeaders reads the Sec-CH-UA* request headers.
// It returns nil when none is present.
func ClientHintsFromHeaders(h *fasthttp.RequestHeader) *udetect.ClientHints {
	if h == nil {
		return nil
	}
	ch := &udetect.ClientHints{
		Platform:        parseSFString(h.Peek("Sec-CH-UA-Platform")),
		PlatformVersion: parseSFString(h.Peek("Sec-CH-UA-Platform-Version")),
		Model:           parseSFString(h.Peek("Sec-CH-UA-Model")),
		Architecture:    parseSFString(h.Peek("Sec-CH-UA-Arch")),
		Bitness:         parseSFString(h.Peek("Sec-CH-UA-Bitness")),
		Mobile:          parseSFBool(h.Peek("Sec-CH-UA-Mobile")),
	}
	if list := h.Peek("Sec-CH-UA-Full-Version-List"); len(list) > 0 {
		ch.Brands = ParseBrandList(string(list))
	}
	if len(ch.Brands) == 0 {
		ch.Brands = ParseBrandList(string(h.Peek("Sec-CH-UA")))
	}
	if ch.IsEmpty() {
		return nil
	}
	return ch
}

// ParseBrandList parses a Sec-CH-UA style structured-field list:
//
//	"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"
//
// Quoted strings may contain ',', ';' and '=' (GREASE brands do).
// Entries without a brand are dropped.
func ParseBrandList(s string) []udetect.BrandVersion {
	var res []udetect.BrandVersion
	for _, item := range splitSF(s, ',') {
		params := splitSF(item, ';')
		if len(params) == 0 {
			continue
		}
		bv := udetect.BrandVersion{Brand: unquoteSF(params[0])}
		for _, p := range params[1:] {
			key, val, ok := strings.Cut(strings.TrimSpace(p), "=")
			if ok && strings.TrimSpace(key) == "v" {
				bv.Version = unquoteSF(val)
			}
		}
		if bv.Brand != "" {
			res = append(res, bv)
		}
	}
	return res
}

// splitSF splits s on sep outside of double quotes.
func splitSF(s string, sep byte) []string {
	var (
		parts   []string
		start   int
		inQuote bool
	)
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' && inQuote:
			i++ // skip the escaped character
		case c == '"':
			inQuote = !inQuote
		case c == sep && !inQuote:
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		parts = append(parts, s[start:])
	}
	return parts
}

// unquoteSF trims spaces and the surrounding quotes of a structured-field
// string, and resolves \" and \\ escapes.
func unquoteSF(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
		if strings.IndexByte(s, '\\') >= 0 {
			s = strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(s)
		}
	}
	return s
}

func parseSFString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unquoteSF(string(b))
}

// parseSFBool parses a structured-field boolean ("?1" / "?0").
func parseSFBool(b []byte) *bool {
	switch strings.TrimSpace(string(b)) {
	case "?1":
		v := true
		return &v
	case "?0":
		v := false
		return &v
	}
	return nil
}
