package geom

import (
	"math"

	"github.com/peterstace/simplefeatures/internal/jtsport/jts"
)

// toJTS converts a Geometry to its JTS port equivalent.
//
// It builds the JTS geometry directly from the coordinates rather than
// marshalling to WKB and parsing it back. The result is the same as the one
// produced by the JTS WKB reader (default factory, non-strict mode): empty
// points stay empty, short line strings are extended to two points, and
// unclosed rings are closed.
func toJTS(g Geometry) (*jts.Geom_Geometry, error) {
	return catch(func() (*jts.Geom_Geometry, error) {
		return jtsConverter{jts.Geom_NewGeometryFactoryDefault()}.geometry(g), nil
	})
}

type jtsConverter struct {
	factory *jts.Geom_GeometryFactory
}

func (c jtsConverter) geometry(g Geometry) *jts.Geom_Geometry {
	switch g.Type() {
	case TypePoint:
		return c.point(g.MustAsPoint()).Geom_Geometry
	case TypeLineString:
		return c.lineString(g.MustAsLineString()).Geom_Geometry
	case TypePolygon:
		return c.polygon(g.MustAsPolygon()).Geom_Geometry
	case TypeMultiPoint:
		mp := g.MustAsMultiPoint()
		pts := make([]*jts.Geom_Point, mp.NumPoints())
		for i := range pts {
			pts[i] = c.point(mp.PointN(i))
		}
		return c.factory.CreateMultiPointFromPoints(pts).Geom_Geometry
	case TypeMultiLineString:
		mls := g.MustAsMultiLineString()
		lss := make([]*jts.Geom_LineString, mls.NumLineStrings())
		for i := range lss {
			lss[i] = c.lineString(mls.LineStringN(i))
		}
		return c.factory.CreateMultiLineStringFromLineStrings(lss).Geom_Geometry
	case TypeMultiPolygon:
		mp := g.MustAsMultiPolygon()
		polys := make([]*jts.Geom_Polygon, mp.NumPolygons())
		for i := range polys {
			polys[i] = c.polygon(mp.PolygonN(i))
		}
		return c.factory.CreateMultiPolygonFromPolygons(polys).Geom_Geometry
	case TypeGeometryCollection:
		gc := g.MustAsGeometryCollection()
		geoms := make([]*jts.Geom_Geometry, gc.NumGeometries())
		for i := range geoms {
			geoms[i] = c.geometry(gc.GeometryN(i))
		}
		return c.factory.CreateGeometryCollectionFromGeometries(geoms).Geom_Geometry
	default:
		panic("unknown geometry type: " + g.Type().String())
	}
}

// sequence copies s into a new JTS coordinate sequence. The ordinates are in
// the same order in both libraries (X, Y, then Z if present, then M if
// present).
func (c jtsConverter) sequence(s Sequence) jts.Geom_CoordinateSequence {
	ct := s.CoordinatesType()
	dim := ct.Dimension()
	measures := 0
	if ct.IsMeasured() {
		measures = 1
	}
	n := s.Length()
	seq := c.factory.GetCoordinateSequenceFactory().CreateWithSizeAndDimensionAndMeasures(n, dim, measures)
	targetDim := seq.GetDimension()
	if targetDim > dim {
		targetDim = dim
	}
	for i := 0; i < n; i++ {
		for j := 0; j < targetDim; j++ {
			seq.SetOrdinate(i, j, s.floats[i*dim+j])
		}
	}
	return seq
}

func (c jtsConverter) point(p Point) *jts.Geom_Point {
	coords, ok := p.Coordinates()
	if !ok || math.IsNaN(coords.X) || math.IsNaN(coords.Y) {
		return c.factory.CreatePoint()
	}
	ct := p.CoordinatesType()
	floats := []float64{coords.X, coords.Y}
	if ct.Is3D() {
		floats = append(floats, coords.Z)
	}
	if ct.IsMeasured() {
		floats = append(floats, coords.M)
	}
	return c.factory.CreatePointFromCoordinateSequence(c.sequence(NewSequence(floats, ct)))
}

func (c jtsConverter) lineString(ls LineString) *jts.Geom_LineString {
	seq := c.sequence(ls.Coordinates())
	if seq.Size() == 1 {
		seq = jts.Geom_CoordinateSequences_Extend(c.factory.GetCoordinateSequenceFactory(), seq, 2)
	}
	return c.factory.CreateLineStringFromCoordinateSequence(seq)
}

func (c jtsConverter) ring(ls LineString) *jts.Geom_LinearRing {
	seq := c.sequence(ls.Coordinates())
	if !jts.Geom_CoordinateSequences_IsRing(seq) {
		seq = jts.Geom_CoordinateSequences_EnsureValidRing(c.factory.GetCoordinateSequenceFactory(), seq)
	}
	return c.factory.CreateLinearRingFromCoordinateSequence(seq)
}

func (c jtsConverter) polygon(p Polygon) *jts.Geom_Polygon {
	n := p.NumRings()
	if n == 0 {
		return c.factory.CreatePolygon()
	}
	shell := c.ring(p.ExteriorRing())
	holes := make([]*jts.Geom_LinearRing, n-1)
	for i := range holes {
		holes[i] = c.ring(p.InteriorRingN(i))
	}
	return c.factory.CreatePolygonWithLinearRingAndHoles(shell, holes)
}
