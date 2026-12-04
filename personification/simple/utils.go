package simple

import (
	"github.com/google/uuid"
)

func isEmpty(uid uuid.UUID) bool {
	for i := range len(uid) {
		if uid[i] != 0 {
			return false
		}
	}
	return true
}

func b2i[R ~int | ~int8](b bool) R {
	if b {
		return 1
	}
	return 0
}
