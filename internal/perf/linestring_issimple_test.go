package perf_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
)

var dummyBool bool

func BenchmarkLineStringIsSimpleCircle(b *testing.B) {
	for _, sz := range []int{10, 100, 1000, 10000} {
		b.Run(fmt.Sprintf("n=%d", sz), func(b *testing.B) {
			circ := regularPolygon(geom.XY{}, 1.0, sz)
			ring := circ.ExteriorRing()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				dummyBool = ring.IsSimple()
			}
		})
	}
}

func BenchmarkLineStringIsSimpleZigZag(b *testing.B) {
	for _, sz := range []int{10, 100, 1000, 10000} {
		b.Run(strconv.Itoa(sz), func(b *testing.B) {
			floats := make([]float64, 2*sz)
			for i := 0; i < sz; i++ {
				floats[2*i+0] = float64(i%2) * 0.01
				floats[2*i+1] = float64(i) * 0.01
			}
			seq := geom.NewSequence(floats, geom.DimXY)
			ls := geom.NewLineString(seq)
			if err := ls.Validate(); err != nil {
				b.Fatal(err)
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if !ls.IsSimple() {
					b.Fatal("not simple")
				}
			}
		})
	}
}

func BenchmarkLineStringIsSimpleDiagonalZigZag(b *testing.B) {
	for _, sz := range []int{10, 100, 1000, 10000} {
		b.Run(fmt.Sprintf("n=%d", sz), func(b *testing.B) {
			// Each segment spans the full x range and contains y=sz in
			// its bounding box. The segments are ordered by height on
			// both sides, so only consecutive ones meet.
			floats := make([]float64, 2*(sz+1))
			for i := 0; i <= sz; i++ {
				x := (i % 2) * sz
				floats[2*i] = float64(x)
				floats[2*i+1] = float64(x + i)
			}
			ls := geom.NewLineString(geom.NewSequence(floats, geom.DimXY))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if !ls.IsSimple() {
					b.Fatal("not simple")
				}
			}
		})
	}
}

func BenchmarkLineStringIsSimpleNearlyCollinear(b *testing.B) {
	// Both X and Y zigzag. Y-X increases strictly, so these almost
	// parallel segments cannot cross. No two vertices share an X.
	const n = 10000
	coords := make([]float64, 2*n)
	for i := 0; i < n; i++ {
		x := float64(i%2) + float64(i)/(2*n)
		coords[2*i] = x
		coords[2*i+1] = x + float64(i)*0x1p-51
	}
	ls := geom.NewLineString(geom.NewSequence(coords, geom.DimXY))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !ls.IsSimple() {
			b.Fatal("not simple")
		}
	}
}
