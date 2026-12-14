package geom_test

import (
	"encoding/binary"
	"runtime"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
)

// A small WKB input with nested GeometryCollection headers, each claiming as
// many members as the remaining bytes allow, must not cause a large allocation
// before the members are parsed.
//
// The test measures the process-wide runtime.MemStats.TotalAlloc, so it must
// not call t.Parallel and must not run concurrently with other allocating
// tests. The 1 MiB limit is well above the roughly 1.4 KB the parser allocates
// for this input, and well below the roughly 17.6 MiB that a per-level capacity
// reservation would allocate.
func TestUnmarshalWKBNestedGeometryCollectionHeadersAllocation(t *testing.T) {
	const size, levels = 1_000_000, 1000

	wkb := make([]byte, 0, size)
	for i := 0; i < levels; i++ {
		remaining := size - len(wkb) - 9
		wkb = append(wkb, 0x01, 0x07, 0x00, 0x00, 0x00)
		wkb = binary.LittleEndian.AppendUint32(wkb, uint32(remaining/5))
	}
	for len(wkb) < size {
		wkb = append(wkb, 0xff)
	}

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := geom.UnmarshalWKB(wkb, geom.NoValidate{})
	runtime.ReadMemStats(&after)

	if err == nil {
		t.Fatal("expected error for malformed input, got nil")
	}

	const limit = 1 << 20
	allocated := after.TotalAlloc - before.TotalAlloc
	if allocated > limit {
		t.Errorf("UnmarshalWKB allocated %d MiB for a %d byte input, want at most %d MiB",
			allocated>>20, size, limit>>20)
	}
}
