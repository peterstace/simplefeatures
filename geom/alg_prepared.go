package geom

import (
	"sync"

	"github.com/peterstace/simplefeatures/internal/jts/javaruntime"
	"github.com/peterstace/simplefeatures/internal/jts/jtsgen"
)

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
//
// It is safe for concurrent use by multiple goroutines.
type PreparedGeometry struct {
	geom   Geometry
	prep   jtsgen.GeomPrep_PreparedGeometry
	relate *preparedRelate
}

// preparedRelate is a prepared RelateNG and the mutex that guards it. Unlike
// the prepared predicates, a prepared RelateNG isn't safe for concurrent use.
type preparedRelate struct {
	// TODO: Find a way for Relate and Crosses calls on one PreparedGeometry to
	// run in parallel, which the mutex prevents. JTS writes to the prepared
	// RelateNG during evaluation: RelatePointLocator creates each entry of its
	// polyLocator array the first time that entry is needed. Two options are
	// to change the JTS source before it is translated, and to give each
	// concurrent caller its own RelateNG.
	mu sync.Mutex
	ng *jtsgen.OperationRelateng_RelateNG
}

// Prepare preprocesses a geometry for efficient repeated predicate evaluation.
func Prepare(g Geometry) (PreparedGeometry, error) {
	return catch(func() (PreparedGeometry, error) {
		jtsG := jtsFromGeom(g)
		return PreparedGeometry{
			geom:   g,
			prep:   jtsgen.GeomPrep_PreparedGeometryFactory_prepare(jtsG),
			relate: &preparedRelate{ng: jtsgen.OperationRelateng_RelateNG_prepare_Geometry(jtsG)},
		}, nil
	})
}

func (p PreparedGeometry) eval(g Geometry, pred func(*jtsgen.Geom_Geometry) bool) (bool, error) {
	return catch(func() (bool, error) {
		return pred(jtsFromGeom(g)), nil
	})
}

// Intersects reports whether the prepared geometry intersects g.
func (p PreparedGeometry) Intersects(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Intersects_Geometry)
}

// Contains reports whether the prepared geometry contains g.
func (p PreparedGeometry) Contains(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Contains_Geometry)
}

// ContainsProperly reports whether the prepared geometry properly contains g.
// A geometry properly contains another if it contains it and the other
// geometry has no points on the boundary of the prepared geometry.
func (p PreparedGeometry) ContainsProperly(g Geometry) (bool, error) {
	return p.eval(g, p.prep.ContainsProperly_Geometry)
}

// CoveredBy reports whether the prepared geometry is covered by g.
func (p PreparedGeometry) CoveredBy(g Geometry) (bool, error) {
	return p.eval(g, p.prep.CoveredBy_Geometry)
}

// Covers reports whether the prepared geometry covers g.
func (p PreparedGeometry) Covers(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Covers_Geometry)
}

// Crosses reports whether the prepared geometry crosses g, as defined by [Crosses].
//
// Concurrent calls to Crosses and [PreparedGeometry.Relate] on the same
// prepared geometry run one at a time.
func (p PreparedGeometry) Crosses(g Geometry) (bool, error) {
	pattern, ok := crossesPattern(p.geom, g)
	if !ok {
		return false, nil
	}
	return p.eval(g, func(jtsG *jtsgen.Geom_Geometry) bool {
		p.relate.mu.Lock()
		defer p.relate.mu.Unlock()
		return p.relate.ng.Evaluate_Geometry_String(jtsG, javaruntime.FromGo(pattern))
	})
}

// Disjoint reports whether the prepared geometry is disjoint from g.
func (p PreparedGeometry) Disjoint(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Disjoint_Geometry)
}

// Overlaps reports whether the prepared geometry overlaps g.
func (p PreparedGeometry) Overlaps(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Overlaps_Geometry)
}

// Touches reports whether the prepared geometry touches g.
func (p PreparedGeometry) Touches(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Touches_Geometry)
}

// Within reports whether the prepared geometry is within g.
func (p PreparedGeometry) Within(g Geometry) (bool, error) {
	return p.eval(g, p.prep.Within_Geometry)
}

// Relate calculates the DE-9IM matrix between the prepared geometry and g. The
// result is the same as [Relate] with the prepared geometry as its first
// argument.
//
// Concurrent calls to Relate and [PreparedGeometry.Crosses] on the same
// prepared geometry run one at a time.
func (p PreparedGeometry) Relate(g Geometry) (string, error) {
	if p.geom.IsEmpty() || g.IsEmpty() {
		return relateWithEmptyInput(p.geom, g), nil
	}
	return catch(func() (string, error) {
		jtsG := jtsFromGeom(g)
		p.relate.mu.Lock()
		defer p.relate.mu.Unlock()
		result := p.relate.ng.Evaluate_Geometry(jtsG).ToString().Go()
		return result, validateIntersectionMatrix(result)
	})
}
