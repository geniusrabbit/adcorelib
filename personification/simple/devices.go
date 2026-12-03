package simple

import (
	"errors"
	"regexp"
	"strings"

	"github.com/geniusrabbit/udetect"
)

// Matcher is a compiled catalog match_exp (type_device_maker / type_device_model):
//   - "$re$..." or "$regex$..." is a regular expression;
//   - "$wc$..." is a case-insensitive wildcard ('*' any run, '?' one character);
//   - anything else is a case-insensitive substring.
//
// The zero Matcher matches nothing.
type Matcher struct {
	re    *regexp.Regexp
	plain string // lower-case
}

// ErrEmptyMatch is returned for an empty match expression.
var ErrEmptyMatch = errors.New("empty match expression")

// NewMatcher compiles a catalog match expression.
func NewMatcher(exp string) (Matcher, error) {
	exp = strings.TrimSpace(exp)
	switch {
	case strings.HasPrefix(exp, "$regex$"):
		return regexMatcher(strings.TrimPrefix(exp, "$regex$"))
	case strings.HasPrefix(exp, "$re$"):
		return regexMatcher(strings.TrimPrefix(exp, "$re$"))
	case strings.HasPrefix(exp, "$wc$"):
		wc := strings.TrimSpace(strings.TrimPrefix(exp, "$wc$"))
		if wc == "" {
			return Matcher{}, ErrEmptyMatch
		}
		pattern := regexp.QuoteMeta(wc)
		pattern = strings.ReplaceAll(pattern, `\*`, `.*`)
		pattern = strings.ReplaceAll(pattern, `\?`, `.`)
		return regexMatcher("(?i)" + pattern)
	case exp == "":
		return Matcher{}, ErrEmptyMatch
	}
	return Matcher{plain: strings.ToLower(exp)}, nil
}

func regexMatcher(exp string) (Matcher, error) {
	if strings.TrimSpace(exp) == "" {
		return Matcher{}, ErrEmptyMatch
	}
	re, err := regexp.Compile(exp)
	if err != nil {
		return Matcher{}, err
	}
	return Matcher{re: re}, nil
}

// IsZero reports whether m matches nothing.
func (m Matcher) IsZero() bool { return m.re == nil && m.plain == "" }

// matchLen returns the length of the match in s, or 0 when m does not match.
// A longer match is a more specific catalog row ("iPad Air 2" over "iPad Air").
func (m Matcher) matchLen(s string) int {
	if s == "" {
		return 0
	}
	if m.re != nil {
		if loc := m.re.FindStringIndex(s); loc != nil {
			return max(loc[1]-loc[0], 1)
		}
		return 0
	}
	if m.plain != "" && strings.Contains(strings.ToLower(s), m.plain) {
		return len(m.plain)
	}
	return 0
}

// DeviceMaker is a type_device_maker row.
type DeviceMaker struct {
	Codename string
	Name     string
	Match    Matcher
}

// DeviceModel is a type_device_model row. ParentID is 0 for a series root.
type DeviceModel struct {
	ID       uint
	ParentID uint
	Codename string
	Maker    string // maker codename
	Type     udetect.DeviceType
	Match    Matcher
}

// DeviceCatalog resolves a device make/model string to a catalog model.
type DeviceCatalog struct {
	makers  []*DeviceMaker
	models  []*DeviceModel
	byMaker map[string]*DeviceMaker
	series  map[uint]uint // model ID -> root model ID, only for non-roots
}

// NewDeviceCatalog builds a catalog. Rows without a match expression are
// skipped. Order matters only for ties: the earlier row wins.
func NewDeviceCatalog(makers []*DeviceMaker, models []*DeviceModel) *DeviceCatalog {
	c := &DeviceCatalog{byMaker: make(map[string]*DeviceMaker, len(makers))}
	for _, m := range makers {
		if m == nil {
			continue
		}
		if _, ok := c.byMaker[m.Codename]; !ok {
			c.byMaker[m.Codename] = m
		}
		if !m.Match.IsZero() {
			c.makers = append(c.makers, m)
		}
	}
	parents := make(map[uint]uint, len(models))
	for _, m := range models {
		if m != nil {
			parents[m.ID] = m.ParentID
		}
	}
	c.series = make(map[uint]uint, len(models))
	for _, m := range models {
		if m == nil {
			continue
		}
		if root := seriesRoot(m.ID, parents); root != m.ID {
			c.series[m.ID] = root
		}
		if !m.Match.IsZero() {
			c.models = append(c.models, m)
		}
	}
	return c
}

// seriesRoot walks parent links up to the root model. A cycle or a missing
// parent stops the walk at the last known model.
func seriesRoot(id uint, parents map[uint]uint) uint {
	for range len(parents) {
		parent, ok := parents[id]
		if !ok || parent == 0 {
			return id
		}
		if _, known := parents[parent]; !known {
			return id
		}
		id = parent
	}
	return id
}

// SeriesOf returns the root model of id's series, or 0 when id is a root.
func (c *DeviceCatalog) SeriesOf(id uint) uint {
	if c == nil {
		return 0
	}
	return c.series[id]
}

// deviceMatch is the result of [DeviceCatalog.Detect].
type deviceMatch struct {
	model *DeviceModel
	maker *DeviceMaker
}

// Detect finds the model for a device. make is the reported manufacturer
// (OpenRTB device.make), model the model string (Sec-CH-UA-Model, OpenRTB
// device.model or the UA device token). The longest match wins; on a tie a
// series member beats its root. The maker comes from the model, else from
// the maker rows tried on make first and on model second.
func (c *DeviceCatalog) Detect(make, model string) deviceMatch {
	var res deviceMatch
	if c == nil || (make == "" && model == "") {
		return res
	}
	full := model
	if make != "" && model != "" && !strings.HasPrefix(strings.ToLower(model), strings.ToLower(make)) {
		full = make + " " + model
	}
	bestLen := 0
	for _, m := range c.models {
		n := max(m.Match.matchLen(model), m.Match.matchLen(full))
		if n == 0 {
			continue
		}
		if n > bestLen || (n == bestLen && res.model.ParentID == 0 && m.ParentID != 0) {
			res.model, bestLen = m, n
		}
	}
	if res.model != nil {
		res.maker = c.byMaker[res.model.Maker]
	}
	if res.maker == nil {
		res.maker = c.matchMaker(make)
	}
	if res.maker == nil {
		res.maker = c.matchMaker(model)
	}
	return res
}

func (c *DeviceCatalog) matchMaker(s string) *DeviceMaker {
	if s == "" {
		return nil
	}
	var (
		best    *DeviceMaker
		bestLen int
	)
	for _, m := range c.makers {
		if n := m.Match.matchLen(s); n > bestLen {
			best, bestLen = m, n
		}
	}
	return best
}

// deviceTypeFromModel refines the detected device type with the catalog
// model type. It only fills an unknown type or tells a tablet from a phone:
// the UA and RTB devicetype stay authoritative otherwise.
func deviceTypeFromModel(dt, modelType udetect.DeviceType) udetect.DeviceType {
	switch {
	case modelType == udetect.DeviceTypeUnknown:
		return dt
	case dt == udetect.DeviceTypeUnknown:
		return modelType
	case modelType == udetect.DeviceTypeTablet && (dt == udetect.DeviceTypeMobile || dt == udetect.DeviceTypePhone):
		return udetect.DeviceTypeTablet
	case dt == udetect.DeviceTypeMobile && modelType == udetect.DeviceTypePhone:
		// the catalog model tells a generic mobile device apart
		return udetect.DeviceTypePhone
	}
	return dt
}
