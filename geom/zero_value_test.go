package geom_test

import (
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

func TestZeroValueGeometries(t *testing.T) {
	t.Run("Point", func(t *testing.T) {
		var pt geom.Point
		hard.Eq(t, pt.IsEmpty(), true)
		hard.Eq(t, pt.CoordinatesType(), geom.DimXY)
	})
	t.Run("LineString", func(t *testing.T) {
		var ls geom.LineString
		hard.Eq(t, ls.Coordinates().Length(), 0)
		hard.Eq(t, ls.CoordinatesType(), geom.DimXY)
	})
	t.Run("Polygon", func(t *testing.T) {
		var p geom.Polygon
		hard.Eq(t, p.IsEmpty(), true)
		hard.Eq(t, p.CoordinatesType(), geom.DimXY)
	})
	t.Run("MultiPoint", func(t *testing.T) {
		var mp geom.MultiPoint
		hard.Eq(t, mp.NumPoints(), 0)
		hard.Eq(t, mp.CoordinatesType(), geom.DimXY)
	})
	t.Run("MultiLineString", func(t *testing.T) {
		var mls geom.MultiLineString
		hard.Eq(t, mls.NumLineStrings(), 0)
		hard.Eq(t, mls.CoordinatesType(), geom.DimXY)
	})
	t.Run("MultiPolygon", func(t *testing.T) {
		var mp geom.MultiPolygon
		hard.Eq(t, mp.NumPolygons(), 0)
		hard.Eq(t, mp.CoordinatesType(), geom.DimXY)
	})
	t.Run("GeometryCollection", func(t *testing.T) {
		var gc geom.GeometryCollection
		hard.Eq(t, gc.NumGeometries(), 0)
		hard.Eq(t, gc.CoordinatesType(), geom.DimXY)
	})
}

func TestEmptySliceConstructors(t *testing.T) {
	t.Run("Polygon", func(t *testing.T) {
		p := geom.NewPolygon(nil)
		hard.NoErr(t, p.Validate())
		hard.Eq(t, p.IsEmpty(), true)
		hard.Eq(t, p.CoordinatesType(), geom.DimXY)
	})
	t.Run("MultiPoint", func(t *testing.T) {
		mp := geom.NewMultiPoint(nil)
		hard.NoErr(t, mp.Validate())
		hard.Eq(t, mp.NumPoints(), 0)
		hard.Eq(t, mp.CoordinatesType(), geom.DimXY)
	})
	t.Run("MultiLineString", func(t *testing.T) {
		mls := geom.NewMultiLineString(nil)
		hard.NoErr(t, mls.Validate())
		hard.Eq(t, mls.NumLineStrings(), 0)
		hard.Eq(t, mls.CoordinatesType(), geom.DimXY)
	})
	t.Run("MultiPolygon", func(t *testing.T) {
		mp := geom.NewMultiPolygon(nil)
		hard.NoErr(t, mp.Validate())
		hard.Eq(t, mp.NumPolygons(), 0)
		hard.Eq(t, mp.CoordinatesType(), geom.DimXY)
	})
	t.Run("GeometryCollection", func(t *testing.T) {
		gc := geom.NewGeometryCollection(nil)
		hard.NoErr(t, gc.Validate())
		hard.Eq(t, gc.NumGeometries(), 0)
		hard.Eq(t, gc.CoordinatesType(), geom.DimXY)
	})
}
