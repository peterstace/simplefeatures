package geom_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

func TestExactEqualsZTolerance(t *testing.T) {
	for _, zmc := range []struct {
		zOrM string
		opt  geom.ExactEqualsOption
	}{
		{"Z", geom.ToleranceZ(0.1)},
		{"M", geom.ToleranceM(0.1)},
	} {
		t.Run(zmc.zOrM, func(t *testing.T) {
			for i, tc := range []struct {
				body1, body2 string
				wantEq       bool
			}{
				{"(1 2 5)", "(1 2 5.5)", false},
				{"(1 2 5)", "(1 2 5.05)", true},
				{"(1 2 5)", "(1 3 5.05)", false},
			} {
				t.Run(strconv.Itoa(i), func(t *testing.T) {
					g1 := test.FromWKT(t, "POINT "+zmc.zOrM+tc.body1)
					g2 := test.FromWKT(t, "POINT "+zmc.zOrM+tc.body2)
					gotEq := geom.ExactEquals(g1, g2, zmc.opt)
					if gotEq != tc.wantEq {
						t.Errorf("got=%v want=%v", gotEq, tc.wantEq)
					}
				})
			}
		})
	}
}

func TestExactEquals(t *testing.T) {
	wkts := map[string]string{
		"pt_a": "POINT(2 3)",
		"pt_b": "POINT(3 -1)",
		"pt_c": "POINT(2.09 2.91)",
		"pt_d": "POINT(2.08 2.92)",
		"pt_f": "POINT(3.125 -1)",

		"pt_empty":    "POINT EMPTY",
		"pt_empty_z":  "POINT Z EMPTY",
		"pt_empty_m":  "POINT M EMPTY",
		"pt_empty_zm": "POINT ZM EMPTY",

		"pt_a_z":  "POINT Z (2 3 4)",
		"pt_a_m":  "POINT M (2 3 4)",
		"pt_a_zm": "POINT ZM (2 3 4 5)",

		"ln_a": "LINESTRING(1 2,3 4)",
		"ln_b": "LINESTRING(1 2,3 3.9)",
		"ln_c": "LINESTRING(1.1 2,3 4)",
		"ln_d": "LINESTRING(3 4,1 2)",

		"ls_empty":    "LINESTRING EMPTY",
		"ls_empty_z":  "LINESTRING Z EMPTY",
		"ls_empty_m":  "LINESTRING M EMPTY",
		"ls_empty_zm": "LINESTRING ZM EMPTY",

		"ls_a": "LINESTRING(1 2,3 4,5 6)",
		"ls_b": "LINESTRING(1 2,3 4,5 6.1)",
		"ls_c": "LINESTRING(5 6,3 4,1 2)",

		// ccw rings
		"ls_m": "LINESTRING(0 0,1 0,0 1,0 0)",
		"ls_n": "LINESTRING(1 0,0 1,0 0,1 0)",
		"ls_o": "LINESTRING(0 1,0 0,1 0,0 1)",
		// cw rings
		"ls_p": "LINESTRING(0 0,0 1,1 0,0 0)",
		"ls_q": "LINESTRING(1 0,0 0,0 1,1 0)",
		"ls_r": "LINESTRING(0 1,1 0,0 0,0 1)",

		"p_empty":    "POLYGON EMPTY",
		"p_empty_z":  "POLYGON Z EMPTY",
		"p_empty_m":  "POLYGON M EMPTY",
		"p_empty_zm": "POLYGON ZM EMPTY",

		"p_a": "POLYGON((0 0,0 1,1 0,0 0))",
		"p_b": "POLYGON((0 0,1 0,0 1,0 0))",
		"p_c": "POLYGON((0 0,0 1,1 1,1 0,0 0))",
		"p_d": "POLYGON((0 0,0 1,1 1,1 0.1,0 0))",

		"p_e": `POLYGON(
			(0 0,5 0,5 3,0 3,0 0),
			(1 1,2 1,2 2,1 2,1 1),
			(3 1,4 1,4 2,3 2,3 1)
		)`,
		"p_f": `POLYGON(
			(0 0,5 0,5 3,0 3,0 0),
			(3 1,4 1,4 2,3 2,3 1),
			(1 1,2 1,2 2,1 2,1 1)
		)`,

		"mp_empty":    "MULTIPOINT EMPTY",
		"mp_empty_z":  "MULTIPOINT Z EMPTY",
		"mp_empty_m":  "MULTIPOINT M EMPTY",
		"mp_empty_zm": "MULTIPOINT ZM EMPTY",

		"mp_1_a": "MULTIPOINT(4 8)",
		"mp_1_b": "MULTIPOINT(4 8.1)",
		"mp_1_c": "MULTIPOINT(2 5)",

		"mp_2_a": "MULTIPOINT(4 2,7 5)",
		"mp_2_b": "MULTIPOINT(4 1.9,7.1 5)",
		"mp_2_c": "MULTIPOINT(3 8,2 5)",
		"mp_2_d": "MULTIPOINT(2 5,3 8)",

		"mp_2_e": "MULTIPOINT(2 5,2 5)",

		"mp_3_a": "MULTIPOINT(1 1,1 2,2 1)",
		"mp_3_b": "MULTIPOINT(1 1,2 1,1 2)",
		"mp_3_c": "MULTIPOINT(1 2,1 1,2 1)",
		"mp_3_d": "MULTIPOINT(1 2,2 1,1 1)",
		"mp_3_e": "MULTIPOINT(2 1,1 1,1 2)",
		"mp_3_f": "MULTIPOINT(2 1,1 2,1 1)",

		"mp_3_g": "MULTIPOINT(3 3,3 3,7 6)",
		"mp_3_h": "MULTIPOINT(7 6,3 3,3 3)",
		"mp_3_i": "MULTIPOINT(3 3,7 6,3 3)",

		"mls_empty":    "MULTILINESTRING EMPTY",
		"mls_empty_z":  "MULTILINESTRING Z EMPTY",
		"mls_empty_m":  "MULTILINESTRING M EMPTY",
		"mls_empty_zm": "MULTILINESTRING ZM EMPTY",

		"mls_a": "MULTILINESTRING((0 1,2 3,4 5))",
		"mls_b": "MULTILINESTRING((4 5,2 3,0 1))",

		"mls_c": `MULTILINESTRING(
			(5 3,4 8,1 2,9 8),
			(8 4,6 1,3 9,0 2)
		)`,
		"mls_d": `MULTILINESTRING(
			(8 4,6 1,3 9,0 2),
			(5 3,4 8,1 2,9 8)
		)`,

		"mpo_empty":    "MULTIPOLYGON EMPTY",
		"mpo_empty_z":  "MULTIPOLYGON Z EMPTY",
		"mpo_empty_m":  "MULTIPOLYGON M EMPTY",
		"mpo_empty_zm": "MULTIPOLYGON ZM EMPTY",

		"mpo_1_a": "MULTIPOLYGON(((0 0,0 1,1 0,0 0)))",
		"mpo_1_b": "MULTIPOLYGON(((0 0,1 0,0 1,0 0)))",
		"mpo_1_c": "MULTIPOLYGON(((0 0,0 1,1 1,1 0,0 0)))",

		"g_empty":    "GEOMETRYCOLLECTION EMPTY",
		"g_empty_z":  "GEOMETRYCOLLECTION Z EMPTY",
		"g_empty_m":  "GEOMETRYCOLLECTION M EMPTY",
		"g_empty_zm": "GEOMETRYCOLLECTION ZM EMPTY",

		"g_1_a": "GEOMETRYCOLLECTION(POINT(1 2))",
		"g_1_b": "GEOMETRYCOLLECTION(POINT(1 3))",
		"g_1_c": "GEOMETRYCOLLECTION(POINT(1.1 9))",
		"g_1_d": "GEOMETRYCOLLECTION(POINT(1.0 9))",
		"g_2_a": "GEOMETRYCOLLECTION(POINT(1 3),LINESTRING(1 2,3 4))",
		"g_2_b": "GEOMETRYCOLLECTION(LINESTRING(1 2,3 4),POINT(1 3))",
		"g_2_c": "GEOMETRYCOLLECTION(GEOMETRYCOLLECTION(POINT(1 5),LINESTRING(1 2,3 4)))",
		"g_2_d": "GEOMETRYCOLLECTION(GEOMETRYCOLLECTION(LINESTRING(1 2,3 4),POINT(1 5)))",

		// Reproduces bugs from fuzz tests:
		"b_1": "LINESTRING(0 0,1 1)",
		"b_2": "MULTIPOINT(0 0,1 1)",
	}

	type pair struct{ keyA, keyB string }
	eqWithTolerance := []pair{
		{"pt_a", "pt_d"},
		{"pt_c", "pt_d"},
		{"pt_f", "pt_b"},

		{"ln_a", "ln_b"},
		{"ln_b", "ln_c"},
		{"ln_a", "ln_c"},

		{"ls_a", "ls_b"},

		{"mp_1_a", "mp_1_b"},
		{"mp_2_a", "mp_2_b"},

		{"p_c", "p_d"},

		{"g_1_c", "g_1_d"},
	}

	eqWithoutOrder := []pair{
		{"ln_a", "ln_d"},
		{"ls_a", "ls_c"},

		// ls_m/n/o are CCW rotations of each other, ls_p/q/r are CW rotations.
		// For standalone LineStrings, only reversal is considered (not rotation),
		// so only the reversal pairs are equal: (m,p), (n,q), (o,r).
		{"ls_m", "ls_p"},
		{"ls_n", "ls_q"},
		{"ls_o", "ls_r"},

		{"mp_2_c", "mp_2_d"},

		{"mp_3_a", "mp_3_b"},
		{"mp_3_a", "mp_3_c"},
		{"mp_3_a", "mp_3_d"},
		{"mp_3_a", "mp_3_e"},
		{"mp_3_a", "mp_3_f"},
		{"mp_3_b", "mp_3_c"},
		{"mp_3_b", "mp_3_d"},
		{"mp_3_b", "mp_3_e"},
		{"mp_3_b", "mp_3_f"},
		{"mp_3_c", "mp_3_d"},
		{"mp_3_c", "mp_3_e"},
		{"mp_3_c", "mp_3_f"},
		{"mp_3_d", "mp_3_e"},
		{"mp_3_d", "mp_3_f"},
		{"mp_3_e", "mp_3_f"},

		{"mp_3_g", "mp_3_h"},
		{"mp_3_h", "mp_3_i"},
		{"mp_3_i", "mp_3_g"},

		{"p_a", "p_b"},
		{"p_e", "p_f"},

		{"mls_a", "mls_b"},
		{"mls_c", "mls_d"},

		{"mpo_1_a", "mpo_1_b"},

		{"g_2_a", "g_2_b"},
		{"g_2_c", "g_2_d"},
	}

	for _, p := range append(eqWithTolerance, eqWithoutOrder...) {
		if _, ok := wkts[p.keyA]; !ok {
			t.Fatalf("bad test setup: %v doesn't exist", p.keyA)
		}
		if _, ok := wkts[p.keyB]; !ok {
			t.Fatalf("bad test setup: %v doesn't exist", p.keyB)
		}
	}

	t.Run("reflexive", func(t *testing.T) {
		for key, wkt := range wkts {
			t.Run(key, func(t *testing.T) {
				g := test.FromWKT(t, wkt)
				t.Run("no options", func(t *testing.T) {
					if !geom.ExactEquals(g, g) {
						t.Logf("WKT: %v", wkt)
						t.Errorf("should be equal to itself")
					}
				})
			})
		}
	})
	t.Run("equal with tolerance", func(t *testing.T) {
		for keyA := range wkts {
			for keyB := range wkts {
				t.Run(keyA+" and "+keyB, func(t *testing.T) {
					var want bool
					if keyA == keyB {
						want = true
					}
					for _, p := range eqWithTolerance {
						if (keyA == p.keyA && keyB == p.keyB) || (keyA == p.keyB && keyB == p.keyA) {
							want = true
							break
						}
					}
					gA := test.FromWKT(t, wkts[keyA])
					gB := test.FromWKT(t, wkts[keyB])
					got := geom.ExactEquals(gA, gB, geom.ToleranceXY(0.125))
					if got != want {
						t.Logf("WKT A: %v", wkts[keyA])
						t.Logf("WKT B: %v", wkts[keyB])
						t.Errorf("got=%v want=%v", got, want)
					}
				})
			}
		}
	})
	t.Run("equal ignoring order", func(t *testing.T) {
		for keyA := range wkts {
			for keyB := range wkts {
				t.Run(keyA+" and "+keyB, func(t *testing.T) {
					var want bool
					if keyA == keyB {
						want = true
					}
					for _, p := range eqWithoutOrder {
						if (keyA == p.keyA && keyB == p.keyB) || (keyA == p.keyB && keyB == p.keyA) {
							want = true
							break
						}
					}
					gA := test.FromWKT(t, wkts[keyA])
					gB := test.FromWKT(t, wkts[keyB])
					got := geom.ExactEquals(gA, gB, geom.IgnoreOrder)
					if got != want {
						t.Logf("WKT A: %v", wkts[keyA])
						t.Logf("WKT B: %v", wkts[keyB])
						t.Errorf("got=%v want=%v", got, want)
					}
				})
			}
		}
	})
}

func TestExactEqualsNonSimpleRing(t *testing.T) {
	// Note: Polygons are invalid, but that shouldn't stop ExactEquals from
	// working (in particular, the IgonreOrder option).
	const (
		wkt1 = "POLYGON((0 0,3 3,3 0,0 3,0 0),(1 1,2 2,2 1,1 2,1 1))"
		wkt2 = "POLYGON((0 0,3 3,3 0,0 3,0 0),(2 2,2 1,1 2,1 1,2 2))"
	)
	g1 := test.FromWKT(t, wkt1, geom.NoValidate{})
	g2 := test.FromWKT(t, wkt2, geom.NoValidate{})
	hard.True(t, geom.ExactEquals(g1, g2, geom.IgnoreOrder))
}

func TestExactEqualsNonFinite(t *testing.T) {
	var (
		nan = math.NaN()
		inf = math.Inf(1)
	)
	for _, dim := range []struct {
		name string
		set  func(*geom.Coordinates, float64)
	}{
		{"X", func(c *geom.Coordinates, v float64) { c.X = v }},
		{"Y", func(c *geom.Coordinates, v float64) { c.Y = v }},
		{"Z", func(c *geom.Coordinates, v float64) { c.Z = v }},
		{"M", func(c *geom.Coordinates, v float64) { c.M = v }},
	} {
		point := func(v float64) geom.Geometry {
			c := geom.Coordinates{XY: geom.XY{X: 1, Y: 2}, Z: 3, M: 4, Type: geom.DimXYZM}
			dim.set(&c, v)
			return geom.NewPoint(c).AsGeometry()
		}
		for _, tc := range []struct {
			name       string
			v1, v2     float64
			want       bool
			wantInfTol bool
		}{
			{"NaN and NaN", nan, nan, true, true},
			{"NaN and finite", nan, 5, false, false},
			{"NaN and +Inf", nan, inf, false, false},
			{"NaN and -Inf", nan, -inf, false, false},
			{"+Inf and +Inf", inf, inf, true, true},
			{"-Inf and -Inf", -inf, -inf, true, true},
			{"+Inf and -Inf", inf, -inf, false, true},
			{"+Inf and finite", inf, 5, false, true},
		} {
			t.Run(dim.name+" "+tc.name, func(t *testing.T) {
				g1, g2 := point(tc.v1), point(tc.v2)
				for _, opts := range []struct {
					name string
					tol  float64
					want bool
				}{
					{"zero tolerance", 0, tc.want},
					{"finite tolerance", 10, tc.want},
					{"infinite tolerance", inf, tc.wantInfTol},
				} {
					t.Run(opts.name, func(t *testing.T) {
						tols := []geom.ExactEqualsOption{
							geom.ToleranceXY(opts.tol),
							geom.ToleranceZ(opts.tol),
							geom.ToleranceM(opts.tol),
						}
						hard.Eq(t, geom.ExactEquals(g1, g2, tols...), opts.want)
						hard.Eq(t, geom.ExactEquals(g2, g1, tols...), opts.want)
					})
				}
			})
		}
	}
}

// TestExactEqualsNonFiniteXYChecksOtherAxis checks that when X is the same
// non-finite value in both points, their Y values are still compared (and the
// other way around).
func TestExactEqualsNonFiniteXYChecksOtherAxis(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		for _, tc := range []struct {
			name   string
			p1, p2 geom.XY
		}{
			{"X", geom.XY{X: v, Y: 2}, geom.XY{X: v, Y: 5}},
			{"Y", geom.XY{X: 2, Y: v}, geom.XY{X: 5, Y: v}},
		} {
			t.Run(tc.name+" "+strconv.FormatFloat(v, 'g', -1, 64), func(t *testing.T) {
				g1 := tc.p1.AsPoint().AsGeometry()
				g2 := tc.p2.AsPoint().AsGeometry()
				hard.NotExactEquals(t, g1, g2)
				hard.NotExactEquals(t, g1, g2, geom.ToleranceXY(2.9))
				hard.ExactEquals(t, g1, g2, geom.ToleranceXY(3.1))
			})
		}
	}
}

func TestExactEqualsNaNIgnoreOrder(t *testing.T) {
	nan := math.NaN()
	lineString := func(coords ...float64) geom.Geometry {
		return geom.NewLineString(geom.NewSequence(coords, geom.DimXYZ)).AsGeometry()
	}
	var (
		forward  = lineString(0, 0, nan, 1, 1, 5)
		reversed = lineString(1, 1, 5, 0, 0, nan)
		noNaN    = lineString(1, 1, 5, 0, 0, 5)
	)
	hard.NotExactEquals(t, forward, reversed)
	hard.ExactEquals(t, forward, reversed, geom.IgnoreOrder)
	hard.NotExactEquals(t, forward, noNaN, geom.IgnoreOrder)
}

// TestExactEqualsNaNIgnoreOrderRings checks that the start point of a polygon
// ring is ignored when the ring contains a NaN, including when the NaN is in
// the point that closes the ring.
func TestExactEqualsNaNIgnoreOrderRings(t *testing.T) {
	nan := math.NaN()

	// The rings are given without their closing point.
	for _, tc := range []struct {
		name string
		ring []geom.XY
	}{
		{"triangle with NaN X", []geom.XY{{X: nan, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}}},
		{"triangle with NaN Y", []geom.XY{{X: 0, Y: nan}, {X: 1, Y: 0}, {X: 1, Y: 1}}},
		{"quad with NaN X", []geom.XY{{X: nan, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}},
		{"quad with NaN Y", []geom.XY{{X: 0, Y: nan}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}},
		{"quad with NaN X and Y", []geom.XY{{X: nan, Y: nan}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := len(tc.ring)
			polygon := func(start, step int) geom.Geometry {
				var coords []float64
				for i := 0; i <= n; i++ {
					xy := tc.ring[(start+i*step)%n]
					coords = append(coords, xy.X, xy.Y)
				}
				ring := geom.NewLineString(geom.NewSequence(coords, geom.DimXY))
				return geom.NewPolygon([]geom.LineString{ring}).AsGeometry()
			}

			original := polygon(0, 1)
			for start := 0; start < n; start++ {
				t.Run(strconv.Itoa(start), func(t *testing.T) {
					rotated := polygon(start, 1)
					hard.ExactEquals(t, original, rotated, geom.IgnoreOrder)
					hard.ExactEquals(t, rotated, original, geom.IgnoreOrder)

					// Stepping by n-1 walks the ring backwards.
					reversed := polygon(start, n-1)
					hard.ExactEquals(t, original, reversed, geom.IgnoreOrder)
					hard.ExactEquals(t, reversed, original, geom.IgnoreOrder)
				})
			}
		})
	}
}
