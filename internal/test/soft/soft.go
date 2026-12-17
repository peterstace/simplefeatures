// Package soft provides assertions that report failures and let the test continue.
package soft

import (
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

type keepGoing struct{ testing.TB }

func (k keepGoing) Fatalf(format string, args ...any) {
	k.Helper()
	k.Errorf(format, args...)
}

func Eq[T comparable](tb testing.TB, got, want T) {
	tb.Helper()
	hard.Eq(keepGoing{tb}, got, want)
}

// ordered can be replaced with cmp.Ordered when upgrading to Go 1.21.
type ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~string
}

func GT[T ordered](tb testing.TB, got, greaterThan T) {
	tb.Helper()
	hard.GT(keepGoing{tb}, got, greaterThan)
}

func LT[T ordered](tb testing.TB, got, lessThan T) {
	tb.Helper()
	hard.LT(keepGoing{tb}, got, lessThan)
}

func True(tb testing.TB, cond bool) {
	tb.Helper()
	hard.True(keepGoing{tb}, cond)
}

func False(tb testing.TB, cond bool) {
	tb.Helper()
	hard.False(keepGoing{tb}, cond)
}

func NoErr(tb testing.TB, err error) {
	tb.Helper()
	hard.NoErr(keepGoing{tb}, err)
}

func Panics(tb testing.TB, fn func()) {
	tb.Helper()
	hard.Panics(keepGoing{tb}, fn)
}

func Err(tb testing.TB, err error) {
	tb.Helper()
	hard.Err(keepGoing{tb}, err)
}

func ErrIs(tb testing.TB, err, want error) {
	tb.Helper()
	hard.ErrIs(keepGoing{tb}, err, want)
}

func ErrAs(tb testing.TB, err error, target any) {
	tb.Helper()
	hard.ErrAs(keepGoing{tb}, err, target)
}

func ExactEquals(tb testing.TB, got, want geom.Geometry, opts ...geom.ExactEqualsOption) {
	tb.Helper()
	hard.ExactEquals(keepGoing{tb}, got, want, opts...)
}

func NotExactEquals(tb testing.TB, got, doNotWant geom.Geometry, opts ...geom.ExactEqualsOption) {
	tb.Helper()
	hard.NotExactEquals(keepGoing{tb}, got, doNotWant, opts...)
}

func ExactEqualsWKT(tb testing.TB, got geom.Geometry, wantWKT string, opts ...geom.ExactEqualsOption) {
	tb.Helper()
	hard.ExactEqualsWKT(keepGoing{tb}, got, wantWKT, opts...)
}

func DeepEqual(tb testing.TB, a, b any) {
	tb.Helper()
	hard.DeepEqual(keepGoing{tb}, a, b)
}

func NotDeepEqual(tb testing.TB, a, b any) {
	tb.Helper()
	hard.NotDeepEqual(keepGoing{tb}, a, b)
}

func SliceEmpty[T any](tb testing.TB, s []T) {
	tb.Helper()
	hard.SliceEmpty(keepGoing{tb}, s)
}

// Tolerance specifies tolerances for approximate float comparison.
type Tolerance struct {
	Rel float64 // Relative tolerance: diff must be <= Rel * max(|got|, |want|).
	Abs float64 // Absolute tolerance: diff must be <= Abs.
}

// ApproxEqual asserts that two float64 values are approximately equal. The
// comparison passes if the difference is within either the relative tolerance
// or the absolute tolerance.
func ApproxEqual(tb testing.TB, got, want float64, tol Tolerance) {
	tb.Helper()
	hard.ApproxEqual(keepGoing{tb}, got, want, hard.Tolerance(tol))
}
