package geom

import (
	"errors"
	"fmt"
	"math"

	"github.com/peterstace/simplefeatures/internal/jts/jtsgen"
)

// jtsFromGeom converts g to a geometry of the JTS port. The result is what
// the port's WKBReader returns for g's WKB, down to the class of each
// coordinate sequence and coordinate. The oracle loads its inputs through
// WKBReader, so its comparisons with JTS cover geometries built here.
func jtsFromGeom(g Geometry) *jtsgen.Geom_Geometry {
	b := jtsBuilder{f: jtsgen.Geom_GeometryFactory_new()}
	return b.geometry(g)
}

type jtsBuilder struct {
	f *jtsgen.Geom_GeometryFactory
}

func (b jtsBuilder) geometry(g Geometry) *jtsgen.Geom_Geometry {
	switch g.Type() {
	case TypePoint:
		return &b.point(g.MustAsPoint()).Geom_Geometry
	case TypeLineString:
		return &b.lineString(g.MustAsLineString()).Geom_Geometry
	case TypePolygon:
		return &b.polygon(g.MustAsPolygon()).Geom_Geometry
	case TypeMultiPoint:
		mp := g.MustAsMultiPoint()
		pts := make([]*jtsgen.Geom_Point, len(mp.points))
		for i, p := range mp.points {
			pts[i] = b.point(p)
		}
		return &b.f.CreateMultiPoint_PointArr(pts).Geom_Geometry
	case TypeMultiLineString:
		mls := g.MustAsMultiLineString()
		lss := make([]*jtsgen.Geom_LineString, len(mls.lines))
		for i, ls := range mls.lines {
			lss[i] = b.lineString(ls)
		}
		return &b.f.CreateMultiLineString_LineStringArr(lss).Geom_Geometry
	case TypeMultiPolygon:
		mp := g.MustAsMultiPolygon()
		polys := make([]*jtsgen.Geom_Polygon, len(mp.polys))
		for i, p := range mp.polys {
			polys[i] = b.polygon(p)
		}
		return &b.f.CreateMultiPolygon_PolygonArr(polys).Geom_Geometry
	case TypeGeometryCollection:
		gc := g.MustAsGeometryCollection()
		children := make([]*jtsgen.Geom_Geometry, len(gc.geoms))
		for i, child := range gc.geoms {
			children[i] = b.geometry(child)
		}
		return &b.f.CreateGeometryCollection_GeometryArr(children).Geom_Geometry
	default:
		panic(fmt.Sprintf("unknown geometry type: %v", g.Type()))
	}
}

func (b jtsBuilder) point(p Point) *jtsgen.Geom_Point {
	// WKB encodes an empty point as NaN ordinates, and WKBReader reads a point
	// with either X or Y NaN as empty.
	c, ok := p.Coordinates()
	if !ok || math.IsNaN(c.X) || math.IsNaN(c.Y) {
		return b.f.CreatePoint()
	}
	floats := []float64{c.X, c.Y}
	if c.Type.Is3D() {
		floats = append(floats, c.Z)
	}
	if c.Type.IsMeasured() {
		floats = append(floats, c.M)
	}
	return b.f.CreatePoint_CoordinateSequence(jtsSequence(NewSequence(floats, c.Type)))
}

func (b jtsBuilder) lineString(ls LineString) *jtsgen.Geom_LineString {
	seq := jtsSequence(ls.seq)
	if seq.Size() == 1 {
		// WKBReader extends a line of one point to two.
		seq = jtsgen.Geom_CoordinateSequences_extend(b.f.GetCoordinateSequenceFactory(), seq, 2)
	}
	return b.f.CreateLineString_CoordinateSequence(seq)
}

func (b jtsBuilder) polygon(p Polygon) *jtsgen.Geom_Polygon {
	if len(p.rings) == 0 {
		return b.f.CreatePolygon()
	}
	shell := b.linearRing(p.rings[0])
	holes := make([]*jtsgen.Geom_LinearRing, len(p.rings)-1)
	for i, r := range p.rings[1:] {
		holes[i] = b.linearRing(r)
	}
	return b.f.CreatePolygon_LinearRing_LinearRingArr(shell, holes)
}

func (b jtsBuilder) linearRing(ls LineString) *jtsgen.Geom_LinearRing {
	seq := jtsSequence(ls.seq)
	if !jtsgen.Geom_CoordinateSequences_isRing(seq) {
		// WKBReader closes an unclosed ring and pads a short one.
		seq = jtsgen.Geom_CoordinateSequences_ensureValidRing(b.f.GetCoordinateSequenceFactory(), seq)
	}
	return b.f.CreateLinearRing_CoordinateSequence(seq)
}

// jtsSequence converts seq to a coordinate sequence of the coordinate class
// that JTS uses for its dimension.
func jtsSequence(seq Sequence) jtsgen.Geom_CoordinateSequence {
	fs := seq.floats
	ctype := seq.ctype
	coords := make([]*jtsgen.Geom_Coordinate, len(fs)/ctype.Dimension())

	// Each coordinate is copied from its constructor, which sets the class ID
	// that the port's casts check, so that one allocation holds them all.
	switch ctype {
	case DimXY:
		block := make([]jtsgen.Geom_CoordinateXY, len(coords))
		for i := range coords {
			block[i] = *jtsgen.Geom_CoordinateXY_new_double_double(fs[2*i], fs[2*i+1])
			coords[i] = &block[i].Geom_Coordinate
		}
	case DimXYZ:
		block := make([]jtsgen.Geom_Coordinate, len(coords))
		for i := range coords {
			block[i] = *jtsgen.Geom_Coordinate_new_double_double_double(fs[3*i], fs[3*i+1], fs[3*i+2])
			coords[i] = &block[i]
		}
	case DimXYM:
		block := make([]jtsgen.Geom_CoordinateXYM, len(coords))
		for i := range coords {
			block[i] = *jtsgen.Geom_CoordinateXYM_new_double_double_double(fs[3*i], fs[3*i+1], fs[3*i+2])
			coords[i] = &block[i].Geom_Coordinate
		}
	case DimXYZM:
		block := make([]jtsgen.Geom_CoordinateXYZM, len(coords))
		for i := range coords {
			block[i] = *jtsgen.Geom_CoordinateXYZM_new_double_double_double_double(fs[4*i], fs[4*i+1], fs[4*i+2], fs[4*i+3])
			coords[i] = &block[i].Geom_Coordinate
		}
	}
	var measures int32
	if ctype.IsMeasured() {
		measures = 1
	}
	return jtsgen.GeomImpl_CoordinateArraySequence_new_CoordinateArr_int_int(coords, int32(ctype.Dimension()), measures)
}

// geomFromJTS converts a geometry of the JTS port to geom, dropping Z and M.
// The result is what UnmarshalWKB (with NoValidate) returns for the WKB that
// the port's default WKBWriter writes for g, which has X and Y only.
func geomFromJTS(g *jtsgen.Geom_Geometry) (Geometry, error) {
	switch {
	case jtsgen.Geom_Point_isKind(g):
		p, err := pointFromJTS(jtsgen.Geom_Point_downcast(g))
		return p.AsGeometry(), err
	case jtsgen.Geom_LineString_isKind(g):
		return lineStringFromJTS(jtsgen.Geom_LineString_downcast(g)).AsGeometry(), nil
	case jtsgen.Geom_Polygon_isKind(g):
		return polygonFromJTS(jtsgen.Geom_Polygon_downcast(g)).AsGeometry(), nil
	case jtsgen.Geom_MultiPoint_isKind(g):
		pts := make([]Point, g.GetNumGeometries())
		for i := range pts {
			var err error
			pts[i], err = pointFromJTS(jtsgen.Geom_Point_downcast(g.GetGeometryN_int(int32(i))))
			if err != nil {
				return Geometry{}, err
			}
		}
		return NewMultiPoint(pts).AsGeometry(), nil
	case jtsgen.Geom_MultiLineString_isKind(g):
		lss := make([]LineString, g.GetNumGeometries())
		for i := range lss {
			lss[i] = lineStringFromJTS(jtsgen.Geom_LineString_downcast(g.GetGeometryN_int(int32(i))))
		}
		return NewMultiLineString(lss).AsGeometry(), nil
	case jtsgen.Geom_MultiPolygon_isKind(g):
		polys := make([]Polygon, g.GetNumGeometries())
		for i := range polys {
			polys[i] = polygonFromJTS(jtsgen.Geom_Polygon_downcast(g.GetGeometryN_int(int32(i))))
		}
		return NewMultiPolygon(polys).AsGeometry(), nil
	case jtsgen.Geom_GeometryCollection_isKind(g):
		children := make([]Geometry, g.GetNumGeometries())
		for i := range children {
			var err error
			children[i], err = geomFromJTS(g.GetGeometryN_int(int32(i)))
			if err != nil {
				return Geometry{}, err
			}
		}
		return NewGeometryCollection(children).AsGeometry(), nil
	default:
		return Geometry{}, fmt.Errorf("unexpected JTS geometry type: %s", g.GetGeometryType().Go())
	}
}

func pointFromJTS(p *jtsgen.Geom_Point) (Point, error) {
	seq := p.GetCoordinateSequence()
	if seq.Size() == 0 {
		return Point{}, nil
	}
	x, y := seq.GetX_int(0), seq.GetY_int(0)
	switch {
	case math.IsNaN(x) && math.IsNaN(y):
		return Point{}, nil
	case math.IsNaN(x) || math.IsNaN(y):
		return Point{}, errors.New("point contains mixed NaN values")
	}
	return NewPointXY(x, y), nil
}

func lineStringFromJTS(ls *jtsgen.Geom_LineString) LineString {
	return NewLineString(xySequenceFromJTS(ls.GetCoordinateSequence()))
}

func polygonFromJTS(p *jtsgen.Geom_Polygon) Polygon {
	if p.IsEmpty() {
		return Polygon{}
	}
	rings := make([]LineString, 1+p.GetNumInteriorRing())
	rings[0] = lineStringFromJTS(&p.GetExteriorRing().Geom_LineString)
	for i := range rings[1:] {
		rings[i+1] = lineStringFromJTS(&p.GetInteriorRingN_int(int32(i)).Geom_LineString)
	}
	return NewPolygon(rings)
}

func xySequenceFromJTS(seq jtsgen.Geom_CoordinateSequence) Sequence {
	n := int(seq.Size())
	floats := make([]float64, 2*n)
	for i := 0; i < n; i++ {
		floats[2*i] = seq.GetX_int(int32(i))
		floats[2*i+1] = seq.GetY_int(int32(i))
	}
	return NewSequence(floats, DimXY)
}
