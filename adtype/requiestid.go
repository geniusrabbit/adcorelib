package adtype

import (
	crand "crypto/rand"
	"encoding/hex"
	"math/rand/v2"
	"sync"
)

// NewRequestID generates new unique request ID
//
//go:inline
func NewRequestID() string {
	return GenSomeID()
}

// NewImpressionID generates new unique impression ID
//
//go:inline
func NewImpressionID() string {
	return GenSomeID()
}

// NewAdResponseItemID generates new unique ad response item ID
//
//go:inline
func NewAdResponseItemID() string {
	return GenSomeID()
}

// idGenPool holds ChaCha8 generators, each seeded from crypto/rand.
// ChaCha8 is a cryptographically strong generator (see math/rand/v2), so IDs
// stay as unguessable as crypto/rand-backed UUIDs, but generating one costs no
// syscall and no shared lock: sync.Pool keeps generators per P.
// A generator dropped by the GC is simply replaced by a freshly seeded one.
var idGenPool = sync.Pool{
	New: func() any {
		var seed [32]byte
		if _, err := crand.Read(seed[:]); err != nil {
			panic("adtype: crypto/rand: " + err.Error())
		}
		return rand.NewChaCha8(seed)
	},
}

// GenSomeID returns a random UUID (version 4, RFC 9562) encoded as 32
// lowercase hex characters without dashes. The format is identical to the
// previous uuid.New()-based implementation.
func GenSomeID() string {
	var id [16]byte
	gen := idGenPool.Get().(*rand.ChaCha8)
	_, _ = gen.Read(id[:])
	idGenPool.Put(gen)
	id[6] = (id[6] & 0x0f) | 0x40 // version 4
	id[8] = (id[8] & 0x3f) | 0x80 // variant 10 (RFC 9562)
	var buf [32]byte
	hex.Encode(buf[:], id[:])
	return string(buf[:])
}
