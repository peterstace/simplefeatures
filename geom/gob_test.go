package geom_test

import (
	"bytes"
	"encoding/gob"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
)

func TestGeometryGobRoundTrip(t *testing.T) {
	wkts := []string{
		"POINT(1 2)",
		"LINESTRING(0 0,1 1,2 0)",
		"POLYGON((0 0,4 0,4 4,0 4,0 0),(1 1,2 1,2 2,1 2,1 1))",
		"GEOMETRYCOLLECTION(POINT(1 2),LINESTRING(0 0,1 1))",
		"POINT EMPTY",
	}
	for _, wkt := range wkts {
		g, err := geom.UnmarshalWKT(wkt)
		if err != nil {
			t.Fatalf("UnmarshalWKT(%q): %v", wkt, err)
		}

		var buf bytes.Buffer
		if err := gob.NewEncoder(&buf).Encode(g); err != nil {
			t.Fatalf("gob encode %q: %v", wkt, err)
		}
		var got geom.Geometry
		if err := gob.NewDecoder(&buf).Decode(&got); err != nil {
			t.Fatalf("gob decode %q: %v", wkt, err)
		}
		if !geom.ExactEquals(got, g) {
			t.Errorf("round trip of %q: got %v", wkt, got.AsText())
		}
	}
}
