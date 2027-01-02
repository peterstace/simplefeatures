package geom

import (
	"math"
	"math/rand"
	"testing"
)

func TestLineStringIsSimpleSweep(t *testing.T) {
	const n = 1 << 53
	const tiny = math.SmallestNonzeroFloat64
	const large = math.MaxFloat64
	for _, tc := range []struct {
		name string
		ls   LineString
		want bool
	}{
		{"all repeated", NewLineStringXY(1, 1, 1, 1, 1, 1), true},
		{"repeated ends", NewLineStringXY(0, 0, 0, 0, 0, 3, 1, 1, 0, 0, 0, 0), true},
		{"repeated vertex", NewLineStringXY(0, 0, 1, 1, 2, 2, 1, 1, 0, 2), false},
		{"reverse across duplicates", NewLineStringXY(0, 0, 2, 2, 2, 2, 0, 0), false},
		{"overlap at closure", NewLineStringXY(0, 0, 3, 0, 3, 2, 1, 0, 0, 0), false},
		{"monotone by y", NewLineStringXY(2, 0, 0, 1, 0, 1, 2, 2, 1, 3), true},
		{"vertical continuation", NewLineStringXY(1, 0, 1, 1, 1, 1, 1, 2), true},
		{"vertical overlap", NewLineStringXY(1, 0, 1, 3, 1, 1), false},
		{"vertical crossing", NewLineStringXY(0, 0, 0, 4, 2, 4, 2, 2, -1, 2), false},
		{"vertex inside vertical", NewLineStringXY(0, 0, 0, 4, 2, 3, 0, 2), false},
		{"shared x", NewLineStringXY(0, 0, 0, 1, 1, 1, 1, 2, 0, 2, 0, 3), true},
		{"crossing after removal", NewLineStringXY(3, 4, 2, 6, 8, 0, 9, 0, 8, 8, 0, 0), false},
		{"xy only", NewLineStringXYZ(0, 0, 1, 1, 1, 2, 1, 1, 3, 0, 0, 4), false},
		// The float64 nearest to 1/3 lies just below the line y=x/3.
		{"rounded third", NewLineStringXY(0, 0, 3, 1, 1, 1.0/3), true},
		{"near collinear", NewLineStringXY(0, 0, n, n-1, n-1, n-2), true},
		// Both triangles have nonzero area, even though their cross
		// products underflow or overflow in float64.
		{"subnormal", NewLineStringXY(0, 0, 2*tiny, 2*tiny, tiny, 2*tiny, 0, 0), true},
		{"overflow", NewLineStringXY(-large, -large, large, large, -large, large, -large, -large), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, ls := range []LineString{tc.ls, tc.ls.Reverse()} {
				if got := ls.IsSimple(); got != tc.want {
					t.Errorf("%v: got %v, want %v", ls.seq.floats, got, tc.want)
				}
			}
		})
	}
}

func TestLineStringIsSimpleByPairs(t *testing.T) {
	// Small integer coordinates give exact orientation tests in intersectLine.
	// Compare the sweep with an exhaustive check of all non-empty segment pairs.
	rnd := rand.New(rand.NewSource(0))
	for i := 0; i < 5000; i++ {
		coords := make([]float64, 2*rnd.Intn(20))
		for j := range coords {
			coords[j] = float64(rnd.Intn(9) - 4)
		}
		if len(coords) >= 4 && i%2 == 0 {
			copy(coords[len(coords)-2:], coords[:2])
		}
		ls := NewLineStringXY(coords...)
		want := simpleByPairs(ls)
		for _, path := range []LineString{ls, ls.Reverse()} {
			if got := path.IsSimple(); got != want {
				t.Fatalf("%s: got %v, want %v", path.AsText(), got, want)
			}
		}
	}
}

func simpleByPairs(ls LineString) bool {
	var lines []line
	for i := 1; i < ls.seq.Length(); i++ {
		if ln, ok := getLine(ls.seq, i); ok {
			lines = append(lines, ln)
		}
	}
	for i, ln := range lines {
		for j, other := range lines[:i] {
			inter := ln.intersectLine(other)
			if inter.empty {
				continue
			}
			adjacent := j == i-1 || (j == 0 && i == len(lines)-1 && ls.IsClosed())
			if !adjacent || inter.ptA != inter.ptB {
				return false
			}
		}
	}
	return true
}
