package geom_test

import (
	"math"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

// TestReflectDeepEqualWorks proves that reflect.DeepEqual works for comparing
// geom.Geometry values.
func TestReflectDeepEqualWorks(t *testing.T) {
	tests := []struct {
		name string
		wkt  string
	}{
		{"Point", "POINT(1 2)"},
		{"LineString", "LINESTRING(1 2,3 4)"},
		{"Polygon", "POLYGON((0 0,0 1,1 0,0 0))"},
		{"MultiPoint", "MULTIPOINT((1 2),(3 4))"},
		{"MultiLineString", "MULTILINESTRING((1 2,3 4),(5 6,7 8))"},
		{"MultiPolygon", "MULTIPOLYGON(((0 0,0 1,1 0,0 0)))"},
		{"GeometryCollection", "GEOMETRYCOLLECTION(POINT(1 2))"},
		{"EmptyPoint", "POINT EMPTY"},
		{"EmptyLineString", "LINESTRING EMPTY"},
		{"EmptyPolygon", "POLYGON EMPTY"},
		{"EmptyMultiPoint", "MULTIPOINT EMPTY"},
		{"EmptyMultiLineString", "MULTILINESTRING EMPTY"},
		{"EmptyMultiPolygon", "MULTIPOLYGON EMPTY"},
		{"EmptyGeometryCollection", "GEOMETRYCOLLECTION EMPTY"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g1 := test.FromWKT(t, tt.wkt)
			g2 := test.FromWKT(t, tt.wkt)
			hard.ExactEquals(t, g1, g2) // The geometries are semantically equal.
			hard.DeepEqual(t, g1, g2)   // And reflect.DeepEqual works as expected.
		})
	}
}

// TestReflectDeepEqualWorksForZeroValue proves that reflect.DeepEqual handles
// the special zero value semantics of geom.Geometry. The zero value of
// Geometry is an empty GeometryCollection with a nil impl, and this is
// semantically equal to manually constructed empty GeometryCollections.
func TestReflectDeepEqualWorksForZeroValue(t *testing.T) {
	// Zero value has impl == nil.
	var g1 geom.Geometry

	// Constructed from WKT.
	g2 := test.FromWKT(t, "GEOMETRYCOLLECTION EMPTY")

	// Manually constructed with nil slice.
	g3 := geom.NewGeometryCollection(nil).AsGeometry()

	// Manually constructed with empty slice.
	g4 := geom.NewGeometryCollection([]geom.Geometry{}).AsGeometry()

	// All four geometries are semantically equal.
	hard.ExactEquals(t, g1, g2)
	hard.ExactEquals(t, g1, g3)
	hard.ExactEquals(t, g1, g4)
	hard.ExactEquals(t, g2, g3)
	hard.ExactEquals(t, g2, g4)
	hard.ExactEquals(t, g3, g4)

	// And reflect.DeepEqual works for all pairs.
	hard.DeepEqual(t, g1, g2)
	hard.DeepEqual(t, g1, g3)
	hard.DeepEqual(t, g1, g4)
	hard.DeepEqual(t, g2, g3)
	hard.DeepEqual(t, g2, g4)
	hard.DeepEqual(t, g3, g4)
}

func zeroValues() []geom.Geometry {
	return []geom.Geometry{
		geom.Point{}.AsGeometry(),
		geom.LineString{}.AsGeometry(),
		geom.Polygon{}.AsGeometry(),
		geom.MultiPoint{}.AsGeometry(),
		geom.MultiLineString{}.AsGeometry(),
		geom.MultiPolygon{}.AsGeometry(),
		geom.GeometryCollection{}.AsGeometry(),
	}
}

// collectionsOfZeroValues gives each collection type holding a single zero
// value member.
func collectionsOfZeroValues() []geom.Geometry {
	gs := []geom.Geometry{
		geom.NewMultiPoint([]geom.Point{{}}).AsGeometry(),
		geom.NewMultiLineString([]geom.LineString{{}}).AsGeometry(),
		geom.NewMultiPolygon([]geom.Polygon{{}}).AsGeometry(),
	}
	for _, m := range zeroValues() {
		gs = append(gs, geom.NewGeometryCollection([]geom.Geometry{m}).AsGeometry())
	}
	return gs
}

func TestReflectDeepEqualWorksForParsedZeroValues(t *testing.T) {
	all := append(zeroValues(), collectionsOfZeroValues()...)
	// GeoJSON has no empty Point, and TWKB writes a bare MULTIPOINT(EMPTY) as
	// an empty MultiPoint because it can't represent an empty Point member. A
	// collection holding one of those keeps it, so only the bare geometry is
	// left out.
	var withoutEmptyMultiPoint []geom.Geometry
	for _, g := range all {
		if g.AsText() != "MULTIPOINT(EMPTY)" {
			withoutEmptyMultiPoint = append(withoutEmptyMultiPoint, g)
		}
	}

	for _, p := range []struct {
		name   string
		inputs []geom.Geometry
		parse  func(*testing.T, geom.Geometry) geom.Geometry
	}{
		{"WKT", all, func(t *testing.T, g geom.Geometry) geom.Geometry {
			t.Helper()
			return test.FromWKT(t, g.AsText())
		}},
		{"WKB", all, func(t *testing.T, g geom.Geometry) geom.Geometry {
			t.Helper()
			got, err := geom.UnmarshalWKB(g.AsBinary())
			hard.NoErr(t, err)
			return got
		}},
		{"GeoJSON", withoutEmptyMultiPoint, func(t *testing.T, g geom.Geometry) geom.Geometry {
			t.Helper()
			buf, err := g.MarshalJSON()
			hard.NoErr(t, err)
			return test.FromGeoJSON(t, string(buf))
		}},
		{"TWKB", withoutEmptyMultiPoint, func(t *testing.T, g geom.Geometry) geom.Geometry {
			t.Helper()
			buf, err := geom.MarshalTWKB(g, 0)
			hard.NoErr(t, err)
			got, err := geom.UnmarshalTWKB(buf)
			hard.NoErr(t, err)
			return got
		}},
	} {
		p := p
		t.Run(p.name, func(t *testing.T) {
			for _, want := range p.inputs {
				want := want
				t.Run(want.AsText(), func(t *testing.T) {
					got := p.parse(t, want)
					hard.ExactEquals(t, got, want)
					hard.DeepEqual(t, got, want)
				})
			}
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnZeroPoint(t *testing.T) {
	var zero geom.Point
	transformed, err := zero.Transform(noopTransform)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.Point
	}{
		{"Reverse", zero.Reverse()},
		{"Force2D", zero.Force2D()},
		{"ForceCoordinatesType XYZ then XY", zero.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", zero.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", zero.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", zero.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", zero.SnapToGrid(0)},
		{"FlipCoordinates", zero.FlipCoordinates()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), zero.AsGeometry())
			hard.DeepEqual(t, tc.got, zero)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnZeroLineString(t *testing.T) {
	var zero geom.LineString
	transformed, err := zero.Transform(noopTransform)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.LineString
	}{
		{"Reverse", zero.Reverse()},
		{"Force2D", zero.Force2D()},
		{"ForceCoordinatesType XYZ then XY", zero.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", zero.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", zero.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", zero.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", zero.SnapToGrid(0)},
		{"FlipCoordinates", zero.FlipCoordinates()},
		{"Densify", zero.Densify(1)},
		{"Simplify", zero.Simplify(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), zero.AsGeometry())
			hard.DeepEqual(t, tc.got, zero)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnZeroPolygon(t *testing.T) {
	var zero geom.Polygon
	transformed, err := zero.Transform(noopTransform)
	hard.NoErr(t, err)
	simplified, err := zero.Simplify(1)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.Polygon
	}{
		{"Reverse", zero.Reverse()},
		{"Force2D", zero.Force2D()},
		{"ForceCoordinatesType XYZ then XY", zero.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", zero.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", zero.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", zero.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", zero.SnapToGrid(0)},
		{"FlipCoordinates", zero.FlipCoordinates()},
		{"Densify", zero.Densify(1)},
		{"ForceCW", zero.ForceCW()},
		{"ForceCCW", zero.ForceCCW()},
		{"Simplify", simplified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), zero.AsGeometry())
			hard.DeepEqual(t, tc.got, zero)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnZeroMultiPoint(t *testing.T) {
	var zero geom.MultiPoint
	transformed, err := zero.Transform(noopTransform)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.MultiPoint
	}{
		{"Reverse", zero.Reverse()},
		{"Force2D", zero.Force2D()},
		{"ForceCoordinatesType XYZ then XY", zero.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", zero.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", zero.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", zero.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", zero.SnapToGrid(0)},
		{"FlipCoordinates", zero.FlipCoordinates()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), zero.AsGeometry())
			hard.DeepEqual(t, tc.got, zero)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnZeroMultiLineString(t *testing.T) {
	var zero geom.MultiLineString
	transformed, err := zero.Transform(noopTransform)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.MultiLineString
	}{
		{"Reverse", zero.Reverse()},
		{"Force2D", zero.Force2D()},
		{"ForceCoordinatesType XYZ then XY", zero.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", zero.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", zero.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", zero.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", zero.SnapToGrid(0)},
		{"FlipCoordinates", zero.FlipCoordinates()},
		{"Densify", zero.Densify(1)},
		{"Simplify", zero.Simplify(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), zero.AsGeometry())
			hard.DeepEqual(t, tc.got, zero)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnZeroMultiPolygon(t *testing.T) {
	var zero geom.MultiPolygon
	transformed, err := zero.Transform(noopTransform)
	hard.NoErr(t, err)
	simplified, err := zero.Simplify(1)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.MultiPolygon
	}{
		{"Reverse", zero.Reverse()},
		{"Force2D", zero.Force2D()},
		{"ForceCoordinatesType XYZ then XY", zero.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", zero.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", zero.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", zero.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", zero.SnapToGrid(0)},
		{"FlipCoordinates", zero.FlipCoordinates()},
		{"Densify", zero.Densify(1)},
		{"ForceCW", zero.ForceCW()},
		{"ForceCCW", zero.ForceCCW()},
		{"Simplify", simplified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), zero.AsGeometry())
			hard.DeepEqual(t, tc.got, zero)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnZeroGeometryCollection(t *testing.T) {
	var zero geom.GeometryCollection
	transformed, err := zero.Transform(noopTransform)
	hard.NoErr(t, err)
	simplified, err := zero.Simplify(1)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.GeometryCollection
	}{
		{"Reverse", zero.Reverse()},
		{"Force2D", zero.Force2D()},
		{"ForceCoordinatesType XYZ then XY", zero.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", zero.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", zero.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", zero.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", zero.SnapToGrid(0)},
		{"FlipCoordinates", zero.FlipCoordinates()},
		{"Densify", zero.Densify(1)},
		{"ForceCW", zero.ForceCW()},
		{"ForceCCW", zero.ForceCCW()},
		{"Simplify", simplified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), zero.AsGeometry())
			hard.DeepEqual(t, tc.got, zero)
		})
	}
}

// Simplify is left out of the tests below, because it removes empty members
// from a collection.

func TestReflectDeepEqualWorksAfterOperationsOnMultiPointOfZeroPoint(t *testing.T) {
	input := geom.NewMultiPoint([]geom.Point{{}})
	transformed, err := input.Transform(noopTransform)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.MultiPoint
	}{
		{"Reverse", input.Reverse()},
		{"Force2D", input.Force2D()},
		{"ForceCoordinatesType XYZ then XY", input.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", input.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", input.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", input.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", input.SnapToGrid(0)},
		{"FlipCoordinates", input.FlipCoordinates()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), input.AsGeometry())
			hard.DeepEqual(t, tc.got, input)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnMultiLineStringOfZeroLineString(t *testing.T) {
	input := geom.NewMultiLineString([]geom.LineString{{}})
	transformed, err := input.Transform(noopTransform)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.MultiLineString
	}{
		{"Reverse", input.Reverse()},
		{"Force2D", input.Force2D()},
		{"ForceCoordinatesType XYZ then XY", input.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", input.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", input.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", input.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", input.SnapToGrid(0)},
		{"FlipCoordinates", input.FlipCoordinates()},
		{"Densify", input.Densify(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), input.AsGeometry())
			hard.DeepEqual(t, tc.got, input)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnMultiPolygonOfZeroPolygon(t *testing.T) {
	input := geom.NewMultiPolygon([]geom.Polygon{{}})
	transformed, err := input.Transform(noopTransform)
	hard.NoErr(t, err)
	for _, tc := range []struct {
		name string
		got  geom.MultiPolygon
	}{
		{"Reverse", input.Reverse()},
		{"Force2D", input.Force2D()},
		{"ForceCoordinatesType XYZ then XY", input.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYM then XY", input.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
		{"ForceCoordinatesType XYZM then XY", input.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
		{"TransformXY", input.TransformXY(identityXY)},
		{"Transform", transformed},
		{"SnapToGrid", input.SnapToGrid(0)},
		{"FlipCoordinates", input.FlipCoordinates()},
		{"Densify", input.Densify(1)},
		{"ForceCW", input.ForceCW()},
		{"ForceCCW", input.ForceCCW()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.got.AsGeometry(), input.AsGeometry())
			hard.DeepEqual(t, tc.got, input)
		})
	}
}

func TestReflectDeepEqualWorksAfterOperationsOnGeometryCollectionOfZeroValue(t *testing.T) {
	for _, member := range zeroValues() {
		input := geom.NewGeometryCollection([]geom.Geometry{member})
		t.Run(input.AsText(), func(t *testing.T) {
			transformed, err := input.Transform(noopTransform)
			hard.NoErr(t, err)
			for _, tc := range []struct {
				name string
				got  geom.GeometryCollection
			}{
				{"Reverse", input.Reverse()},
				{"Force2D", input.Force2D()},
				{"ForceCoordinatesType XYZ then XY", input.ForceCoordinatesType(geom.DimXYZ).ForceCoordinatesType(geom.DimXY)},
				{"ForceCoordinatesType XYM then XY", input.ForceCoordinatesType(geom.DimXYM).ForceCoordinatesType(geom.DimXY)},
				{"ForceCoordinatesType XYZM then XY", input.ForceCoordinatesType(geom.DimXYZM).ForceCoordinatesType(geom.DimXY)},
				{"TransformXY", input.TransformXY(identityXY)},
				{"Transform", transformed},
				{"SnapToGrid", input.SnapToGrid(0)},
				{"FlipCoordinates", input.FlipCoordinates()},
				{"Densify", input.Densify(1)},
				{"ForceCW", input.ForceCW()},
				{"ForceCCW", input.ForceCCW()},
			} {
				t.Run(tc.name, func(t *testing.T) {
					hard.ExactEquals(t, tc.got.AsGeometry(), input.AsGeometry())
					hard.DeepEqual(t, tc.got, input)
				})
			}
		})
	}
}

// TestReflectDeepEqualWorksForZeroValueMemberAfterReorienting checks the zero
// value member of a collection that also has a member needing reorienting.
func TestReflectDeepEqualWorksForZeroValueMemberAfterReorienting(t *testing.T) {
	cw := geom.NewSingleRingPolygonXY(0, 0, 0, 1, 1, 0, 0, 0)
	ccw := geom.NewSingleRingPolygonXY(0, 0, 1, 0, 0, 1, 0, 0)
	var zero geom.Polygon

	for _, tc := range []struct {
		name string
		got  func() geom.Polygon
	}{
		{"MultiPolygon ForceCW", func() geom.Polygon {
			return geom.NewMultiPolygon([]geom.Polygon{ccw, zero}).ForceCW().PolygonN(1)
		}},
		{"MultiPolygon ForceCCW", func() geom.Polygon {
			return geom.NewMultiPolygon([]geom.Polygon{cw, zero}).ForceCCW().PolygonN(1)
		}},
		{"GeometryCollection ForceCW", func() geom.Polygon {
			mp := geom.NewMultiPolygon([]geom.Polygon{ccw, zero}).AsGeometry()
			gc := geom.NewGeometryCollection([]geom.Geometry{mp}).ForceCW()
			return gc.GeometryN(0).MustAsMultiPolygon().PolygonN(1)
		}},
		{"GeometryCollection ForceCCW", func() geom.Polygon {
			mp := geom.NewMultiPolygon([]geom.Polygon{cw, zero}).AsGeometry()
			gc := geom.NewGeometryCollection([]geom.Geometry{mp}).ForceCCW()
			return gc.GeometryN(0).MustAsMultiPolygon().PolygonN(1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.got()
			hard.ExactEquals(t, got.AsGeometry(), zero.AsGeometry())
			hard.DeepEqual(t, got, zero)
		})
	}
}

func TestReflectDeepEqualWorksForReversedSequence(t *testing.T) {
	var zero geom.Sequence
	hard.DeepEqual(t, zero.Reverse(), zero)
}

func TestReflectDeepEqualWorksForEmptySliceOfSequence(t *testing.T) {
	var zero geom.Sequence
	seq := geom.NewSequence([]float64{0, 1, 2, 3}, geom.DimXY)
	hard.DeepEqual(t, seq.Slice(1, 1), zero)
}

// TestReflectDeepEqualDiffersForNaN checks the documented exception to
// reflect.DeepEqual and ExactEquals giving the same result.
func TestReflectDeepEqualDiffersForNaN(t *testing.T) {
	point := func() geom.Geometry {
		return geom.NewPoint(geom.Coordinates{
			XY:   geom.XY{X: 1, Y: 2},
			Z:    math.NaN(),
			Type: geom.DimXYZ,
		}).AsGeometry()
	}
	lineString := func() geom.Geometry {
		seq := geom.NewSequence([]float64{0, 0, math.NaN(), 1, 1, 5}, geom.DimXYZ)
		return geom.NewLineString(seq).AsGeometry()
	}
	for _, tc := range []struct {
		name   string
		g1, g2 geom.Geometry
	}{
		{"Point built separately", point(), point()},
		{"LineString built separately", lineString(), lineString()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hard.ExactEquals(t, tc.g1, tc.g2)
			hard.NotDeepEqual(t, tc.g1, tc.g2)
		})
	}
	t.Run("LineString with itself", func(t *testing.T) {
		ls := lineString()
		hard.ExactEquals(t, ls, ls)
		hard.DeepEqual(t, ls, ls)
	})
}

func identityXY(xy geom.XY) geom.XY {
	return xy
}

func noopTransform(geom.CoordinatesType, []float64) error {
	return nil
}
