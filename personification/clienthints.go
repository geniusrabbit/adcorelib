package personification

import (
	"strings"

	"github.com/geniusrabbit/udetect"
	"github.com/valyala/fasthttp"
)

// AcceptCHValue lists the User-Agent Client Hints the ad server asks browsers
// for (Accept-CH response header). Low-entropy hints (Sec-CH-UA,
// Sec-CH-UA-Mobile, Sec-CH-UA-Platform) are sent anyway.
//
// Browsers honour Accept-CH only on top-level navigations to the ad server's
// own origin. An ad request from a publisher page is a third-party
// subresource: it gets the high-entropy hints only when the page delegates
// them (Permissions-Policy or <meta http-equiv="Delegate-CH">), so the ad
// client sends them in the query instead, see [ClientHintsFromRequest].
// Critical-CH is not used for the same reason: it applies to navigations only.
const AcceptCHValue = "Sec-CH-UA, Sec-CH-UA-Mobile, Sec-CH-UA-Platform, " +
	"Sec-CH-UA-Platform-Version, Sec-CH-UA-Full-Version-List, Sec-CH-UA-Model"

// Client Hints header names read by the detector.
const (
	HeaderCHUA                = "Sec-CH-UA"
	HeaderCHUAFullVersionList = "Sec-CH-UA-Full-Version-List"
	HeaderCHUAPlatform        = "Sec-CH-UA-Platform"
	HeaderCHUAPlatformVersion = "Sec-CH-UA-Platform-Version"
	HeaderCHUAModel           = "Sec-CH-UA-Model"
	HeaderCHUAArch            = "Sec-CH-UA-Arch"
	HeaderCHUABitness         = "Sec-CH-UA-Bitness"
	HeaderCHUAMobile          = "Sec-CH-UA-Mobile"
)

// ClientHintsFromHeaders reads the Sec-CH-UA* request headers.
// It returns nil when none is present.
//
// Only SSP endpoints, where the browser itself sends the request, read hints
// from headers; [Signature.Whois] uses [ClientHintsFromRequest], which adds
// the ad client's query hints. DSP protocols carry them in the protocol: use
// [ClientHintsFromQuery] or the OpenRTB device.sua mapping.
func ClientHintsFromHeaders(h *fasthttp.RequestHeader) *udetect.ClientHints {
	if h == nil {
		return nil
	}
	return clientHintsFrom(func(header string) string { return string(h.Peek(header)) })
}

// ClientHintsFromRequest reads the Client Hints of an SSP request: the
// Sec-CH-UA* headers the browser sent, and for every hint the headers lack,
// the ch-ua* query parameters the ad client (adview) adds from
// navigator.userAgentData.getHighEntropyValues().
//
// An ad request from a publisher page is a cross-origin subresource:
// browsers send only Sec-CH-UA, -Mobile and -Platform to the ad server unless
// the page delegates more (Permissions-Policy / Delegate-CH). The query
// carries the OS version, the model and the full browser versions in the
// meantime. A header always wins over the same hint in the query.
//
// It returns nil when neither has a hint.
func ClientHintsFromRequest(req *fasthttp.Request) *udetect.ClientHints {
	if req == nil {
		return nil
	}
	args := req.URI().QueryArgs()
	return clientHintsFrom(func(header string) string {
		if v := strings.TrimSpace(string(req.Header.Peek(header))); v != "" {
			return v
		}
		for _, key := range QueryClientHintKeys[header] {
			if v := strings.TrimSpace(string(args.Peek(key))); v != "" {
				return v
			}
		}
		return ""
	})
}

// QueryClientHintKeys maps each Client Hints header to the query parameter
// names partners use for it, in priority order: the first non-empty one wins.
// Documented partner spellings ("ch-ua-*" for push and directclick,
// "sec-ch-uaplatform" for modirect) come before the standard header names.
// It is the one table for every DSP protocol that passes hints in the query
// (push, directclick, modirect, ...).
var QueryClientHintKeys = map[string][]string{
	HeaderCHUA:                {"ch-ua", "sec-ch-ua"},
	HeaderCHUAFullVersionList: {"ch-ua-full-version-list", "sec-ch-ua-fullversion-list", "sec-ch-ua-full-version-list"},
	HeaderCHUAPlatform:        {"ch-ua-platform", "sec-ch-uaplatform", "sec-ch-ua-platform"},
	HeaderCHUAPlatformVersion: {"ch-ua-platform-version", "sec-ch-uaplatform-version", "sec-ch-ua-platform-version"},
	HeaderCHUAModel:           {"ch-ua-model", "sec-ch-ua-model"},
	HeaderCHUAArch:            {"ch-ua-arch", "sec-ch-ua-arch"},
	HeaderCHUABitness:         {"ch-ua-bitness", "sec-ch-ua-bitness"},
	HeaderCHUAMobile:          {"ch-ua-mobile", "sec-ch-ua-mobile"},
}

// ClientHintsFromQuery reads Client Hints from query parameters named in
// [QueryClientHintKeys]. Values use the header syntax ("Windows" quoted or
// not, "?1" or "1" for mobile). It never reads request headers, so the HTTP
// headers of a server-to-server call cannot leak into the visitor's hints.
// It returns nil when none is present.
func ClientHintsFromQuery(args *fasthttp.Args) *udetect.ClientHints {
	if args == nil {
		return nil
	}
	return clientHintsFrom(func(header string) string {
		for _, key := range QueryClientHintKeys[header] {
			if v := strings.TrimSpace(string(args.Peek(key))); v != "" {
				return v
			}
		}
		return ""
	})
}

// clientHintsFrom builds hints from header values returned by get.
func clientHintsFrom(get func(header string) string) *udetect.ClientHints {
	ch := &udetect.ClientHints{
		Platform:        unquoteSF(get(HeaderCHUAPlatform)),
		PlatformVersion: unquoteSF(get(HeaderCHUAPlatformVersion)),
		Model:           unquoteSF(get(HeaderCHUAModel)),
		Architecture:    unquoteSF(get(HeaderCHUAArch)),
		Bitness:         unquoteSF(get(HeaderCHUABitness)),
		Mobile:          parseSFBool(get(HeaderCHUAMobile)),
	}
	if list := get(HeaderCHUAFullVersionList); list != "" {
		ch.Brands = ParseBrandList(list)
	}
	if len(ch.Brands) == 0 {
		ch.Brands = ParseBrandList(get(HeaderCHUA))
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

// parseSFBool parses a structured-field boolean ("?1" / "?0"). Query
// parameters also come as "1" / "0" or quoted, which is accepted too.
func parseSFBool(s string) *bool {
	switch strings.Trim(strings.TrimSpace(s), `"`) {
	case "?1", "1":
		v := true
		return &v
	case "?0", "0":
		v := false
		return &v
	}
	return nil
}
