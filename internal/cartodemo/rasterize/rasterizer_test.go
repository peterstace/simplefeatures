package rasterize_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/cartodemo/rasterize"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

func TestRasterizer(t *testing.T) {
	for _, tc := range []struct {
		name   string
		wkt    string
		golden string
		draw   func(*rasterize.Rasterizer, geom.Geometry)
	}{
		{
			name:   "LineString",
			wkt:    "LINESTRING(4 4, 12 8, 4 12)",
			golden: "testdata/line.png",
			draw: func(r *rasterize.Rasterizer, g geom.Geometry) {
				r.LineString(g.MustAsLineString())
			},
		},
		{
			name:   "MultiLineString",
			wkt:    "MULTILINESTRING((2 3, 14 3), (3 6, 13 13))",
			golden: "testdata/multilinestring.png",
			draw: func(r *rasterize.Rasterizer, g geom.Geometry) {
				r.MultiLineString(g.MustAsMultiLineString())
			},
		},
		{
			name:   "Polygon",
			wkt:    "POLYGON((3 3, 13 5, 8 13, 3 3))",
			golden: "testdata/polygon.png",
			draw: func(r *rasterize.Rasterizer, g geom.Geometry) {
				r.Polygon(g.MustAsPolygon())
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const sz = 16
			rast := rasterize.NewRasterizer(sz, sz)

			g, err := geom.UnmarshalWKT(tc.wkt)
			hard.NoErr(t, err)
			tc.draw(rast, g)

			img := image.NewRGBA(image.Rect(0, 0, sz, sz))
			rast.Draw(img, img.Bounds(), image.NewUniform(color.Black), image.Point{})

			checkGolden(t, tc.golden, img)
		})
	}
}
