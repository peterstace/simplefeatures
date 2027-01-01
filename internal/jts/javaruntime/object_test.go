package javaruntime_test

import (
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/jts/javaruntime"
)

// Coordinate's hashCode gives (x, y) and (-x, -y) the same hash, so points
// centred on the origin collide in a HashMap. HashMap orders colliding keys by
// their identity hash codes.
func TestOverlayDoesNotUseSideHashTable(t *testing.T) {
	var xys []float64
	for x := -12; x <= 12; x++ {
		for y := -12; y <= 12; y++ {
			xys = append(xys, float64(x), float64(y))
		}
	}
	mp := geom.NewMultiPointXY(xys...).AsGeometry()

	before := javaruntime.SideHashCount()
	if _, err := geom.Union(mp, mp); err != nil {
		t.Fatal(err)
	}
	if added := javaruntime.SideHashCount() - before; added != 0 {
		t.Errorf("side hash table grew by %d, want 0", added)
	}
}
