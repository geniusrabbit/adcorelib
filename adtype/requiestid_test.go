package adtype

import (
	"sync"
	"testing"

	"github.com/google/uuid"
)

func TestGenSomeIDFormat(t *testing.T) {
	for range 1000 {
		id := GenSomeID()
		if len(id) != 32 {
			t.Fatalf("len(%q) = %d", id, len(id))
		}
		u, err := uuid.Parse(id)
		if err != nil {
			t.Fatalf("uuid.Parse(%q): %v", id, err)
		}
		if u.Version() != 4 || u.Variant() != uuid.RFC4122 {
			t.Fatalf("%q: version %d variant %v", id, u.Version(), u.Variant())
		}
	}
}

func TestGenSomeIDUniqueConcurrent(t *testing.T) {
	const workers, per = 16, 5000
	var (
		mu   sync.Mutex
		seen = make(map[string]struct{}, workers*per)
		wg   sync.WaitGroup
	)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids := make([]string, per)
			for i := range ids {
				ids[i] = GenSomeID()
			}
			mu.Lock()
			defer mu.Unlock()
			for _, id := range ids {
				if _, ok := seen[id]; ok {
					t.Errorf("duplicate id %q", id)
				}
				seen[id] = struct{}{}
			}
		}()
	}
	wg.Wait()
}
