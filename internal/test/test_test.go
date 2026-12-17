package test_test

import (
	"testing"

	"github.com/peterstace/simplefeatures/internal/test"
	"github.com/peterstace/simplefeatures/internal/test/hard"
	"github.com/peterstace/simplefeatures/internal/test/soft"
)

type recorder struct {
	testing.TB
	errors, fatals int
}

func (r *recorder) Errorf(string, ...any) { r.errors++ }
func (r *recorder) Fatalf(string, ...any) { r.fatals++ }

func TestAssertionModes(t *testing.T) {
	r := &recorder{TB: t}
	soft.Eq(r, 1, 2)
	soft.True(r, false)
	soft.Panics(r, func() {})
	hard.Eq(t, r.errors, 3)
	hard.Eq(t, r.fatals, 0)

	soft.Panics(r, func() { panic("expected") })
	soft.Eq(r, 1, 1)
	hard.Eq(t, r.errors, 3)

	hard.Eq(r, 1, 2)
	hard.Panics(r, func() {})
	hard.Eq(t, r.fatals, 2)
}

func TestSoftInvalidWKT(t *testing.T) {
	r := &recorder{TB: t}
	point := test.FromWKT(t, "POINT(1 2)")
	soft.ExactEqualsWKT(r, point, "invalid")
	hard.Eq(t, r.errors, 1)
	hard.Eq(t, r.fatals, 0)
}
