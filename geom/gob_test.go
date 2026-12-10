package geom_test

import (
	"bytes"
	"encoding/gob"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
)

func gobRoundTrip(t *testing.T, in any, out any) {
	t.Helper()
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("gob encode: %v", err)
	}
	if err := gob.NewDecoder(&buf).Decode(out); err != nil {
		t.Fatalf("gob decode: %v", err)
	}
}

func TestGeometryGobRoundTrip(t *testing.T) {
	validWKTs := []string{
		"POINT(1 2)",
		"LINESTRING(0 0,1 1,2 0)",
		"POLYGON((0 0,4 0,4 4,0 4,0 0),(1 1,2 1,2 2,1 2,1 1))",
		"GEOMETRYCOLLECTION(POINT(1 2),LINESTRING(0 0,1 1))",
		"POINT EMPTY",
		"POINT ZM(1 2 3 4)",
		"LINESTRING M(0 0 1,1 1 2)",
		"GEOMETRYCOLLECTION Z EMPTY",
	}
	var geoms []geom.Geometry
	for _, wkt := range validWKTs {
		g, err := geom.UnmarshalWKT(wkt)
		if err != nil {
			t.Fatalf("UnmarshalWKT(%q): %v", wkt, err)
		}
		geoms = append(geoms, g)
	}

	// Invalid geometries are only parsed when constraint validation is
	// disabled. They must still round trip.
	invalidWKTs := []string{
		"LINESTRING(1 1)",
	}
	for _, wkt := range invalidWKTs {
		g, err := geom.UnmarshalWKT(wkt, geom.NoValidate{})
		if err != nil {
			t.Fatalf("UnmarshalWKT(%q, NoValidate{}): %v", wkt, err)
		}
		geoms = append(geoms, g)
	}

	// The zero Geometry is an empty GeometryCollection.
	geoms = append(geoms, geom.Geometry{})

	for _, g := range geoms {
		var got geom.Geometry
		gobRoundTrip(t, g, &got)
		if !geom.ExactEquals(got, g) {
			t.Errorf("round trip of %v: got %v", g.AsText(), got.AsText())
		}
	}
}

func TestGeometryGobRoundTripInStruct(t *testing.T) {
	type record struct {
		Zero    geom.Geometry
		Poly    geom.Geometry
		Invalid geom.Geometry
		List    []geom.Geometry
	}
	poly := mustUnmarshalWKT(t, "POLYGON((0 0,4 0,4 4,0 4,0 0))")
	invalid := mustUnmarshalWKTNoValidate(t, "LINESTRING(1 1)")

	in := record{
		Zero:    geom.Geometry{},
		Poly:    poly,
		Invalid: invalid,
		List:    []geom.Geometry{invalid, poly},
	}
	var out record
	gobRoundTrip(t, in, &out)

	if !geom.ExactEquals(out.Zero, in.Zero) {
		t.Errorf("Zero field: got %v", out.Zero.AsText())
	}
	if !geom.ExactEquals(out.Poly, in.Poly) {
		t.Errorf("Poly field: got %v", out.Poly.AsText())
	}
	if !geom.ExactEquals(out.Invalid, in.Invalid) {
		t.Errorf("Invalid field: got %v", out.Invalid.AsText())
	}
	if len(out.List) != len(in.List) {
		t.Fatalf("List field: got %d elements, want %d", len(out.List), len(in.List))
	}
	for i := range in.List {
		if !geom.ExactEquals(out.List[i], in.List[i]) {
			t.Errorf("List[%d]: got %v", i, out.List[i].AsText())
		}
	}
}

func TestConcreteGeometryGobRoundTrip(t *testing.T) {
	p := geom.NewPointXY(1, 2)
	var gotPoint geom.Point
	gobRoundTrip(t, p, &gotPoint)
	if !geom.ExactEquals(gotPoint.AsGeometry(), p.AsGeometry()) {
		t.Errorf("Point round trip: got %v", gotPoint.AsText())
	}

	ls := mustUnmarshalWKT(t, "LINESTRING(0 0,1 1,2 0)").MustAsLineString()
	var gotLS geom.LineString
	gobRoundTrip(t, ls, &gotLS)
	if !geom.ExactEquals(gotLS.AsGeometry(), ls.AsGeometry()) {
		t.Errorf("LineString round trip: got %v", gotLS.AsText())
	}

	// Concrete types skip validation too, so an invalid LineString round
	// trips.
	invalid := geom.NewLineStringXY(1, 1)
	var gotInvalid geom.LineString
	gobRoundTrip(t, invalid, &gotInvalid)
	if !geom.ExactEquals(gotInvalid.AsGeometry(), invalid.AsGeometry()) {
		t.Errorf("invalid LineString round trip: got %v", gotInvalid.AsText())
	}
}

func TestConcreteGeometryGobDecodeWrongType(t *testing.T) {
	lineWKB := mustUnmarshalWKT(t, "LINESTRING(0 0,1 1)").AsBinary()
	var p geom.Point
	if err := p.GobDecode(lineWKB); err == nil {
		t.Error("expected error decoding LINESTRING WKB into a Point")
	}
}

func TestGeometryGobDecodeMalformed(t *testing.T) {
	wkb := mustUnmarshalWKT(t, "POLYGON((0 0,4 0,4 4,0 4,0 0))").AsBinary()
	for _, n := range []int{0, 1, 5, len(wkb) - 1} {
		var g geom.Geometry
		if err := g.GobDecode(wkb[:n]); err == nil {
			t.Errorf("GobDecode of %d truncated bytes: expected error", n)
		}
	}
}

func mustUnmarshalWKT(t *testing.T, wkt string) geom.Geometry {
	t.Helper()
	g, err := geom.UnmarshalWKT(wkt)
	if err != nil {
		t.Fatalf("UnmarshalWKT(%q): %v", wkt, err)
	}
	return g
}

func mustUnmarshalWKTNoValidate(t *testing.T, wkt string) geom.Geometry {
	t.Helper()
	g, err := geom.UnmarshalWKT(wkt, geom.NoValidate{})
	if err != nil {
		t.Fatalf("UnmarshalWKT(%q, NoValidate{}): %v", wkt, err)
	}
	return g
}
