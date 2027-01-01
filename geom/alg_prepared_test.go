package geom_test

import (
	"strconv"
	"sync"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

func TestPreparedGeometry(t *testing.T) {
	for i, tt := range []struct {
		wkt1, wkt2 string
	}{
		// Point vs point
		{"POINT(1 2)", "POINT(1 2)"},
		{"POINT(1 2)", "POINT(3 4)"},

		// Point vs linestring
		{"POINT(0.5 0)", "LINESTRING(0 0,1 0)"},
		{"POINT(0 0)", "LINESTRING(0 0,1 0)"},
		{"POINT(0 1)", "LINESTRING(0 0,1 0)"},

		// Point vs polygon
		{"POINT(0.5 0.5)", "POLYGON((0 0,1 0,1 1,0 1,0 0))"},
		{"POINT(0 0)", "POLYGON((0 0,1 0,1 1,0 1,0 0))"},
		{"POINT(5 5)", "POLYGON((0 0,1 0,1 1,0 1,0 0))"},

		// Linestring vs linestring
		{"LINESTRING(0 0,1 1)", "LINESTRING(0 1,1 0)"},
		{"LINESTRING(0 0,1 0)", "LINESTRING(1 0,2 0)"},
		{"LINESTRING(0 0,2 0)", "LINESTRING(1 0,3 0)"},
		{"LINESTRING(0 0,1 0)", "LINESTRING(2 0,3 0)"},

		// Linestring vs polygon
		{"LINESTRING(0 0,2 2)", "POLYGON((0 0,1 0,1 1,0 1,0 0))"},
		{"LINESTRING(0.25 0.25,0.75 0.75)", "POLYGON((0 0,1 0,1 1,0 1,0 0))"},
		{"LINESTRING(5 5,6 6)", "POLYGON((0 0,1 0,1 1,0 1,0 0))"},
		{"LINESTRING(0 0,1 0)", "POLYGON((0 0,1 0,1 1,0 1,0 0))"},

		// Polygon vs polygon
		{"POLYGON((0 0,3 0,3 3,0 3,0 0))", "POLYGON((1 1,2 1,2 2,1 2,1 1))"},
		{"POLYGON((1 1,2 1,2 2,1 2,1 1))", "POLYGON((0 0,3 0,3 3,0 3,0 0))"},
		{"POLYGON((0 0,2 0,2 2,0 2,0 0))", "POLYGON((1 0,3 0,3 2,1 2,1 0))"},
		{"POLYGON((0 0,1 0,1 1,0 1,0 0))", "POLYGON((1 0,2 0,2 1,1 1,1 0))"},
		{"POLYGON((0 0,1 0,1 1,0 1,0 0))", "POLYGON((2 2,3 2,3 3,2 3,2 2))"},
		{"POLYGON((0 0,1 0,1 1,0 1,0 0))", "POLYGON((0 0,1 0,1 1,0 1,0 0))"},

		// Empty geometries
		{"POINT EMPTY", "POINT EMPTY"},
		{"POINT EMPTY", "POINT(1 2)"},
		{"POLYGON((0 0,1 0,1 1,0 1,0 0))", "POINT EMPTY"},

		// Polygon with hole
		{"POLYGON((0 0,10 0,10 10,0 10,0 0),(3 3,7 3,7 7,3 7,3 3))", "POINT(5 5)"},
		{"POLYGON((0 0,10 0,10 10,0 10,0 0),(3 3,7 3,7 7,3 7,3 3))", "POINT(1 1)"},

		// Multi-geometries
		{"MULTIPOINT((0 0),(1 1))", "POINT(0 0)"},
		{"MULTILINESTRING((0 0,1 0),(0 1,1 1))", "POINT(0.5 0)"},
		{"MULTIPOLYGON(((0 0,1 0,1 1,0 1,0 0)),((2 2,3 2,3 3,2 3,2 2)))", "POINT(0.5 0.5)"},

		// Geometry collection as prepared geometry
		{"GEOMETRYCOLLECTION(POINT(0 0),LINESTRING(1 1,2 2),POLYGON((3 3,6 3,6 6,3 6,3 3)))", "POINT(0 0)"},
		{"GEOMETRYCOLLECTION(POINT(0 0),LINESTRING(1 1,2 2),POLYGON((3 3,6 3,6 6,3 6,3 3)))", "POINT(4 4)"},
		{"GEOMETRYCOLLECTION(POINT(0 0),LINESTRING(1 1,2 2),POLYGON((3 3,6 3,6 6,3 6,3 3)))", "POINT(9 9)"},
		{"GEOMETRYCOLLECTION(POINT(0 0),LINESTRING(1 1,2 2),POLYGON((3 3,6 3,6 6,3 6,3 3)))", "LINESTRING(4 4,5 5)"},

		// Geometry collection as test geometry
		{"POLYGON((0 0,10 0,10 10,0 10,0 0))", "GEOMETRYCOLLECTION(POINT(1 1),LINESTRING(2 2,3 3))"},
		{"POLYGON((0 0,10 0,10 10,0 10,0 0))", "GEOMETRYCOLLECTION(POINT(1 1),POINT(20 20))"},

		// Both geometry collections
		{"GEOMETRYCOLLECTION(POINT(0 0),POLYGON((1 1,4 1,4 4,1 4,1 1)))", "GEOMETRYCOLLECTION(POINT(2 2),LINESTRING(2 2,3 3))"},
		{"GEOMETRYCOLLECTION(POINT(0 0),POLYGON((1 1,4 1,4 4,1 4,1 1)))", "GEOMETRYCOLLECTION(POINT(20 20),LINESTRING(20 20,30 30))"},

		// Empty geometry collection
		{"GEOMETRYCOLLECTION EMPTY", "POINT(1 1)"},
		{"POINT(1 1)", "GEOMETRYCOLLECTION EMPTY"},
		{"GEOMETRYCOLLECTION EMPTY", "GEOMETRYCOLLECTION EMPTY"},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			g1 := test.FromWKT(t, tt.wkt1)
			g2 := test.FromWKT(t, tt.wkt2)

			pg, err := geom.Prepare(g1)
			hard.NoErr(t, err)

			type predicate struct {
				name string
				got  func() (bool, error)
				want func() (bool, error)
			}

			predicates := []predicate{
				{
					name: "Intersects",
					got:  func() (bool, error) { return pg.Intersects(g2) },
					want: func() (bool, error) { return geom.Intersects(g1, g2), nil },
				},
				{
					name: "Contains",
					got:  func() (bool, error) { return pg.Contains(g2) },
					want: func() (bool, error) { return geom.Contains(g1, g2) },
				},
				{
					name: "CoveredBy",
					got:  func() (bool, error) { return pg.CoveredBy(g2) },
					want: func() (bool, error) { return geom.CoveredBy(g1, g2) },
				},
				{
					name: "Covers",
					got:  func() (bool, error) { return pg.Covers(g2) },
					want: func() (bool, error) { return geom.Covers(g1, g2) },
				},
				{
					name: "Crosses",
					got:  func() (bool, error) { return pg.Crosses(g2) },
					want: func() (bool, error) { return geom.Crosses(g1, g2) },
				},
				{
					name: "Disjoint",
					got:  func() (bool, error) { return pg.Disjoint(g2) },
					want: func() (bool, error) { return geom.Disjoint(g1, g2) },
				},
				{
					name: "Overlaps",
					got:  func() (bool, error) { return pg.Overlaps(g2) },
					want: func() (bool, error) { return geom.Overlaps(g1, g2) },
				},
				{
					name: "Touches",
					got:  func() (bool, error) { return pg.Touches(g2) },
					want: func() (bool, error) { return geom.Touches(g1, g2) },
				},
				{
					name: "Within",
					got:  func() (bool, error) { return pg.Within(g2) },
					want: func() (bool, error) { return geom.Within(g1, g2) },
				},
			}

			t.Run("Relate", func(t *testing.T) {
				got, err := pg.Relate(g2)
				hard.NoErr(t, err)
				want, err := geom.Relate(g1, g2)
				hard.NoErr(t, err)
				hard.Eq(t, got, want)

				// A second call reuses the prepared index.
				again, err := pg.Relate(g2)
				hard.NoErr(t, err)
				hard.Eq(t, again, want)
			})

			for _, pred := range predicates {
				t.Run(pred.name, func(t *testing.T) {
					got, gotErr := pred.got()
					hard.NoErr(t, gotErr)
					want, wantErr := pred.want()
					hard.NoErr(t, wantErr)
					hard.Eq(t, got, want)
				})
			}
		})
	}
}

func TestPreparedGeometryCrosses(t *testing.T) {
	g := test.FromWKT(t, "GEOMETRYCOLLECTION(POINT(9 9),LINESTRING(0 0,4 0))")
	prep, err := geom.Prepare(g)
	hard.NoErr(t, err)
	for _, tt := range []struct {
		wkt  string
		want bool
	}{
		{"LINESTRING(2 -1,2 1)", true},
		{"LINESTRING(2 0,6 0)", false},
		{"GEOMETRYCOLLECTION(POINT(6 6),LINESTRING(1 1,1 -1))", true},
		{"GEOMETRYCOLLECTION EMPTY", false},
		{"MULTIPOINT(2 0,2 2)", true},
		{"LINESTRING(4 0,5 1)", false},
		{"POLYGON((1 -1,3 -1,3 1,1 1,1 -1))", true},
	} {
		t.Run(tt.wkt, func(t *testing.T) {
			other := test.FromWKT(t, tt.wkt)
			got, err := prep.Crosses(other)
			hard.NoErr(t, err)
			hard.Eq(t, got, tt.want)
			reverse, err := geom.Prepare(other)
			hard.NoErr(t, err)
			got, err = reverse.Crosses(g)
			hard.NoErr(t, err)
			hard.Eq(t, got, tt.want)
		})
	}
}

func TestPreparedCrossesWithEmptyMember(t *testing.T) {
	g := test.FromWKT(t, "GEOMETRYCOLLECTION(POLYGON EMPTY,MULTIPOINT(1 1,3 3))")
	other := test.FromWKT(t, "POLYGON((0 0,2 0,2 2,0 2,0 0))")
	prep, err := geom.Prepare(g)
	hard.NoErr(t, err)
	got, err := prep.Crosses(other)
	hard.NoErr(t, err)
	want, err := geom.Crosses(g, other)
	hard.NoErr(t, err)
	hard.Eq(t, got, want)
}

func TestPreparedGeometryContainsProperly(t *testing.T) {
	for i, tt := range []struct {
		wkt1, wkt2 string
		want       bool
	}{
		// Point in polygon interior: true
		{
			wkt1: "POLYGON((0 0,1 0,1 1,0 1,0 0))",
			wkt2: "POINT(0.5 0.5)",
			want: true,
		},
		// Point on polygon boundary: false (key distinction from Contains)
		{
			wkt1: "POLYGON((0 0,1 0,1 1,0 1,0 0))",
			wkt2: "POINT(0 0)",
			want: false,
		},
		// Point on polygon edge: false
		{
			wkt1: "POLYGON((0 0,1 0,1 1,0 1,0 0))",
			wkt2: "POINT(0.5 0)",
			want: false,
		},
		// Polygon properly containing another polygon
		{
			wkt1: "POLYGON((0 0,10 0,10 10,0 10,0 0))",
			wkt2: "POLYGON((1 1,2 1,2 2,1 2,1 1))",
			want: true,
		},
		// Equal polygons: false (boundary points shared)
		{
			wkt1: "POLYGON((0 0,1 0,1 1,0 1,0 0))",
			wkt2: "POLYGON((0 0,1 0,1 1,0 1,0 0))",
			want: false,
		},
		// Both empty
		{
			wkt1: "POINT EMPTY",
			wkt2: "POINT EMPTY",
			want: false,
		},
		// One empty
		{
			wkt1: "POLYGON((0 0,1 0,1 1,0 1,0 0))",
			wkt2: "POINT EMPTY",
			want: false,
		},
		// Disjoint
		{
			wkt1: "POLYGON((0 0,1 0,1 1,0 1,0 0))",
			wkt2: "POINT(5 5)",
			want: false,
		},
		// Polygon with shared boundary edge: false
		{
			wkt1: "POLYGON((0 0,2 0,2 2,0 2,0 0))",
			wkt2: "POLYGON((1 0,2 0,2 1,1 1,1 0))",
			want: false,
		},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			g1 := test.FromWKT(t, tt.wkt1)
			g2 := test.FromWKT(t, tt.wkt2)

			pg, err := geom.Prepare(g1)
			hard.NoErr(t, err)

			got, err := pg.ContainsProperly(g2)
			hard.NoErr(t, err)
			hard.Eq(t, got, tt.want)
		})
	}
}

func TestPreparedGeometryMultipleEvaluations(t *testing.T) {
	pg, err := geom.Prepare(test.FromWKT(t, "POLYGON((0 0,10 0,10 10,0 10,0 0))"))
	hard.NoErr(t, err)

	tests := []struct {
		wkt  string
		want bool
	}{
		{"POINT(5 5)", true},
		{"POINT(15 15)", false},
		{"LINESTRING(1 1,2 2)", true},
		{"LINESTRING(11 11,12 12)", false},
		{"POLYGON((1 1,2 1,2 2,1 2,1 1))", true},
		{"POLYGON((20 20,21 20,21 21,20 21,20 20))", false},
	}

	for i, tt := range tests {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			g := test.FromWKT(t, tt.wkt)
			got, err := pg.Intersects(g)
			hard.NoErr(t, err)
			hard.Eq(t, got, tt.want)
		})
	}
}

// TestPreparedGeometryConcurrentFirstUse shares each newly prepared geometry
// between goroutines, so the first calls, which fill its caches and build its
// indexes, run at the same time. Run it with -race.
func TestPreparedGeometryConcurrentFirstUse(t *testing.T) {
	targets := []string{
		"POINT(1 1)",
		"MULTIPOINT((1 1),(3 3))",
		"LINESTRING(0 0,1 1,2 0,3 1,4 0)",
		"MULTILINESTRING((0 0,4 4),(0 4,4 0))",
		"POLYGON((0 0,4 0,4 1,1 1,1 3,4 3,4 4,0 4,0 0))",
		"MULTIPOLYGON(((0 0,1 0,1 1,0 1,0 0)),((2 2,3 2,3 3,2 3,2 2)))",
	}
	args := []string{
		"POINT(0.5 0.5)",
		"LINESTRING(2 -1,2 5)",
		"POLYGON((2 -1,3 -1,3 2,2 2,2 -1))",
		"POLYGON((-1 -1,5 -1,5 5,-1 5,-1 -1))",
	}
	type method func(geom.PreparedGeometry, geom.Geometry) (string, error)
	predicate := func(fn func(geom.PreparedGeometry, geom.Geometry) (bool, error)) method {
		return func(pg geom.PreparedGeometry, g geom.Geometry) (string, error) {
			got, err := fn(pg, g)
			return strconv.FormatBool(got), err
		}
	}
	methods := []struct {
		name string
		fn   method
	}{
		{"Intersects", predicate(geom.PreparedGeometry.Intersects)},
		{"Contains", predicate(geom.PreparedGeometry.Contains)},
		{"ContainsProperly", predicate(geom.PreparedGeometry.ContainsProperly)},
		{"CoveredBy", predicate(geom.PreparedGeometry.CoveredBy)},
		{"Covers", predicate(geom.PreparedGeometry.Covers)},
		{"Crosses", predicate(geom.PreparedGeometry.Crosses)},
		{"Disjoint", predicate(geom.PreparedGeometry.Disjoint)},
		{"Overlaps", predicate(geom.PreparedGeometry.Overlaps)},
		{"Touches", predicate(geom.PreparedGeometry.Touches)},
		{"Within", predicate(geom.PreparedGeometry.Within)},
		{"Relate", geom.PreparedGeometry.Relate},
	}
	for i, targetWKT := range targets {
		for j, argWKT := range args {
			target := test.FromWKT(t, targetWKT)
			arg := test.FromWKT(t, argWKT)
			for _, m := range methods {
				t.Run(strconv.Itoa(i)+"/"+strconv.Itoa(j)+"/"+m.name, func(t *testing.T) {
					want, err := m.fn(mustPrepare(t, target), arg)
					hard.NoErr(t, err)

					pg := mustPrepare(t, target)
					var wg sync.WaitGroup
					for k := 0; k < 8; k++ {
						wg.Add(1)
						go func() {
							defer wg.Done()
							got, err := m.fn(pg, arg)
							if err != nil {
								t.Error(err)
							} else if got != want {
								t.Errorf("got %v, want %v", got, want)
							}
						}()
					}
					wg.Wait()
				})
			}
		}
	}
}

func mustPrepare(tb testing.TB, g geom.Geometry) geom.PreparedGeometry {
	tb.Helper()
	pg, err := geom.Prepare(g)
	hard.NoErr(tb, err)
	return pg
}
