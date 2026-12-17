package geom

import (
	"fmt"
	"math"
	"strconv"
	"testing"

	"github.com/peterstace/simplefeatures/internal/jtsport/jts"
)

// TestToJTSMatchesWKBReader checks that converting a geometry directly gives
// the same JTS geometry as marshalling it to WKB and reading that with the
// JTS WKB reader (which is how geometries used to be converted).
func TestToJTSMatchesWKBReader(t *testing.T) {
	for i, wkt := range []string{
		"POINT(1 2)",
		"POINT Z(1 2 3)",
		"POINT M(1 2 4)",
		"POINT ZM(1 2 3 4)",
		"POINT EMPTY",
		"POINT Z EMPTY",
		"LINESTRING(0 0,1 1,2 0)",
		"LINESTRING Z(0 0 1,1 1 2)",
		"LINESTRING M(0 0 1,1 1 2)",
		"LINESTRING ZM(0 0 1 5,1 1 2 6)",
		"LINESTRING EMPTY",
		"LINESTRING(1 1)",
		"POLYGON((0 0,4 0,4 4,0 4,0 0))",
		"POLYGON((0 0,10 0,10 10,0 10,0 0),(3 3,7 3,7 7,3 7,3 3))",
		"POLYGON Z((0 0 1,4 0 2,4 4 3,0 4 4,0 0 1))",
		"POLYGON ZM((0 0 1 9,4 0 2 8,4 4 3 7,0 4 4 6,0 0 1 9))",
		"POLYGON((0 0,4 0,4 4,0 4))",
		"POLYGON EMPTY",
		"MULTIPOINT((0 0),(1 1))",
		"MULTIPOINT((0 0),EMPTY)",
		"MULTIPOINT Z((0 0 1),(1 1 2))",
		"MULTIPOINT EMPTY",
		"MULTILINESTRING((0 0,1 0),(0 1,1 1))",
		"MULTILINESTRING((0 0,1 0),EMPTY)",
		"MULTILINESTRING M((0 0 1,1 0 2))",
		"MULTIPOLYGON(((0 0,1 0,1 1,0 1,0 0)),((2 2,3 2,3 3,2 3,2 2),(2.2 2.2,2.8 2.2,2.8 2.8,2.2 2.2)))",
		"MULTIPOLYGON(((0 0,1 0,1 1,0 1,0 0)),EMPTY)",
		"MULTIPOLYGON ZM(((0 0 1 2,1 0 1 2,1 1 1 2,0 0 1 2)))",
		"MULTIPOLYGON EMPTY",
		"GEOMETRYCOLLECTION(POINT(0 0),LINESTRING(1 1,2 2),POLYGON((3 3,6 3,6 6,3 6,3 3)))",
		"GEOMETRYCOLLECTION(POINT EMPTY,GEOMETRYCOLLECTION(POINT(1 2),MULTIPOINT((3 4))))",
		"GEOMETRYCOLLECTION Z(POINT Z(0 0 1),LINESTRING Z(1 1 1,2 2 2))",
		"GEOMETRYCOLLECTION EMPTY",
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			g, err := UnmarshalWKT(wkt, NoValidate{})
			if err != nil {
				t.Fatal(err)
			}
			want, err := jts.Io_NewWKBReader().ReadBytes(g.AsBinary())
			if err != nil {
				t.Fatal(err)
			}
			got, err := toJTS(g)
			if err != nil {
				t.Fatal(err)
			}
			if diff := jtsDiff(got, want); diff != "" {
				t.Fatal(diff)
			}
		})
	}
}

// jtsDiff describes the first difference between two JTS geometries: type,
// emptiness, structure, and every coordinate with its class (XY, XYZ, XYM or
// XYZM) and ordinates.
func jtsDiff(got, want *jts.Geom_Geometry) string {
	if got.GetGeometryType() != want.GetGeometryType() {
		return fmt.Sprintf("type: got %s, want %s", got.GetGeometryType(), want.GetGeometryType())
	}
	if got.IsEmpty() != want.IsEmpty() {
		return fmt.Sprintf("%s: empty: got %v, want %v", got.GetGeometryType(), got.IsEmpty(), want.IsEmpty())
	}
	if got.GetNumGeometries() != want.GetNumGeometries() {
		return fmt.Sprintf("%s: parts: got %d, want %d", got.GetGeometryType(), got.GetNumGeometries(), want.GetNumGeometries())
	}
	switch got.GetGeometryType() {
	case "MultiPoint", "MultiLineString", "MultiPolygon", "GeometryCollection":
		for i := 0; i < got.GetNumGeometries(); i++ {
			if diff := jtsDiff(got.GetGeometryN(i), want.GetGeometryN(i)); diff != "" {
				return fmt.Sprintf("part %d: %s", i, diff)
			}
		}
	}
	gc, wc := got.GetCoordinates(), want.GetCoordinates()
	if len(gc) != len(wc) {
		return fmt.Sprintf("%s: coordinates: got %d, want %d", got.GetGeometryType(), len(gc), len(wc))
	}
	same := func(a, b float64) bool { return a == b || (math.IsNaN(a) && math.IsNaN(b)) }
	for i := range gc {
		g, w := gc[i], wc[i]
		gk, wk := fmt.Sprintf("%T", g.GetChild()), fmt.Sprintf("%T", w.GetChild())
		if gk != wk || !same(g.GetX(), w.GetX()) || !same(g.GetY(), w.GetY()) ||
			!same(g.GetZ(), w.GetZ()) || !same(g.GetM(), w.GetM()) {
			return fmt.Sprintf("%s: coordinate %d: got %s(%v %v %v %v), want %s(%v %v %v %v)",
				got.GetGeometryType(), i, gk, g.GetX(), g.GetY(), g.GetZ(), g.GetM(),
				wk, w.GetX(), w.GetY(), w.GetZ(), w.GetM())
		}
	}
	return ""
}
