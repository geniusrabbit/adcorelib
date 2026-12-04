package simple

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"

	"github.com/google/uuid"

	"github.com/geniusrabbit/adcorelib/admodels/types"
	"github.com/geniusrabbit/adcorelib/personification/uaparse"
	"github.com/geniusrabbit/udetect"
)

// VersionItem is one catalog version row. Min/Max come from match_ver_min_exp
// and match_ver_max_exp. There is no further nesting.
type VersionItem struct {
	ID  uint
	Min types.Version
	Max types.Version
}

// Item is a parentless OS or browser family. Versions are the child rows.
type Item struct {
	ID       uint
	Name     string
	Versions []*VersionItem
	// UAPattern is the catalog match_ua_exp. It is only tried when no item
	// matches by name, so a broad pattern cannot override a name match.
	UAPattern *regexp.Regexp
}

// SimpleClient represents a simple implementation of the Client interface.
// The User-Agent is parsed by a [uaparse.Parser] ([uaparse.Mileusna] unless
// [SimpleClient.SetUAParsers] sets another), with an optional fallback parser
// for UAs whose family the primary one did not resolve to the catalog.
// The catalog can be replaced at runtime with [SimpleClient.SetCatalog]
// and [SimpleClient.SetDevices]; requests in flight keep the old one.
type SimpleClient struct {
	cat     atomic.Pointer[catalog]
	parsers atomic.Pointer[uaParsers]
	metrics atomic.Pointer[detectMetrics]
}

// uaParsers is the parser pair of a client. fallback may be nil.
type uaParsers struct {
	primary, fallback uaparse.Parser
}

var defaultParsers = uaParsers{primary: uaparse.Mileusna{}}

// SetUAParsers sets the primary User-Agent parser and an optional fallback.
// A nil primary keeps [uaparse.Mileusna]. The fallback runs only when the
// catalog has no family for the browser or OS that the primary parser, the
// UA rules and the rule fallback names gave, before the catalog
// match_ua_exp patterns. It is skipped for bots and empty UAs, so an
// expensive parser (uaparse/uap) runs on few requests.
func (s *SimpleClient) SetUAParsers(primary, fallback uaparse.Parser) {
	if primary == nil {
		primary = uaparse.Mileusna{}
	}
	s.parsers.Store(&uaParsers{primary: primary, fallback: fallback})
}

func (s *SimpleClient) uaParsers() *uaParsers {
	if p := s.parsers.Load(); p != nil {
		return p
	}
	return &defaultParsers
}

// catalog is one immutable snapshot of the lookup data.
type catalog struct {
	browsers, oss catalogIndex
	devices       *DeviceCatalog
}

// catalogIndex is a case-insensitive name index over an item list.
// The first item with a name wins, as in a linear scan.
type catalogIndex struct {
	byName   map[string]*Item
	patterns []*Item
}

func newCatalogIndex(list []*Item) catalogIndex {
	idx := catalogIndex{byName: make(map[string]*Item, len(list))}
	for _, item := range list {
		if item == nil {
			continue
		}
		key := strings.ToLower(item.Name)
		if _, ok := idx.byName[key]; !ok {
			idx.byName[key] = item
		}
		if item.UAPattern != nil {
			idx.patterns = append(idx.patterns, item)
		}
	}
	sortBySpecificity(idx.patterns)
	return idx
}

// New returns a SimpleClient with the given catalog lists.
// The lists must not be changed afterwards: lookups use an index built here.
func New(browsers, os []*Item) *SimpleClient {
	s := &SimpleClient{}
	s.SetCatalog(browsers, os)
	return s
}

// SetCatalog replaces the browser and OS lists. The device catalog is kept.
func (s *SimpleClient) SetCatalog(browsers, os []*Item) {
	next := &catalog{browsers: newCatalogIndex(browsers), oss: newCatalogIndex(os)}
	if cur := s.cat.Load(); cur != nil {
		next.devices = cur.devices
	}
	s.cat.Store(next)
}

// SetDevices replaces the device maker/model catalog. nil disables device detection.
func (s *SimpleClient) SetDevices(devices *DeviceCatalog) {
	next := &catalog{devices: devices}
	if cur := s.cat.Load(); cur != nil {
		next.browsers, next.oss = cur.browsers, cur.oss
	}
	s.cat.Store(next)
}

func (s *SimpleClient) snapshot() *catalog {
	if cat := s.cat.Load(); cat != nil {
		return cat
	}
	return &emptyCatalog
}

var emptyCatalog catalog

func (s *SimpleClient) Detect(ctx context.Context, req *udetect.Request) (*udetect.Response, error) {
	if isEmpty(req.UID) {
		req.UID = uuid.New()
	}
	if isEmpty(req.SessID) {
		req.SessID = uuid.New()
	}
	parsers := s.uaParsers()
	ua := parsers.primary.Parse(req.UA)
	d := detected{
		osName:     ua.OSName,
		osVersion:  ua.OSVersion,
		brName:     ua.BrowserName,
		brVersion:  ua.BrowserVersion,
		deviceType: ua.DeviceType,
		make:       ua.Make,
		model:      ua.Model,
	}
	bot := ua.Bot || isBotUA(req.UA)
	applyUARules(&d, req.UA)
	applyClientHints(&d, req.ClientHints)
	cat := s.snapshot()

	// Catalog resolution, cheapest first: the detected name and the rule
	// fallback name, then the fallback parser, then the catalog UA patterns.
	osID, osVerID := cat.oss.resolveName(&d.osName, &d.osVersion, d.osFallback, "")
	brID, brVerID := cat.browsers.resolveName(&d.brName, &d.brVersion, d.brFallback, d.brFallbackVersion)
	osStep, brStep := stepOf(osID, stepName), stepOf(brID, stepName)
	if (osID == 0 || brID == 0) && parsers.fallback != nil && req.UA != "" && !bot {
		fb := parsers.fallback.Parse(req.UA)
		bot = fb.Bot
		if osID == 0 {
			if osID, osVerID = cat.oss.lookup(fb.OSName, fb.OSVersion); osID != 0 {
				d.osName, d.osVersion, osStep = fb.OSName, fb.OSVersion, stepFallbackParser
			}
		}
		if brID == 0 {
			if brID, brVerID = cat.browsers.lookup(fb.BrowserName, fb.BrowserVersion); brID != 0 {
				d.brName, d.brVersion, brStep = fb.BrowserName, fb.BrowserVersion, stepFallbackParser
			}
		}
		if d.make == "" && d.model == "" {
			d.make, d.model = fb.Make, fb.Model
		}
		if d.deviceType == udetect.DeviceTypeUnknown {
			d.deviceType = fb.DeviceType
		}
	}
	if osID == 0 {
		osID, osVerID = cat.oss.resolvePattern(&d.osName, &d.osVersion, req.UA)
		osStep = stepOf(osID, stepPattern)
	}
	if brID == 0 {
		brID, brVerID = cat.browsers.resolvePattern(&d.brName, &d.brVersion, req.UA)
		brStep = stepOf(brID, stepPattern)
	}
	if req.ClientHints != nil {
		if name, ver, id, verID, generic, ok := cat.browserFromHints(req.ClientHints.Brands); ok && (!generic || brID == 0) {
			// A bare "Chromium" brand only fills a gap: the UA result is
			// more specific for forks that do not send their own brand.
			d.brName, d.brVersion, brID, brVerID, brStep = name, ver, id, verID, stepHints
		}
	}
	s.observe(osStep, brStep)
	var deviceID, seriesID uint
	if dm := cat.devices.Detect(d.make, d.model); dm.model != nil || dm.maker != nil {
		if dm.model != nil {
			deviceID = dm.model.ID
			seriesID = cat.devices.SeriesOf(deviceID)
			d.deviceType = deviceTypeFromModel(d.deviceType, dm.model.Type)
		}
		if dm.maker != nil && d.make == "" {
			d.make = dm.maker.Name
		}
	}
	resp := &udetect.Response{
		User: &udetect.User{
			UUID:      req.UID,
			SessionID: req.SessID.String(),
		},
		Device: &udetect.Device{
			ID:         deviceID,
			SeriesID:   seriesID,
			Make:       d.make,
			Model:      d.model,
			DeviceType: d.deviceType,
			OS: &udetect.OS{
				ID:        osID,
				VersionID: osVerID,
				Name:      d.osName,
				Version:   d.osVersion,
			},
			Browser: &udetect.Browser{
				ID:              uint64(brID),
				VersionID:       uint64(brVerID),
				Name:            d.brName,
				Version:         d.brVersion,
				DNT:             req.DNT,
				LMT:             req.LMT,
				AdBlock:         req.AdBlock,
				PrivateBrowsing: req.PrivateBrowsing,
				Extensions:      req.Extensions,
				IsWebView:       b2i[int8](d.webView),
				IsRobot:         b2i[int8](bot),
				Languages:       req.Languages,
				PrimaryLanguage: req.PrimaryLanguage,
				JS:              req.JS,
				UA:              req.UA,
				Ref:             req.Ref,
				Width:           req.Width,
				Height:          req.Height,
				FlashVer:        req.FlashVer,
			},
		},
	}
	return resp, nil
}

func (s *SimpleClient) browserGet(name, version string) (rootID, versionID uint) {
	return s.snapshot().browsers.lookup(name, version)
}

// browserFromHints resolves Client Hints brands against the browser catalog.
// It returns ok=false when no brand is a catalog family, so the UA result stays.
// generic reports that only the "Chromium" brand matched.
func (c *catalog) browserFromHints(brands []udetect.BrandVersion) (name, version string, id, versionID uint, generic, ok bool) {
	for _, b := range brandCandidates(brands) {
		names := [2]string{b.Brand, brandAliases[strings.ToLower(b.Brand)]}
		for _, n := range names {
			if n == "" {
				continue
			}
			if id, versionID = c.browsers.lookup(n, b.Version); id != 0 {
				return n, b.Version, id, versionID, strings.EqualFold(b.Brand, "Chromium"), true
			}
		}
	}
	return "", "", 0, 0, false, false
}

// resolveName finds the catalog family for a detected name: the name
// itself, then the rule fallback name. fallbackVersion, when set, is the
// version of the fallback family (it differs from the name's version for
// in-app browsers mapped onto their engine).
func (idx catalogIndex) resolveName(name, version *string, fallback, fallbackVersion string) (rootID, versionID uint) {
	if rootID, versionID = idx.lookup(*name, *version); rootID != 0 {
		return rootID, versionID
	}
	fbVersion := *version
	if fallbackVersion != "" {
		fbVersion = fallbackVersion
	}
	if rootID, versionID = idx.lookup(fallback, fbVersion); rootID != 0 {
		*name, *version = fallback, fbVersion
		return rootID, versionID
	}
	return 0, 0
}

// resolvePattern finds the family by the catalog match_ua_exp patterns. A
// match takes the version that follows the matched token in the UA (the
// parser version belongs to another family) and renames the result to the
// catalog name.
func (idx catalogIndex) resolvePattern(name, version *string, ua string) (rootID, versionID uint) {
	item, ver := idx.matchUA(ua)
	if item == nil {
		return 0, 0
	}
	*name, *version = item.Name, ver
	return item.ID, matchVersion(item.Versions, types.IgnoreParseVersion(ver))
}

// lookup finds the family by name through the index.
func (idx catalogIndex) lookup(name, version string) (rootID, versionID uint) {
	if name == "" {
		return 0, 0
	}
	if item := idx.byName[strings.ToLower(name)]; item != nil {
		return item.ID, matchVersion(item.Versions, types.IgnoreParseVersion(version))
	}
	return 0, 0
}

// matchUA returns the most specific family whose UA pattern matches ua (see
// [sortBySpecificity]) and the version written right after the matched
// token ("Edg" + "/131.0" -> "131.0"), or "" when there is none.
func (idx catalogIndex) matchUA(ua string) (*Item, string) {
	if ua == "" {
		return nil, ""
	}
	for _, item := range idx.patterns {
		if loc := item.UAPattern.FindStringIndex(ua); loc != nil {
			return item, versionAfter(ua[loc[1]:])
		}
	}
	return nil, ""
}

// versionAfter reads a dotted version at the start of s, after an optional
// "/" or " " separator.
func versionAfter(s string) string {
	if s != "" && (s[0] == '/' || s[0] == ' ') {
		s = s[1:]
	}
	end := 0
	for end < len(s) && (s[end] >= '0' && s[end] <= '9' || s[end] == '.' && end > 0) {
		end++
	}
	return strings.TrimRight(s[:end], ".")
}

// specificityUAs are common user agents. A pattern that matches many of them
// ("Chrome", "Safari", "Linux") is generic, one that matches few ("CriOS",
// "YaBrowser", "Edg") names a specific family. The fallback tries specific
// patterns first, so a Yandex UA with an unknown name is Yandex, not Chrome.
var specificityUAs = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/131.0.6778.73 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0",
	"Mozilla/5.0 (Android 14; Mobile; rv:133.0) Gecko/133.0 Firefox/133.0",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0",
}

// sortBySpecificity orders patterns by how many [specificityUAs] they match,
// fewest first. Equal counts keep the catalog order.
func sortBySpecificity(items []*Item) {
	score := make(map[*Item]int, len(items))
	for _, item := range items {
		for _, ua := range specificityUAs {
			if item.UAPattern.MatchString(ua) {
				score[item]++
			}
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return score[items[i]] < score[items[j]] })
}

// matchVersion picks the child whose range contains ua: Min <= ua < Max.
// An empty Max is unbounded. An empty Min is not a range. Overlaps keep the greater Min.
func matchVersion(items []*VersionItem, ua types.Version) uint {
	var best *VersionItem
	for _, item := range items {
		if item == nil || item.Min.IsEmpty() {
			continue
		}
		if ua.Less(item.Min) {
			continue
		}
		if !item.Max.IsEmpty() && !ua.Less(item.Max) {
			continue
		}
		if best == nil || best.Min.Less(item.Min) {
			best = item
		}
	}
	if best == nil {
		return 0
	}
	return best.ID
}
