package simple

import (
	"context"
	"regexp"
	"strings"
	"sync/atomic"

	"github.com/google/uuid"
	useragent "github.com/mileusna/useragent"

	"github.com/geniusrabbit/adcorelib/admodels/types"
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

// SimpleClient represents a simple implementation of the Client interface
// that uses the mileusna/useragent package for user-agent parsing.
// The catalog can be replaced at runtime with [SimpleClient.SetCatalog]
// and [SimpleClient.SetDevices]; requests in flight keep the old one.
type SimpleClient struct {
	cat atomic.Pointer[catalog]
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
	ua := useragent.Parse(req.UA)
	d := detected{
		osName:     ua.OS,
		osVersion:  ua.OSVersion,
		brName:     ua.Name,
		brVersion:  ua.Version,
		deviceType: deviceType(&ua),
		model:      uaModel(ua.Device),
	}
	applyUARules(&d, req.UA)
	applyClientHints(&d, req.ClientHints)
	cat := s.snapshot()
	osID, osVerID := cat.oss.lookup(d.osName, d.osVersion)
	if osID == 0 {
		osID = cat.oss.matchUA(req.UA)
	}
	brID, brVerID := cat.browsers.lookup(d.brName, d.brVersion)
	if brID == 0 {
		brID = cat.browsers.matchUA(req.UA)
	}
	if req.ClientHints != nil {
		if name, ver, id, verID, ok := cat.browserFromHints(req.ClientHints.Brands); ok {
			d.brName, d.brVersion, brID, brVerID = name, ver, id, verID
		}
	}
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
				IsWebView:       b2i[int8](d.webView),
				IsRobot:         b2i[int8](ua.Bot || ua.Name == "curl" || ua.Name == useragent.HeadlessChrome || isBotUA(req.UA)),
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
func (c *catalog) browserFromHints(brands []udetect.BrandVersion) (name, version string, id, versionID uint, ok bool) {
	for _, b := range brandCandidates(brands) {
		names := [2]string{b.Brand, brandAliases[strings.ToLower(b.Brand)]}
		for _, n := range names {
			if n == "" {
				continue
			}
			if id, versionID = c.browsers.lookup(n, b.Version); id != 0 {
				return n, b.Version, id, versionID, true
			}
		}
	}
	return "", "", 0, 0, false
}

func (s *SimpleClient) osGet(name, version string) (rootID, versionID uint) {
	return s.snapshot().oss.lookup(name, version)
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

// matchUA returns the first family whose UA pattern matches ua. No version
// is resolved: the version in the UA belongs to whatever mileusna parsed.
func (idx catalogIndex) matchUA(ua string) uint {
	if ua == "" {
		return 0
	}
	for _, item := range idx.patterns {
		if item.UAPattern.MatchString(ua) {
			return item.ID
		}
	}
	return 0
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
