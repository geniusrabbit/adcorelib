package basefilter

import (
	"errors"
	"fmt"
	"strings"

	"github.com/geniusrabbit/adcorelib/admodels/types"
)

// ErrInvalidVersionRange is returned by [NewVersionRange] for a bad range.
var ErrInvalidVersionRange = errors.New("invalid version range")

// VersionRange targets versions of one OS or browser family:
// Min <= version < maxExcl. An empty Min has no lower bound and an empty max
// no upper bound. The upper bound given by the user is inclusive at its own
// precision: "17" covers every 17.x, "17.2" every 17.2.x.
type VersionRange struct {
	FamilyID uint64
	Min      types.Version
	maxExcl  types.Version
}

// NewVersionRange builds a range for familyID from version strings such as
// "12", "15.4" or "" (unbounded).
func NewVersionRange(familyID uint64, minStr, maxStr string) (VersionRange, error) {
	r := VersionRange{FamilyID: familyID}
	if familyID == 0 {
		return r, fmt.Errorf("%w: family ID is required", ErrInvalidVersionRange)
	}
	var err error
	if minStr = strings.TrimSpace(minStr); minStr != "" {
		if r.Min, err = types.ParseVersion(minStr); err != nil {
			return r, fmt.Errorf("%w: min %q: %v", ErrInvalidVersionRange, minStr, err)
		}
	}
	if maxStr = strings.TrimSpace(maxStr); maxStr != "" {
		maxV, err := types.ParseVersion(maxStr)
		if err != nil {
			return r, fmt.Errorf("%w: max %q: %v", ErrInvalidVersionRange, maxStr, err)
		}
		r.maxExcl = nextAtPrecision(maxV, strings.Count(maxStr, ".")+1)
		if !r.Min.Less(r.maxExcl) {
			return r, fmt.Errorf("%w: min %q is above max %q", ErrInvalidVersionRange, minStr, maxStr)
		}
	}
	return r, nil
}

// nextAtPrecision returns the smallest version above every version that
// starts with v at the given number of components.
func nextAtPrecision(v types.Version, parts int) types.Version {
	switch {
	case parts <= 1:
		return types.Version{Major: v.Major + 1}
	case parts == 2:
		return types.Version{Major: v.Major, Minor: v.Minor + 1}
	default:
		return types.Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1}
	}
}

// Contains reports whether version of familyID is in the range. An unknown
// (empty) version never matches: a bounded range cannot be proven.
func (r VersionRange) Contains(familyID uint64, version types.Version) bool {
	if familyID == 0 || familyID != r.FamilyID || version.IsEmpty() {
		return false
	}
	if version.Less(r.Min) {
		return false
	}
	return r.maxExcl.IsEmpty() || version.Less(r.maxExcl)
}

func rangesContain(ranges []VersionRange, familyID uint64, version string) bool {
	if len(ranges) == 0 || familyID == 0 {
		return false
	}
	v := types.IgnoreParseVersion(version)
	for _, r := range ranges {
		if r.Contains(familyID, v) {
			return true
		}
	}
	return false
}
