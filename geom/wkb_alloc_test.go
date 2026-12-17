package geom_test

import (
	"encoding/binary"
	"runtime"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

// TestWKBNestedGeometryCollectionAllocation checks that nested GeometryCollection
// headers, each claiming as many members as the remaining bytes allow, do not
// cause a large allocation before the members are parsed.
//
// The test measures the process-wide runtime.MemStats.TotalAlloc, so it must
// not call t.Parallel and must not run concurrently with other allocating
// tests.
func TestWKBNestedGeometryCollectionAllocation(t *testing.T) {
	const levels = 1000

	// Each level is a header for a little-endian (0x01) GeometryCollection
	// with XY coordinates (type 0x00000007). The header is 9 bytes: 1 byte
	// order, 4 bytes type, and 4 bytes member count. Each member needs at
	// least 5 bytes (1 byte order and 4 bytes type), which is the bound the
	// parser checks, so the count is the number of bytes that follow the
	// header divided by 5.
	var wkb []byte
	for i := 0; i < levels; i++ {
		remaining := 9*(levels-1-i) + 1 // bytes after this header
		wkb = append(wkb, 0x01, 0x07, 0x00, 0x00, 0x00)
		wkb = binary.LittleEndian.AppendUint32(wkb, uint32(remaining/5))
	}
	// The trailing byte is not a valid byte order, so parsing fails after
	// all the nested levels have been read.
	wkb = append(wkb, 0xff)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := geom.UnmarshalWKB(wkb)
	runtime.ReadMemStats(&after)

	hard.Err(t, err)
	hard.Eq(t, err.Error(), "invalid WKB syntax: invalid byte order: 0xff")

	const limit = 1 << 20
	allocated := after.TotalAlloc - before.TotalAlloc
	hard.LT(t, allocated, limit)
}
