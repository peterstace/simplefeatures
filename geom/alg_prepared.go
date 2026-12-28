package geom

import "github.com/peterstace/simplefeatures/internal/jtsport/jts"

// PreparedGeometry is a geometry that has been preprocessed to efficiently
// enable evaluation of spatial predicates and [PreparedGeometry.Relate] against
// many other geometries.
//
// It is created by calling [Prepare] with the geometry to be prepared. The
// prepared geometry caches spatial indices and other structures so that
// repeated evaluations (e.g. [PreparedGeometry.Intersects],
// [PreparedGeometry.Contains], [PreparedGeometry.Relate]) against different
// test geometries are fast. The indices are built when they are first needed
// and reused by later calls, which helps most when the prepared geometry is
// large.
type PreparedGeometry struct {
	geom   Geometry
	prep   jts.GeomPrep_PreparedGeometry
	relate *jts.OperationRelateng_RelateNG
}

// Prepare preprocesses a geometry for efficient repeated predicate evaluation.
func Prepare(g Geometry) (PreparedGeometry, error) {
	return catch(func() (PreparedGeometry, error) {
		jtsG, err := toJTS(g)
		if err != nil {
			return PreparedGeometry{}, err
		}
		return PreparedGeometry{
			geom:   g,
			prep:   jts.GeomPrep_PreparedGeometryFactory_Prepare(jtsG),
			relate: jts.OperationRelateng_RelateNG_Prepare(jtsG),
		}, nil
	})
}

func (p PreparedGeometry) eval(g Geometry, pred func(*jts.Geom_Geometry) bool) (bool, error) {
	return catch(func() (bool, error) {
		jtsG, err := toJTS(g)
		if err != nil {
			return false, err
		}
		return pred(jtsG), nil
	})
}

// Intersects reports whether the prepared geometry intersects g.
func (p PreparedGeometry) Intersects(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Intersects)
}

// Contains reports whether the prepared geometry contains g.
func (p PreparedGeometry) Contains(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Contains)
}

// ContainsProperly reports whether the prepared geometry properly contains g.
// A geometry properly contains another if it contains it and the other
// geometry has no points on the boundary of the prepared geometry.
func (p PreparedGeometry) ContainsProperly(g Geometry) (bool, error) {
	return p.eval(g, p.prep.ContainsProperly)
}

// CoveredBy reports whether the prepared geometry is covered by g.
func (p PreparedGeometry) CoveredBy(g Geometry) (bool, error) {
	return p.eval(g, p.prep.CoveredBy)
}

// Covers reports whether the prepared geometry covers g.
func (p PreparedGeometry) Covers(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Covers)
}

// Crosses reports whether the prepared geometry crosses g, as defined by [Crosses].
func (p PreparedGeometry) Crosses(g Geometry) (bool, error) {
	return p.eval(g, func(jtsG *jts.Geom_Geometry) bool {
		return p.relate.EvaluatePredicate(jtsG, jts.OperationRelateng_RelatePredicate_Crosses())
	})
}

// Disjoint reports whether the prepared geometry is disjoint from g.
func (p PreparedGeometry) Disjoint(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Disjoint)
}

// Overlaps reports whether the prepared geometry overlaps g.
func (p PreparedGeometry) Overlaps(g Geometry) (bool, error) {
	return p.eval(g, func(jtsG *jts.Geom_Geometry) bool {
		return p.relate.EvaluatePredicate(jtsG, jts.OperationRelateng_RelatePredicate_Overlaps())
	})
}

// Touches reports whether the prepared geometry touches g.
func (p PreparedGeometry) Touches(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Touches)
}

// Within reports whether the prepared geometry is within g.
func (p PreparedGeometry) Within(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Within)
}

// Relate calculates the DE-9IM matrix between the prepared geometry and g. The
// result is the same as [Relate] with the prepared geometry as its first
// argument.
func (p PreparedGeometry) Relate(g Geometry) (string, error) {
	if p.geom.IsEmpty() || g.IsEmpty() {
		return relateWithEmptyInput(p.geom, g), nil
	}
	return catch(func() (string, error) {
		jtsG, err := toJTS(g)
		if err != nil {
			return "", err
		}
		result := p.relate.Evaluate(jtsG).String()
		return result, validateIntersectionMatrix(result)
	})
}
