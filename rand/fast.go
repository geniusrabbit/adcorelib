package rand

import "math/rand/v2"

// FastInt returns a non-negative pseudo-random int.
//
// It uses the math/rand/v2 top-level generator, which keeps its state per
// thread (runtime ChaCha8), so concurrent callers do not contend on a shared
// counter. Not suitable for security-sensitive values.
func FastInt() int {
	return rand.Int()
}

// FastIntn returns a pseudo-random int in [0, n), or 0 if n <= 0.
func FastIntn(n int) int {
	if n <= 0 {
		return 0
	}
	return rand.IntN(n)
}

// FastPositiveIntn returns a pseudo-random int in [0, n), or 0 if n <= 0.
//
// Kept for compatibility; it is now the same as FastIntn. The previous
// implementation could return values >= n (masked negative modulo), callers
// only use it as an offset reduced modulo n.
func FastPositiveIntn(n int) int {
	return FastIntn(n)
}
