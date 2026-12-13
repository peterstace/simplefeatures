package geom_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
)

// Parsing a GeometryCollection nested too deeply must return an error rather
// than recursing until the stack overflows (which cannot be recovered from).
func TestUnmarshalDeeplyNestedGeometryCollectionReturnsError(t *testing.T) {
	const depth = 1001 // one more than the maximum permitted nesting depth

	wkt := strings.Repeat("GEOMETRYCOLLECTION(", depth) +
		"GEOMETRYCOLLECTION EMPTY" +
		strings.Repeat(")", depth)

	wkb := append(
		bytes.Repeat([]byte{0x01, 0x07, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00}, depth),
		0x01, 0x07, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	)

	twkb := append(
		bytes.Repeat([]byte{0x07, 0x00, 0x01}, depth),
		0x07, 0x00, 0x00,
	)

	for _, tt := range []struct {
		name  string
		parse func() error
	}{
		{"WKT", func() error {
			_, err := geom.UnmarshalWKT(wkt, geom.NoValidate{})
			return err
		}},
		{"WKB", func() error {
			_, err := geom.UnmarshalWKB(wkb, geom.NoValidate{})
			return err
		}},
		{"TWKB", func() error {
			_, err := geom.UnmarshalTWKB(twkb, geom.NoValidate{})
			return err
		}},
	} {
		if err := tt.parse(); err == nil {
			t.Errorf("%s: expected error for GeometryCollection nesting depth %d, got nil", tt.name, depth)
		}
	}
}
