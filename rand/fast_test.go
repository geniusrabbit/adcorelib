package rand

import "testing"

func TestFastIntnRange(t *testing.T) {
	for _, n := range []int{1, 2, 7, 1000} {
		for range 10000 {
			if v := FastIntn(n); v < 0 || v >= n {
				t.Fatalf("FastIntn(%d) = %d", n, v)
			}
			if v := FastPositiveIntn(n); v < 0 || v >= n {
				t.Fatalf("FastPositiveIntn(%d) = %d", n, v)
			}
		}
	}
	if FastIntn(0) != 0 || FastPositiveIntn(-1) != 0 {
		t.Fatal("non-positive n must return 0")
	}
	if FastInt() < 0 {
		t.Fatal("FastInt must be non-negative")
	}
}
