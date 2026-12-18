package geom

import (
	"math"
	"testing"
)

func TestOrientation(t *testing.T) {
	testCases := []struct {
		name     string
		p        XY
		q        XY
		s        XY
		expected threePointOrientation
	}{
		{
			name:     "when the s is on left hand side of line of p and q",
			p:        XY{0, 0},
			q:        XY{1, 0},
			s:        XY{0, 1},
			expected: leftTurn,
		},
		{
			name:     "when the s is on right hand side of line of p and q",
			p:        XY{0, 0},
			q:        XY{0, 1},
			s:        XY{1, 0},
			expected: rightTurn,
		},
		{
			name:     "when the s, q and p are collinear",
			p:        XY{1, 1},
			q:        XY{2, 2},
			s:        XY{3, 3},
			expected: collinear,
		},
		{
			name:     "when adjacent points are equal",
			p:        XY{1, 2},
			q:        XY{1, 2},
			s:        XY{3, 4},
			expected: collinear,
		},
		{
			name:     "when points share a horizontal line",
			p:        XY{1, 2},
			q:        XY{3, 2},
			s:        XY{4, 2},
			expected: collinear,
		},
		{
			name:     "when points share a vertical line",
			p:        XY{2, 1},
			q:        XY{2, 3},
			s:        XY{2, 4},
			expected: collinear,
		},
		{
			// Non-finite inputs must not panic in the exact fallback. They
			// keep the pre-exact-arithmetic result (NaN is reported as
			// collinear).
			name:     "when a coordinate is NaN",
			p:        XY{0, 0},
			q:        XY{math.NaN(), 0},
			s:        XY{0, 1},
			expected: collinear,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := orientation(tc.p, tc.q, tc.s)
			if actual != tc.expected {
				t.Errorf("expected: %d, got: %d", tc.expected, actual)
			}
		})
	}
}
