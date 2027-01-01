package geom

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"github.com/peterstace/simplefeatures/internal/jts/javaruntime"
	"github.com/peterstace/simplefeatures/internal/jts/jtsgen"
)

func TestJTSFromGeomMatchesWKBReader(t *testing.T) {
	for _, g := range bridgeCorpus(t) {
		want := captureJTS(func() string { return dumpJTS(jtsFromWKB(g)) })
		got := captureJTS(func() string { return dumpJTS(jtsFromGeom(g)) })
		if got != want {
			t.Errorf("%s\ngot:  %s\nwant: %s", g.AsText(), got, want)
		}
	}
}

func TestGeomFromJTSMatchesWKBWriter(t *testing.T) {
	var inputs []*jtsgen.Geom_Geometry
	for _, g := range bridgeCorpus(t) {
		var in *jtsgen.Geom_Geometry
		if captureJTS(func() string { in = jtsFromWKB(g); return "" }) != "" {
			continue
		}
		for _, op := range []func() *jtsgen.Geom_Geometry{
			func() *jtsgen.Geom_Geometry { return in },
			in.GetBoundary,
			in.GetEnvelope,
			in.ConvexHull,
			func() *jtsgen.Geom_Geometry { return in.Buffer_double(0.5) },
		} {
			var out *jtsgen.Geom_Geometry
			if captureJTS(func() string { out = op(); return "" }) == "" {
				inputs = append(inputs, out)
			}
		}
	}

	// Points with NaN ordinates, which WKBReader never returns.
	f := jtsgen.Geom_GeometryFactory_new()
	nan := math.NaN()
	pts := []*jtsgen.Geom_Point{
		f.CreatePoint_Coordinate(jtsgen.Geom_Coordinate_new_double_double(nan, nan)),
		f.CreatePoint_Coordinate(jtsgen.Geom_Coordinate_new_double_double(nan, 1)),
		f.CreatePoint_Coordinate(jtsgen.Geom_Coordinate_new_double_double(1, nan)),
	}
	for _, p := range pts {
		inputs = append(inputs,
			&p.Geom_Geometry,
			&f.CreateMultiPoint_PointArr([]*jtsgen.Geom_Point{p}).Geom_Geometry,
			&f.CreateGeometryCollection_GeometryArr([]*jtsgen.Geom_Geometry{&p.Geom_Geometry}).Geom_Geometry,
		)
	}

	for _, in := range inputs {
		want, wantErr := geomFromWKB(in)
		got, gotErr := geomFromJTS(in)
		desc := dumpJTS(in)
		if (gotErr != nil) != (wantErr != nil) {
			t.Errorf("%s\ngot error:  %v\nwant error: %v", desc, gotErr, wantErr)
		} else if gotErr == nil && !bytes.Equal(got.AsBinary(), want.AsBinary()) {
			t.Errorf("%s\ngot:  %s\nwant: %s", desc, got.AsText(), want.AsText())
		}
	}
}

// bridgeCorpus returns the WKT literals in the geom tests, parsed without
// validation, and geometries that WKT can't express or that exercise
// WKBReader's repairs of invalid input, each in all four coordinate types.
func bridgeCorpus(t *testing.T) []Geometry {
	t.Helper()
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	wktLiteral := regexp.MustCompile(
		"[\"`]((?:POINT|LINESTRING|POLYGON|MULTIPOINT|MULTILINESTRING|MULTIPOLYGON|GEOMETRYCOLLECTION)" +
			"(?: ?(?:Z|M|ZM))? ?(?:EMPTY|\\([^\"`]*\\)))[\"`]")
	seen := map[string]bool{}
	var out []Geometry

	// Every geometry type, with Z and M values that differ from each other,
	// empty members, a ring that isn't closed and nested collections.
	for _, wkt := range []string{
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
		g, err := UnmarshalWKT(wkt, NoValidate{})
		if err != nil {
			t.Fatal(err)
		}
		seen[wkt] = true
		out = append(out, g)
	}

	for _, f := range files {
		buf, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range wktLiteral.FindAllStringSubmatch(string(buf), -1) {
			if seen[m[1]] {
				continue
			}
			seen[m[1]] = true
			if g, err := UnmarshalWKT(m[1], NoValidate{}); err == nil {
				out = append(out, g)
			}
		}
	}
	if len(out) < 1000 {
		t.Fatalf("only %d WKT literals found", len(out))
	}

	nan := math.NaN()
	out = append(out,
		NewPointXY(nan, 1).AsGeometry(),
		NewPointXY(1, nan).AsGeometry(),
		NewMultiPointXY(nan, 1, 2, 3).AsGeometry(),
		NewPointXY(math.Copysign(0, -1), math.Inf(1)).AsGeometry(),
		NewLineStringXY(1, 2).AsGeometry(),
		NewPolygonXY([]float64{0, 0, 1, 0, 1, 1}).AsGeometry(),
		NewPolygonXY([]float64{0, 0, 1, 0}).AsGeometry(),
		NewPolygonXY([]float64{0, 0}).AsGeometry(),
		NewPolygonXY([]float64{}, []float64{0, 0, 1, 0, 0, 1, 0, 0}).AsGeometry(),
		NewPolygonXY([]float64{0, 0, 2, 0, 0, 2, 0, 0}, []float64{}).AsGeometry(),
	)

	all := make([]Geometry, 0, 4*len(out))
	for _, g := range out {
		for _, ct := range []CoordinatesType{DimXY, DimXYZ, DimXYM, DimXYZM} {
			all = append(all, g.ForceCoordinatesType(ct))
		}
	}
	return all
}

func jtsFromWKB(g Geometry) *jtsgen.Geom_Geometry {
	wkb := g.AsBinary()
	return jtsgen.Io_WKBReader_new().Read_byteArr(unsafe.Slice((*int8)(unsafe.Pointer(&wkb[0])), len(wkb)))
}

func geomFromWKB(g *jtsgen.Geom_Geometry) (Geometry, error) {
	wkb := jtsgen.Io_WKBWriter_new().Write_Geometry(g)
	return UnmarshalWKB(unsafe.Slice((*byte)(unsafe.Pointer(&wkb[0])), len(wkb)), NoValidate{})
}

// captureJTS returns f's result, or the class of the exception it throws.
func captureJTS(f func() string) (reply string) {
	defer func() {
		if r := recover(); r != nil {
			reply = "exception " + jtsClassName(javaruntime.Throwable_ofPanic(r))
		}
	}()
	return f()
}

// dumpJTS describes g's classes, structure, coordinate sequences and the
// bits of every ordinate.
func dumpJTS(g *jtsgen.Geom_Geometry) string {
	var sb strings.Builder
	dumpJTSGeometry(g, &sb)
	return sb.String()
}

func dumpJTSGeometry(g *jtsgen.Geom_Geometry, sb *strings.Builder) {
	fmt.Fprintf(sb, "%s/%d{", jtsClassName(jtsgen.Geom_Geometry_toAny(g)), g.GetSRID())
	switch {
	case jtsgen.Geom_GeometryCollection_isKind(g):
		for i := int32(0); i < g.GetNumGeometries(); i++ {
			if i > 0 {
				sb.WriteByte(',')
			}
			dumpJTSGeometry(g.GetGeometryN_int(i), sb)
		}
	case jtsgen.Geom_Polygon_isKind(g):
		p := jtsgen.Geom_Polygon_downcast(g)
		dumpJTSGeometry(&p.GetExteriorRing().Geom_Geometry, sb)
		for i := int32(0); i < p.GetNumInteriorRing(); i++ {
			sb.WriteByte(',')
			dumpJTSGeometry(&p.GetInteriorRingN_int(i).Geom_Geometry, sb)
		}
	case jtsgen.Geom_LineString_isKind(g):
		dumpJTSSequence(jtsgen.Geom_LineString_downcast(g).GetCoordinateSequence(), sb)
	case jtsgen.Geom_Point_isKind(g):
		dumpJTSSequence(jtsgen.Geom_Point_downcast(g).GetCoordinateSequence(), sb)
	}
	sb.WriteByte('}')
}

func dumpJTSSequence(seq jtsgen.Geom_CoordinateSequence, sb *strings.Builder) {
	fmt.Fprintf(sb, "%s/%d/%d[", jtsClassName(seq), seq.GetDimension(), seq.GetMeasures())
	for i := int32(0); i < seq.Size(); i++ {
		if i > 0 {
			sb.WriteByte(';')
		}
		c := seq.GetCoordinate_int(i)
		fmt.Fprintf(sb, "%s:%s,%s,%s,%s", jtsClassName(jtsgen.Geom_Coordinate_toAny(c)),
			jtsBits(c.GetX()), jtsBits(c.GetY()), jtsBits(c.GetZ()), jtsBits(c.GetM()))
	}
	sb.WriteByte(']')
}

func jtsClassName(o any) string {
	return o.(interface{ JClassName() string }).JClassName()
}

func jtsBits(f float64) string {
	return strconv.FormatUint(math.Float64bits(f), 16)
}

// BenchmarkJTSBridge compares the bridge with converting through WKB, on its
// own and around union and relate in the JTS port.
func BenchmarkJTSBridge(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		ga, gb := wavyPolygon(0, 0, n), wavyPolygon(0.5, 0.3, n)
		ja := jtsFromGeom(ga)
		union := func(a, b *jtsgen.Geom_Geometry) *jtsgen.Geom_Geometry {
			return jtsgen.OperationOverlayng_OverlayNGRobust_overlay(a, b, jtsgen.OperationOverlayng_OverlayNG_UNION)
		}
		relate := jtsgen.OperationRelateng_RelateNG_relate_Geometry_Geometry
		for _, bm := range []struct {
			name string
			fn   func() error
		}{
			{"to/wkb", func() error { jtsFromWKB(ga); return nil }},
			{"to/bridge", func() error { jtsFromGeom(ga); return nil }},
			{"from/wkb", func() error { _, err := geomFromWKB(ja); return err }},
			{"from/bridge", func() error { _, err := geomFromJTS(ja); return err }},
			{"union/wkb", func() error {
				_, err := geomFromWKB(union(jtsFromWKB(ga), jtsFromWKB(gb)))
				return err
			}},
			{"union/bridge", func() error {
				_, err := geomFromJTS(union(jtsFromGeom(ga), jtsFromGeom(gb)))
				return err
			}},
			{"relate/wkb", func() error { relate(jtsFromWKB(ga), jtsFromWKB(gb)); return nil }},
			{"relate/bridge", func() error { relate(jtsFromGeom(ga), jtsFromGeom(gb)); return nil }},
		} {
			b.Run(fmt.Sprintf("%s/n=%d", bm.name, n), func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if err := bm.fn(); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// wavyPolygon returns a star-shaped polygon with n vertices centred on
// (cx, cy).
func wavyPolygon(cx, cy float64, n int) Geometry {
	flat := make([]float64, 0, 2*(n+1))
	for i := 0; i < n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		r := 1 + 0.2*math.Sin(7*a)
		flat = append(flat, cx+r*math.Cos(a), cy+r*math.Sin(a))
	}
	flat = append(flat, flat[0], flat[1])
	return NewPolygonXY(flat).AsGeometry()
}
