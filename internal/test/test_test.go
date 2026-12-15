package test_test

import (
	"testing"

	"github.com/peterstace/simplefeatures/internal/test"
)

type recorder struct {
	testing.TB
	errors, fatals int
}

func (r *recorder) Errorf(string, ...any) { r.errors++ }
func (r *recorder) Fatalf(string, ...any) { r.fatals++ }

func TestNonFatal(t *testing.T) {
	r := &recorder{TB: t}
	check := test.NonFatal(r)
	test.Eq(check, 1, 2)
	test.True(check, false)
	test.Panics(check, func() {})
	test.Eq(t, r.errors, 3)
	test.Eq(t, r.fatals, 0)

	test.Panics(check, func() { panic("expected") })
	test.Eq(check, 1, 1)
	test.Eq(t, r.errors, 3)

	test.Eq(r, 1, 2)
	test.Panics(r, func() {})
	test.Eq(t, r.fatals, 2)
}

func TestNonFatalInvalidWKT(t *testing.T) {
	r := &recorder{TB: t}
	point := test.FromWKT(t, "POINT(1 2)")
	test.ExactEqualsWKT(test.NonFatal(r), point, "invalid")
	test.Eq(t, r.errors, 1)
	test.Eq(t, r.fatals, 0)
}
