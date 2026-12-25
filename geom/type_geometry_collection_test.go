package geom_test

import (
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

func nestInCollections(g geom.Geometry, depth int) geom.Geometry {
	for i := 0; i < depth; i++ {
		g = geom.NewGeometryCollection([]geom.Geometry{g}).AsGeometry()
	}
	return g
}

var collectionSink geom.GeometryCollection

func TestNewGeometryCollectionDoesNotCopyNestedMembers(t *testing.T) {
	leaf := test.FromWKT(t, "MULTIPOINT(1 2,3 4,5 6)")
	wrap := func(g geom.Geometry) func() {
		return func() { collectionSink = geom.NewGeometryCollection([]geom.Geometry{g}) }
	}
	shallow := testing.AllocsPerRun(10, wrap(nestInCollections(leaf, 1)))
	deep := testing.AllocsPerRun(10, wrap(nestInCollections(leaf, 100)))
	hard.Eq(t, deep, shallow)
}

func TestGeometryCollectionForceCoordinatesTypeUnchanged(t *testing.T) {
	gc := nestInCollections(test.FromWKT(t, "MULTIPOINT(1 2,3 4,5 6)"), 100).MustAsGeometryCollection()
	allocs := testing.AllocsPerRun(10, func() { collectionSink = gc.ForceCoordinatesType(geom.DimXY) })
	hard.Eq(t, allocs, 0.0)
	hard.DeepEqual(t, gc.ForceCoordinatesType(geom.DimXY), gc)
}

func TestNewGeometryCollectionForcesNestedMembers(t *testing.T) {
	nestedZ := nestInCollections(test.FromWKT(t, "POINT Z(1 2 3)"), 3)
	gc := geom.NewGeometryCollection([]geom.Geometry{nestedZ, test.FromWKT(t, "POINT(4 5)")})
	hard.ExactEqualsWKT(t, gc.AsGeometry(),
		"GEOMETRYCOLLECTION(GEOMETRYCOLLECTION(GEOMETRYCOLLECTION(GEOMETRYCOLLECTION(POINT(1 2)))),POINT(4 5))")
	hard.Eq(t, gc.GeometryN(0).CoordinatesType(), geom.DimXY)
}

func TestGeometryCollectionHomogenize(t *testing.T) {
	for _, tt := range []struct {
		name, input, want string
	}{
		{
			"empty",
			"GEOMETRYCOLLECTION(POINT EMPTY,MULTILINESTRING EMPTY,GEOMETRYCOLLECTION EMPTY)",
			"GEOMETRYCOLLECTION EMPTY",
		},
		{
			"empty with Z",
			"GEOMETRYCOLLECTION Z(POINT Z EMPTY)",
			"GEOMETRYCOLLECTION Z EMPTY",
		},
		{
			"single nested point",
			"GEOMETRYCOLLECTION(POLYGON EMPTY,GEOMETRYCOLLECTION(POINT(1 2)))",
			"POINT(1 2)",
		},
		{
			"single point from multipoint",
			"GEOMETRYCOLLECTION(MULTIPOINT(EMPTY,(1 2)))",
			"POINT(1 2)",
		},
		{
			"single line from multilinestring",
			"GEOMETRYCOLLECTION(MULTILINESTRING((1 2,3 4)))",
			"LINESTRING(1 2,3 4)",
		},
		{
			"single multipolygon stays intact",
			"GEOMETRYCOLLECTION(POINT EMPTY,MULTIPOLYGON(((0 0,1 0,0 1,0 0)),((2 2,3 2,2 3,2 2))))",
			"MULTIPOLYGON(((0 0,1 0,0 1,0 0)),((2 2,3 2,2 3,2 2)))",
		},
		{
			"drop empty polygons from multipolygon",
			"GEOMETRYCOLLECTION(MULTIPOLYGON(EMPTY,((0 0,1 0,0 1,0 0))))",
			"MULTIPOLYGON(((0 0,1 0,0 1,0 0)))",
		},
		{
			"drop empty polygons from multipolygon with Z",
			"GEOMETRYCOLLECTION Z(POINT Z(1 2 3),MULTIPOLYGON Z(((0 0 1,1 0 1,0 1 1,0 0 1)),EMPTY,((2 2 1,3 2 1,2 3 1,2 2 1))))",
			"GEOMETRYCOLLECTION Z(MULTIPOLYGON Z(((0 0 1,1 0 1,0 1 1,0 0 1)),((2 2 1,3 2 1,2 3 1,2 2 1))),POINT Z(1 2 3))",
		},
		{
			"combine points in order",
			"GEOMETRYCOLLECTION(POINT(2 3),MULTIPOINT((1 2),EMPTY,(2 3)))",
			"MULTIPOINT((2 3),(1 2),(2 3))",
		},
		{
			"combine lines with Z",
			"GEOMETRYCOLLECTION Z(MULTILINESTRING Z(EMPTY,(1 2 3,4 5 6)),LINESTRING Z(7 8 9,10 11 12))",
			"MULTILINESTRING Z((1 2 3,4 5 6),(7 8 9,10 11 12))",
		},
		{
			"keep overlapping polygons separate",
			"GEOMETRYCOLLECTION(POLYGON((0 0,2 0,0 2,0 0)),POLYGON((0 0,3 0,0 3,0 0)))",
			"GEOMETRYCOLLECTION(POLYGON((0 0,2 0,0 2,0 0)),POLYGON((0 0,3 0,0 3,0 0)))",
		},
		{
			"mixed collection",
			"GEOMETRYCOLLECTION(POINT(1 1),POLYGON((0 0,2 0,0 2,0 0)),GEOMETRYCOLLECTION(LINESTRING(1 2,3 4),MULTIPOLYGON(((2 2,4 2,2 4,2 2)))))",
			"GEOMETRYCOLLECTION(MULTIPOLYGON(((2 2,4 2,2 4,2 2))),POLYGON((0 0,2 0,0 2,0 0)),LINESTRING(1 2,3 4),POINT(1 1))",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gc := test.FromWKT(t, tt.input).MustAsGeometryCollection()
			got := gc.Homogenize()
			hard.NoErr(t, got.Validate())
			hard.ExactEqualsWKT(t, got, tt.want)
		})
	}
}

func BenchmarkGeometryCollectionHomogenize(b *testing.B) {
	gc := test.FromWKT(b, "GEOMETRYCOLLECTION(POINT(0 1),MULTIPOINT(2 3,4 5),LINESTRING(1 2,3 4))").MustAsGeometryCollection()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gc.Homogenize()
	}
}
