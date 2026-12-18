// Package test provides test helpers.
package test

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

func FromWKT(tb testing.TB, wkt string, nv ...geom.NoValidate) geom.Geometry {
	tb.Helper()
	g, err := geom.UnmarshalWKT(wkt, nv...)
	hard.NoErr(tb, err)
	return g
}

func FromGeoJSON(tb testing.TB, geojson string, nv ...geom.NoValidate) geom.Geometry {
	tb.Helper()
	g, err := geom.UnmarshalGeoJSON([]byte(geojson), nv...)
	hard.NoErr(tb, err)
	return g
}

func ReadFile(tb testing.TB, path string) string {
	tb.Helper()
	data, err := os.ReadFile(path)
	hard.NoErr(tb, err)
	return string(data)
}

func ImageToPNG(tb testing.TB, img image.Image) []byte {
	tb.Helper()
	buf := new(bytes.Buffer)
	err := png.Encode(buf, img)
	hard.NoErr(tb, err)
	return buf.Bytes()
}
