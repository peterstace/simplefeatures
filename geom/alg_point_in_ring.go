package geom

import (
	"math"

	"github.com/peterstace/simplefeatures/rtree"
)

type side int

const (
	interior side = -1
	boundary side = 0
	exterior side = +1
)

// relatePointToRing checks the side of a ring that a point is on. It assumes that
// the input ring is actually a ring (i.e. closed and simple) and is non-empty.
func relatePointToRing(pt XY, ring LineString) side {
	seq := ring.Coordinates()
	n := seq.Length()

	var count int
	for i := 1; i < n; i++ {
		a, b := seq.GetXY(i-1), seq.GetXY(i)

		// Most segments in a large ring are entirely above or below pt.
		// Skipping them here avoids a function call per segment.
		if (pt.Y < a.Y && pt.Y < b.Y) || (pt.Y > a.Y && pt.Y > b.Y) || a == b {
			continue
		}

		crossing, onLine := hasCrossing(pt, line{a, b})
		if onLine {
			return boundary
		}
		if crossing {
			count++
		}
	}
	if count%2 == 0 {
		return exterior
	}
	return interior
}

// hasCrossing checks if a line is crossed by the ray that starts at pt and
// extends in the negative X direction (crossing), and if pt is on the line
// itself (onLine). The line's upper endpoint is excluded when checking for a
// crossing, so that a ray passing through a vertex shared by two lines isn't
// counted twice. Both results are false if pt has a NaN coordinate.
func hasCrossing(pt XY, ln line) (crossing, onLine bool) {
	lower, upper := ln.a, ln.b
	if lower.Y > upper.Y {
		lower, upper = upper, lower
	}
	if !(pt.Y >= lower.Y && pt.Y <= upper.Y) {
		return false, false
	}

	// The orientation only has to be calculated when pt is inside the line's
	// bounding box. Otherwise, the side that pt is on is already known.
	minX, maxX := sortFloat64Pair(ln.a.X, ln.b.X)
	switch {
	case pt.X > maxX:
		return pt.Y < upper.Y, false
	case pt.X >= minX && pt.X <= maxX:
		// Always going from lower to upper gives the same rounding (and
		// therefore the same result) regardless of the line's direction.
		o := orientation(lower, upper, pt)
		return pt.Y < upper.Y && o == rightTurn, o == collinear
	default:
		return false, false
	}
}

func relatePointToPolygon(pt XY, polyBoundary indexedLines) side {
	box := rtree.Box{
		MinX: math.Inf(-1),
		MinY: pt.Y,
		MaxX: pt.X,
		MaxY: pt.Y,
	}
	var onBound bool
	var count int
	polyBoundary.tree.RangeSearch(box, func(i int) error {
		ln := polyBoundary.lines[i]
		crossing, onLine := hasCrossing(pt, ln)
		if onLine {
			onBound = true
			return rtree.Stop
		}
		if crossing {
			count++
		}
		return nil
	})
	if onBound {
		return boundary
	}
	if count%2 == 1 {
		return interior
	}
	return exterior
}
