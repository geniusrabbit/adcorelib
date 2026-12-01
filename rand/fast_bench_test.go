package rand

import "testing"

var sink int

func BenchmarkFastPositiveIntn(b *testing.B) {
	s := 0
	for b.Loop() {
		s += FastPositiveIntn(7)
	}
	sink = s
}

func BenchmarkFastPositiveIntnParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		s := 0
		for pb.Next() {
			s += FastPositiveIntn(7)
		}
		sink = s
	})
}
