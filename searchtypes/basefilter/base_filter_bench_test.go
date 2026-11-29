package basefilter

import (
	"strconv"
	"testing"

	"github.com/geniusrabbit/adcorelib/admodels/types"
	"github.com/geniusrabbit/udetect"
)

// BenchmarkBaseFilterScan measures the linear targeting pass of the
// in-memory source (one Test per candidate ad). The stub target allocates in
// GeoInfo, so absolute numbers are a little higher than with a real request.

// benchFilters builds n campaign-like filters: country lists of 1-10
// countries, about half with OS and device-type lists, some with ranges.
func benchFilters(b *testing.B, n int) []*BaseFilter {
	b.Helper()
	filters := make([]*BaseFilter, n)
	for i := range filters {
		fl := &BaseFilter{}
		countries := make([]uint64, 0, 10)
		for c := 0; c <= i%10; c++ {
			countries = append(countries, uint64(1+(i+c*7)%200))
		}
		fl.SetCountries(countries, true)
		if i%2 == 0 {
			fl.SetOS([]uint64{10, 20}, true)
			fl.SetDeviceTypes([]uint64{1}, true)
		}
		if i%5 == 0 {
			r, err := NewVersionRange(10, "12", "")
			if err != nil {
				b.Fatal(err)
			}
			fl.SetOSVersionRanges([]VersionRange{r})
		}
		if i%7 == 0 {
			fl.SetEnvironments(0, EnvironmentWebView)
		}
		filters[i] = fl
	}
	return filters
}

func BenchmarkBaseFilterScan(b *testing.B) {
	var target types.TargetPointer = stubTarget{
		os:      &types.OSInfo{ID: 10, Version: "14"},
		browser: &types.BrowserInfo{ID: 5, Version: "124"},
		device:  &types.DeviceInfo{DeviceType: udetect.DeviceTypePhone},
	}
	for _, n := range []int{1_000, 10_000} {
		filters := benchFilters(b, n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				pass := 0
				for _, fl := range filters {
					if fl.Test(target) == nil {
						pass++
					}
				}
				_ = pass
			}
		})
	}
}
