package adtype

import "testing"

func BenchmarkGenSomeID(b *testing.B) {
	for b.Loop() {
		_ = GenSomeID()
	}
}

func BenchmarkGenSomeIDParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = GenSomeID()
		}
	})
}
