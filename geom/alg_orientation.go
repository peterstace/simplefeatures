package geom

import (
	"math"
	"math/big"
)

// threePointOrientation describes the relationship between 3 distinct points
// in the plane. The relationships as described in words (i.e. 'left', 'right',
// 'collinear') assume that the X axis increases from left to right, and the Y
// axis increases from bottom to top.
type threePointOrientation int

const (
	// rightTurn indicates that the last point is to the right of the line
	// formed by traversing from the first point to the second point.
	//
	//   A---B
	//        \
	//         C
	rightTurn threePointOrientation = iota + 1

	// collinear indicates that the three points are on the same line.
	//
	//   A---B---C
	collinear

	// leftTurn indicates that the last point is to the left of the line
	// formed by traversing from the first point to the second point.
	//
	//         C
	//        /
	//   A---B
	leftTurn
)

// orientation calculates the 3 point orientation between p, q, and s. The
// orientation is determined using exact arithmetic on the float64 inputs.
func orientation(p, q, s XY) threePointOrientation {
	switch crossSign(p, q, s) {
	case 1:
		return leftTurn
	case -1:
		return rightTurn
	default:
		return collinear
	}
}

// crossSign returns the sign (-1, 0, or +1) of the cross product
// (q-p) x (s-q), computed exactly with respect to the float64 inputs.
//
// A fast floating point evaluation is used first. Its result is only trusted
// when it is larger than the bound on its rounding error. Otherwise the sign
// is determined using exact rational arithmetic. Without this, nearly
// collinear points can be classified as collinear (or with the wrong turn
// direction) purely due to rounding, which makes results (such as the
// validity of a polygon) disagree with exact arithmetic.
func crossSign(p, q, s XY) int {
	// These common degenerate cases are exactly collinear and occur often
	// when line intersection checks compare adjacent or axis-aligned segments.
	// Resolve them before the adaptive exact fallback, which is intentionally
	// reserved for genuinely ambiguous determinants.
	if p == q || q == s || p == s || (p.Y == q.Y && q.Y == s.Y) || (p.X == q.X && q.X == s.X) {
		return 0
	}

	dx1 := q.X - p.X
	dy1 := q.Y - p.Y
	dx2 := s.X - q.X
	dy2 := s.Y - q.Y

	// Exact arithmetic is only defined for finite inputs. For NaN or Inf
	// coordinates, fall back to plain float64 arithmetic (NaN gives 0), which
	// matches the behaviour before exact arithmetic was introduced.
	if !isFinite(p) || !isFinite(q) || !isFinite(s) {
		cp := dx1*dy2 - dy1*dx2
		switch {
		case cp > 0:
			return 1
		case cp < 0:
			return -1
		default:
			return 0
		}
	}

	// Explicit float64 conversions avoid fused multiply-add, which would
	// otherwise change the rounding of the intermediate products.
	l := float64(dx1 * dy2)
	r := float64(dy1 * dx2)
	det := l - r

	// The bound is deliberately generous compared with the tight bound from
	// Shewchuk's orient2d analysis. Being too loose only costs performance.
	const eps = 0x1p-53
	errBound := 16 * eps * (math.Abs(l) + math.Abs(r))
	if math.Abs(det) > errBound {
		if det > 0 {
			return 1
		}
		return -1
	}
	return exactCrossSign(p, q, s)
}

// isFinite reports whether both coordinates of p are finite.
func isFinite(p XY) bool {
	return !math.IsNaN(p.X) && !math.IsInf(p.X, 0) &&
		!math.IsNaN(p.Y) && !math.IsInf(p.Y, 0)
}

// exactCrossSign computes the sign of (q-p) x (s-q) using exact rational
// arithmetic. The float64 inputs must be finite (see crossSign).
func exactCrossSign(p, q, s XY) int {
	toRat := func(f float64) *big.Rat {
		return new(big.Rat).SetFloat64(f)
	}
	px, py := toRat(p.X), toRat(p.Y)
	qx, qy := toRat(q.X), toRat(q.Y)
	sx, sy := toRat(s.X), toRat(s.Y)

	dx1 := new(big.Rat).Sub(qx, px)
	dy1 := new(big.Rat).Sub(qy, py)
	dx2 := new(big.Rat).Sub(sx, qx)
	dy2 := new(big.Rat).Sub(sy, qy)

	l := new(big.Rat).Mul(dx1, dy2)
	r := new(big.Rat).Mul(dy1, dx2)
	return l.Sub(l, r).Sign()
}
