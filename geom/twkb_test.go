package geom_test

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

// TWKBTestCases is outside a single test function to allow multiple
// test functions to use it, and is exported to potentially allow
// automated testing from external test frameworks.
var TWKBTestCases = []struct {
	description           string
	twkbHex, wkt, postGIS string
	hasZ, hasM            bool
	precXY, precZ, precM  int
	hasSize               bool
	hasBBox               bool
	// requestSize and requestBBox pass the corresponding writer option even
	// though the encoded bytes do not carry that header, because the geometry
	// is empty and a header would describe data that isn't there.
	requestSize, requestBBox bool
	listedBBox               [2]string
	hasIDList                bool
	listedIDs                []int64
	closeRings               bool
	skipDecode, skipEncode   bool
}{
	// Several test cases adapted from https://github.com/TWKB/twkb.js/blob/master/test/twkb.spec.js
	{
		description: "point lacking data",
		twkbHex:     "0110",
		wkt:         "POINT EMPTY",
	},
	{
		description: "point",
		twkbHex:     "01000204",
		wkt:         "POINT(1 2)",
	},
	{
		description: "point z",
		twkbHex:     "010801020406",
		wkt:         "POINT Z (1 2 3)",
		hasZ:        true,
	},
	{
		description: "point m",
		twkbHex:     "010802020408",
		wkt:         "POINT M (1 2 4)",
		hasM:        true,
	},
	{
		description: "point zm",
		twkbHex:     "01080302040608",
		wkt:         "POINT ZM (1 2 3 4)",
		hasZ:        true,
		hasM:        true,
	},
	{
		description: "point with prec xy -1",
		twkbHex:     "11000204",
		wkt:         "POINT(10 20)",
		precXY:      -1,
	},
	{
		description: "point with prec xy 1",
		twkbHex:     "21000204",
		wkt:         "POINT(0.1 0.2)",
		precXY:      1,
	},
	{
		description: "point with prec xy -2",
		twkbHex:     "31000204",
		wkt:         "POINT(100 200)",
		precXY:      -2,
	},
	{
		description: "point with default prec but larger numbers",
		twkbHex:     "0100c8019003",
		wkt:         "POINT(100 200)",
		precXY:      0,
	},
	{
		description: "point with prec 7",
		twkbHex:     "e100cfddf89107b0a5e9d702",
		wkt:         "POINT (-95.8338920 36.0524120)",
		precXY:      7,
	},
	{
		description: "point with prec 7 requiring encoding (requires rounding)",
		twkbHex:     "e100cfddf89107b0a5e9d702",
		wkt:         "POINT (-95.83389199999999 36.052412)",
		precXY:      7,
		skipDecode:  true,
	},
	{
		description: "point with prec xy 2",
		twkbHex:     "41000204",
		wkt:         "POINT(0.01 0.02)",
		precXY:      2,
	},
	{
		description: "line string lacking data ",
		twkbHex:     "0210",
		wkt:         "LINESTRING EMPTY",
	},
	{
		description: "line string no points",
		twkbHex:     "020000",
		wkt:         "LINESTRING EMPTY",
		skipEncode:  true,
	},
	{
		description: "line string",
		twkbHex:     "02000202020808",
		wkt:         "LINESTRING(1 1,5 5)",
	},
	{
		description: "line string z",
		twkbHex:     "02080102020202080808",
		wkt:         "LINESTRING Z(1 1 1,5 5 5)",
		hasZ:        true,
	},
	{
		description: "line string z with prec xy -1 & prec z 1",
		twkbHex:     "12080502020202080808",
		wkt:         "LINESTRING Z(10 10 0.1,50 50 0.5)",
		hasZ:        true,
		precXY:      -1,
		precZ:       1,
	},
	{
		description: "line string z with prec xy 1 & prec z 2",
		twkbHex:     "22080902020202080808",
		wkt:         "LINESTRING Z(0.1 0.1 0.01,0.5 0.5 0.05)",
		hasZ:        true,
		precXY:      1,
		precZ:       2,
	},
	{
		description: "line string m with prec xy 2 & prec m 3",
		twkbHex:     "42086202020202080808",
		wkt:         "LINESTRING M(0.01 0.01 0.001,0.05 0.05 0.005)",
		hasM:        true,
		precXY:      2,
		precM:       3,
	},
	{
		description: "polygon lacking data",
		twkbHex:     "0310",
		wkt:         "POLYGON EMPTY",
	},
	{
		description: "polygon z lacking data",
		twkbHex:     "031801",
		wkt:         "POLYGON Z EMPTY",
	},
	{
		description: "polygon no rings",
		twkbHex:     "030000",
		wkt:         "POLYGON EMPTY",
		skipEncode:  true,
	},
	{
		description: "polygon z no rings",
		twkbHex:     "03080100",
		wkt:         "POLYGON Z EMPTY",
		skipEncode:  true,
	},
	{
		description: "polygon unclosed rings",
		twkbHex:     "030002040000060000060500040203000202000001",
		wkt:         "POLYGON((0 0,3 0,3 3,0 3,0 0),(1 1,1 2,2 2,2 1,1 1))",
	},
	{
		description: "polygon closed rings",
		twkbHex:     "03000205000006000006050000050502020002020000010100",
		wkt:         "POLYGON((0 0,3 0,3 3,0 3,0 0),(1 1,1 2,2 2,2 1,1 1))",
		closeRings:  true,
	},
	{
		description: "polygon unclosed rings with size & bbox",
		twkbHex:     "0303170006000602040000060000060500040203000202000001",
		wkt:         "POLYGON((0 0,3 0,3 3,0 3,0 0),(1 1,1 2,2 2,2 1,1 1))",
		hasSize:     true,
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(0 0)", "POINT(3 3)"},
	},
	{
		description: "polygon closed rings with size & bbox",
		twkbHex:     "03031b000600060205000006000006050000050502020002020000010100",
		wkt:         "POLYGON((0 0,3 0,3 3,0 3,0 0),(1 1,1 2,2 2,2 1,1 1))",
		hasSize:     true,
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(0 0)", "POINT(3 3)"},
		closeRings:  true,
	},
	{
		description: "multipoint lacking data",
		twkbHex:     "0410",
		wkt:         "MULTIPOINT EMPTY",
	},
	{
		description: "multipoint m lacking data",
		twkbHex:     "041802",
		wkt:         "MULTIPOINT M EMPTY",
	},
	{
		description: "multipoint no contents",
		twkbHex:     "040000",
		wkt:         "MULTIPOINT EMPTY",
		skipEncode:  true,
	},
	{
		description: "multipoint z no contents",
		twkbHex:     "04080100",
		wkt:         "MULTIPOINT Z EMPTY",
		skipEncode:  true,
	},
	{
		description: "multipoint with bbox",
		twkbHex:     "04010408060803040604040404",
		wkt:         "MULTIPOINT(2 3,4 5,6 7)",
		postGIS:     "ARRAY ['POINT(2 3)'::geometry, 'POINT(4 5)'::geometry, 'POINT(6 7)'::geometry]",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(2 3)", "POINT(6 7)"},
	},
	{
		description: "multipoint z with bbox",
		twkbHex:     "040901040a030a0008020406080a0907",
		wkt:         "MULTIPOINT Z(2 3 4,7 -2 0)",
		hasZ:        true,
		postGIS:     "ARRAY ['POINT Z (2 3 4)'::geometry, 'POINT Z (7 -2 0)'::geometry]",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT Z (2 -2 0)", "POINT Z (7 3 4)"},
	},
	{
		description: "multipoint m with bbox",
		twkbHex:     "040902040a030a0008020406080a0907",
		wkt:         "MULTIPOINT M(2 3 4,7 -2 0)",
		hasM:        true,
		postGIS:     "ARRAY ['POINT M (2 3 4)'::geometry, 'POINT M (7 -2 0)'::geometry]",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT M (2 -2 0)", "POINT M (7 3 4)"},
	},
	{
		description: "multipoint z m with bbox",
		twkbHex:     "040903040a030a00080208020406080a0a090707",
		wkt:         "MULTIPOINT ZM(2 3 4 5,7 -2 0 1)",
		hasZ:        true,
		hasM:        true,
		postGIS:     "ARRAY ['POINT ZM (2 3 4 5)'::geometry, 'POINT ZM (7 -2 0 1)'::geometry]",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT ZM (2 -2 0 1)", "POINT ZM (7 3 4 5)"},
	},
	{
		description: "multipoint z m with prec xy -1 & prec z 2 & prec m 3 & bbox",
		twkbHex:     "14096b040a030a00080208020406080a0a090707",
		wkt:         "MULTIPOINT ZM(20 30 0.04 0.005,70 -20 0 0.001)",
		hasZ:        true,
		hasM:        true,
		precXY:      -1,
		precZ:       2,
		precM:       3,
		postGIS:     "ARRAY ['POINT ZM (20 30 0.04 0.005)'::geometry, 'POINT ZM (70 -20 0 0.001)'::geometry]",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT ZM (20 -20 0 0.001)", "POINT ZM (70 30 0.04 0.005)"},
	},
	{
		description: "multipoint with size & bbox & ids",
		twkbHex:     "04070b0004020402000200020404",
		wkt:         "MULTIPOINT(0 1,2 3)",
		postGIS:     "ARRAY ['POINT(0 1)'::geometry, 'POINT(2 3)'::geometry]",
		hasSize:     true,
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(0 1)", "POINT(2 3)"},
		hasIDList:   true,
		listedIDs:   []int64{0, 1},
	},
	{
		description: "multilinestring lacking data",
		twkbHex:     "0510",
		wkt:         "MULTILINESTRING EMPTY",
	},
	{
		description: "multilinestring zm lacking data",
		twkbHex:     "051803",
		wkt:         "MULTILINESTRING ZM EMPTY",
	},
	{
		description: "multilinestring no contents",
		twkbHex:     "050000",
		wkt:         "MULTILINESTRING EMPTY",
		skipEncode:  true,
	},
	{
		description: "multilinestring z no contents",
		twkbHex:     "05080100",
		wkt:         "MULTILINESTRING Z EMPTY",
		skipEncode:  true,
	},
	{
		description: "multilinestring",
		twkbHex:     "050002020000020203020202020202",
		wkt:         "MULTILINESTRING((0 0,1 1),(2 2,3 3,4 4))",
	},
	{
		description: "multilinestring with line string lacking data",
		twkbHex:     "05000100",
		wkt:         "MULTILINESTRING(EMPTY)",
	},
	{
		description: "multilinestring with two line strings lacking data",
		twkbHex:     "0500020000",
		wkt:         "MULTILINESTRING(EMPTY,EMPTY)",
	},
	{
		description: "multilinestring z with line string lacking data",
		twkbHex:     "0508010100",
		wkt:         "MULTILINESTRING Z (EMPTY)",
		hasZ:        true,
	},
	{
		description: "multilinestring with empty and nonempty line strings",
		twkbHex:     "050002000202040404",
		wkt:         "MULTILINESTRING(EMPTY,(1 2,3 4))",
	},
	{
		description: "multilinestring with line string lacking data and bbox",
		twkbHex:     "05000100",
		wkt:         "MULTILINESTRING(EMPTY)",
		requestBBox: true,
	},
	{
		description: "multilinestring with line string lacking data and size",
		twkbHex:     "0502020100",
		wkt:         "MULTILINESTRING(EMPTY)",
		hasSize:     true,
	},
	{
		description: "multilinestring z with line string lacking data and bbox",
		twkbHex:     "0508010100",
		wkt:         "MULTILINESTRING Z (EMPTY)",
		hasZ:        true,
		requestBBox: true,
	},
	{
		description: "multilinestring with empty and nonempty line strings and bbox",
		twkbHex:     "05010208020802000202020808",
		wkt:         "MULTILINESTRING(EMPTY,(1 1,5 5))",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(1 1)", "POINT(5 5)"},
	},
	{
		description: "multipolygon lacking data",
		twkbHex:     "0610",
		wkt:         "MULTIPOLYGON EMPTY",
	},
	{
		description: "multipolygon z lacking data",
		twkbHex:     "061801",
		wkt:         "MULTIPOLYGON Z EMPTY",
	},
	{
		description: "multipolygon no contents",
		twkbHex:     "060000",
		wkt:         "MULTIPOLYGON EMPTY",
		skipEncode:  true,
	},
	{
		description: "multipolygon z no contents",
		twkbHex:     "06080100",
		wkt:         "MULTIPOLYGON Z EMPTY",
		skipEncode:  true,
	},
	{
		description: "multipolygon with polygon lacking data",
		twkbHex:     "06000100",
		wkt:         "MULTIPOLYGON(EMPTY)",
	},
	{
		description: "multipolygon with two polygons lacking data",
		twkbHex:     "0600020000",
		wkt:         "MULTIPOLYGON(EMPTY,EMPTY)",
	},
	{
		description: "multipolygon with polygon lacking data and bbox",
		twkbHex:     "06000100",
		wkt:         "MULTIPOLYGON(EMPTY)",
		requestBBox: true,
	},
	{
		description: "multipolygon unclosed rings with various contents",
		twkbHex:     "0600020001040000060000060500",
		wkt:         "MULTIPOLYGON(EMPTY,((0 0,3 0,3 3,0 3,0 0)))",
	},
	{
		description: "multipolygon z unclosed rings with various contents",
		twkbHex:     "06080102000104000002060000000600050000",
		wkt:         "MULTIPOLYGON Z (EMPTY,((0 0 1,3 0 1,3 3 1,0 3 1,0 0 1)))",
	},
	{
		description: "multipolygon unclosed rings",
		twkbHex:     "0600020104000006000006050001040802000202000001",
		wkt:         "MULTIPOLYGON(((0 0,3 0,3 3,0 3,0 0)),((4 4,4 5,5 5,5 4,4 4)))",
	},
	{
		description: "multipolygon closed rings",
		twkbHex:     "060002010500000600000605000005010508080002020000010100",
		wkt:         "MULTIPOLYGON(((0 0,3 0,3 3,0 3,0 0)),((4 4,4 5,5 5,5 4,4 4)))",
		closeRings:  true,
	},
	{
		description: "geometry collection lacking data",
		twkbHex:     "0710",
		wkt:         "GEOMETRYCOLLECTION EMPTY",
	},
	{
		description: "geometry collection z lacking data",
		twkbHex:     "071801",
		wkt:         "GEOMETRYCOLLECTION Z EMPTY",
	},
	{
		description: "geometry collection z with polygon z lacking data",
		twkbHex:     "07080102031801010801020406",
		wkt:         "GEOMETRYCOLLECTION Z (POLYGON Z EMPTY,POINT Z (1 2 3))",
	},
	{
		description: "geometry collection no contents",
		twkbHex:     "070000",
		wkt:         "GEOMETRYCOLLECTION EMPTY",
		skipEncode:  true,
	},
	{
		description: "geometry collection z no contents",
		twkbHex:     "07080100",
		wkt:         "GEOMETRYCOLLECTION Z EMPTY",
		skipEncode:  true,
	},
	{
		description: "geometry collection z with multipoint z no contents",
		twkbHex:     "0708010204080100010801020406",
		wkt:         "GEOMETRYCOLLECTION Z (MULTIPOINT Z EMPTY,POINT Z (1 2 3))",
		skipEncode:  true,
	},
	{
		description: "geometry collection without extended dimensions holding a point z",
		twkbHex:     "070001010801020406",
		wkt:         "GEOMETRYCOLLECTION Z (POINT Z (1 2 3))",
		skipEncode:  true,
	},
	{
		description: "geometry collection with point and empty",
		twkbHex:     "070002010000020310",
		wkt:         "GEOMETRYCOLLECTION(POINT(0 1),POLYGON EMPTY)",
	},
	{
		description: "geometry collection with point lacking data",
		twkbHex:     "0700010110",
		wkt:         "GEOMETRYCOLLECTION(POINT EMPTY)",
	},
	{
		description: "geometry collection with polygon lacking data",
		twkbHex:     "0700010310",
		wkt:         "GEOMETRYCOLLECTION(POLYGON EMPTY)",
	},
	{
		description: "geometry collection with point and line string lacking data",
		twkbHex:     "07000201100210",
		wkt:         "GEOMETRYCOLLECTION(POINT EMPTY,LINESTRING EMPTY)",
	},
	{
		description: "geometry collection with point lacking data and bbox",
		twkbHex:     "0700010110",
		wkt:         "GEOMETRYCOLLECTION(POINT EMPTY)",
		requestBBox: true,
	},
	{
		description: "geometry collection with two points lacking data and size",
		twkbHex:     "0702050201100110",
		wkt:         "GEOMETRYCOLLECTION(POINT EMPTY,POINT EMPTY)",
		hasSize:     true,
	},
	{
		description: "geometry collection with empty and nonempty points and size",
		twkbHex:     "0702080201100102020204",
		wkt:         "GEOMETRYCOLLECTION(POINT EMPTY,POINT(1 2))",
		hasSize:     true,
	},
	{
		description: "geometry collection with empty and nonempty points and bbox",
		twkbHex:     "07010200040002011001000204",
		wkt:         "GEOMETRYCOLLECTION(POINT EMPTY,POINT(1 2))",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(1 2)", "POINT(1 2)"},
	},
	{
		description: "nested geometry collection with point lacking data and size",
		twkbHex:     "07020701070203010110",
		wkt:         "GEOMETRYCOLLECTION(GEOMETRYCOLLECTION(POINT EMPTY))",
		hasSize:     true,
	},
	{
		description: "point lacking data with bbox and size requested",
		twkbHex:     "0110",
		wkt:         "POINT EMPTY",
		requestBBox: true,
		requestSize: true,
	},
	{
		description: "multipoint lacking data with bbox requested",
		twkbHex:     "0410",
		wkt:         "MULTIPOINT EMPTY",
		requestBBox: true,
	},
	{
		description: "geometry collection",
		twkbHex:     "07000201000002020002080a0404",
		wkt:         "GEOMETRYCOLLECTION(POINT(0 1),LINESTRING(4 5,6 7))",
	},
	{
		description: "geometry collection with ids",
		twkbHex:     "070402000201000002020002080a0404",
		wkt:         "GEOMETRYCOLLECTION(POINT(0 1),LINESTRING(4 5,6 7))",
		postGIS:     "ARRAY ['POINT(0 1)'::geometry, 'LINESTRING(4 5,6 7)'::geometry]",
		hasIDList:   true,
		listedIDs:   []int64{0, 1},
	},
	{
		description: "geometry collection with bbox",
		twkbHex:     "0701010003000101000103",
		wkt:         "GEOMETRYCOLLECTION(POINT(-1 -2))",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(-1 -2)", "POINT(-1 -2)"},
	},
	{
		description: "geometry collection with bbox widened on both sides by a later child",
		twkbHex:     "0701001400140201000a0a02000200001414",
		wkt:         "GEOMETRYCOLLECTION(POINT(5 5),LINESTRING(0 0,10 10))",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(0 0)", "POINT(10 10)"},
	},
	{
		description: "nested geometry collection with bbox",
		twkbHex:     "07010004000402010002020700020100000001000404",
		wkt:         "GEOMETRYCOLLECTION(POINT(1 1),GEOMETRYCOLLECTION(POINT(0 0),POINT(2 2)))",
		hasBBox:     true,
		listedBBox:  [2]string{"POINT(0 0)", "POINT(2 2)"},
	},
}

func TestTWKBUnmarshalMarshalValid(t *testing.T) {
	for _, tc := range TWKBTestCases {
		t.Run(tc.description, func(t *testing.T) {
			twkb, err := hex.DecodeString(tc.twkbHex)
			hard.NoErr(t, err)
			t.Logf("TWKB (hex): %v", tc.twkbHex)

			t.Run("decode", func(t *testing.T) {
				if tc.skipDecode {
					t.SkipNow()
				}

				t.Run("geometry", func(t *testing.T) {
					g, err := geom.UnmarshalTWKB(twkb)
					hard.NoErr(t, err)
					hard.ExactEqualsWKT(t, g, tc.wkt)
				})

				t.Run("envelope", func(t *testing.T) {
					gotExtEnv, ok, err := geom.UnmarshalTWKBEnvelope(twkb)
					hard.NoErr(t, err)
					hard.Eq(t, ok, tc.hasBBox)
					if ok {
						wantC1, ok := test.FromWKT(t, tc.listedBBox[0]).MustAsPoint().Coordinates()
						hard.True(t, ok)
						wantC2, ok := test.FromWKT(t, tc.listedBBox[1]).MustAsPoint().Coordinates()
						hard.True(t, ok)

						wantC1.X, wantC2.X = minMax(wantC1.X, wantC2.X)
						wantC1.Y, wantC2.Y = minMax(wantC1.Y, wantC2.Y)
						wantC1.Z, wantC2.Z = minMax(wantC1.Z, wantC2.Z)
						wantC1.M, wantC2.M = minMax(wantC1.M, wantC2.M)

						gotXY1, gotXY2, ok := gotExtEnv.XYEnvelope.MinMaxXYs()
						hard.True(t, ok)

						ct := wantC1.Type
						hard.Eq(t, ct, wantC2.Type)
						minZ, maxZ, hasZ := gotExtEnv.ZRange.MinMax()
						minM, maxM, hasM := gotExtEnv.MRange.MinMax()
						hard.Eq(t, hasZ, ct.Is3D())
						hard.Eq(t, hasM, ct.IsMeasured())

						hard.Eq(t, gotXY1, wantC1.XY)
						hard.Eq(t, gotXY2, wantC2.XY)

						if ct.Is3D() {
							hard.Eq(t, minZ, wantC1.Z)
							hard.Eq(t, maxZ, wantC2.Z)
						}
						if ct.IsMeasured() {
							hard.Eq(t, minM, wantC1.M)
							hard.Eq(t, maxM, wantC2.M)
						}
					}
				})

				t.Run("id list", func(t *testing.T) {
					got, has, err := geom.UnmarshalTWKBIDList(twkb)
					hard.NoErr(t, err)
					hard.Eq(t, has, tc.hasIDList)
					hard.DeepEqual(t, got, tc.listedIDs)
				})

				t.Run("size", func(t *testing.T) {
					for _, extra := range []int{0, 13} {
						t.Run(fmt.Sprintf("append_%d", extra), func(t *testing.T) {
							buf := make([]byte, len(twkb)+extra)
							copy(buf, twkb)
							got, ok, err := geom.UnmarshalTWKBSize(buf)
							hard.NoErr(t, err)
							hard.Eq(t, ok, tc.hasSize)
							if tc.hasSize {
								hard.Eq(t, got, len(twkb))
							}
						})
					}
				})
			})

			t.Run("encode", func(t *testing.T) {
				if tc.skipEncode {
					t.SkipNow()
				}

				// Encode the WKT's geometry as TWKB and check its bytes match the expected TWKB bytes.
				g := test.FromWKT(t, tc.wkt)
				opts := []geom.TWKBWriterOption{}
				if tc.hasZ {
					opts = append(opts, geom.TWKBPrecisionZ(tc.precZ))
				}
				if tc.hasM {
					opts = append(opts, geom.TWKBPrecisionM(tc.precM))
				}
				if tc.hasSize || tc.requestSize {
					opts = append(opts, geom.TWKBSizeHeader())
				}
				if tc.hasBBox || tc.requestBBox {
					opts = append(opts, geom.TWKBBoundingBoxHeader())
				}
				if tc.closeRings {
					opts = append(opts, geom.TWKBCloseRings())
				}
				if len(tc.listedIDs) > 0 {
					opts = append(opts, geom.TWKBIDList(tc.listedIDs))
				}
				marshaled, err := geom.MarshalTWKB(g, tc.precXY, opts...)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !bytes.Equal(twkb, marshaled) {
					t.Errorf("MarshalTWKB %x result differs from expected TWKB %x", marshaled, twkb)
				}
			})
		})
	}
}

// TestWriteTWKBSQLFile exists to allow testing of TWKB test cases
// against a PostGIS-enabled database.
//
// Note: some PostGIS implementations do not support all features,
// in particular some will always close polygon rings by duplicating
// the first point as the final point. So some test cases listed
// in this file may not agree with all PostGIS implementations.
func TestWriteTWKBSQLFile(t *testing.T) {
	t.Skip("this test was only used during initial development")
	sql := ""
	for _, tc := range TWKBTestCases {
		sql += "/* " + tc.description + " */\n"

		if !tc.skipDecode {
			sql += fmt.Sprintf("select ST_AsText(ST_GeomFromTWKB(E'\\\\x%s'));\n", tc.twkbHex)
		}

		if !tc.skipEncode {
			switch {
			case tc.hasIDList:
				ids := "ARRAY ["
				for _, id := range tc.listedIDs {
					ids += fmt.Sprintf("%d, ", id)
				}
				ids = ids[:len(ids)-2] + "]" // Remove trailing comma.

				sql += fmt.Sprintf("select ST_AsTWKB(%s, %s, %d, %d, %d, %v, %v);\n",
					tc.postGIS, ids, tc.precXY, tc.precZ, tc.precM, tc.hasSize, tc.hasBBox)
			case tc.precXY != 0 || tc.precZ != 0 || tc.precM != 0 || tc.hasSize || tc.hasBBox:
				sql += fmt.Sprintf("select ST_AsTWKB('%s'::geometry, %d, %d, %d, %v, %v);\n",
					tc.wkt, tc.precXY, tc.precZ, tc.precM, tc.hasSize, tc.hasBBox)
			default:
				sql += fmt.Sprintf("select ST_AsTWKB('%s'::geometry);\n", tc.wkt)
			}
		}
		sql += "\n\n"
	}

	err := os.WriteFile("../twkb_sql.txt", []byte(sql), 0o600)
	hard.NoErr(t, err)
}

func TestZigZagInt(t *testing.T) {
	for _, tc := range []struct {
		n int64
		z uint64
	}{
		{0, 0},
		{-1, 1},
		{1, 2},
		{-2, 3},
		{2, 4},
		{-3, 5},
		{3, 6},
		{-4, 7},
		{4, 8},
		{-128, 255},
		{128, 256},
		{-32768, 65535},
		{32768, 65536},
	} {
		t.Run(strconv.Itoa(int(tc.n)), func(t *testing.T) {
			t.Logf("ZigZag encode int64: %v", tc.n)
			z := geom.EncodeZigZagInt64(tc.n)
			if tc.z != z {
				t.Fatalf("expected: %v, got: %v", tc.z, z)
			}
			t.Logf("ZigZag decode int64: %v", tc.z)
			n := geom.DecodeZigZagInt64(tc.z)
			if tc.n != n {
				t.Fatalf("expected: %v, got: %v", tc.n, n)
			}
		})
	}
}

func TestMarshalTWKBDefaultZMPrecision(t *testing.T) {
	for _, tc := range []struct {
		description string
		wkt         string
		precXY      int
		opts        []geom.TWKBWriterOption
		wantHex     string
		wantErr     bool
	}{
		{
			description: "point z with negative prec xy",
			wkt:         "POINT Z (10 20 3)",
			precXY:      -1,
			wantHex:     "110801020406",
		},
		{
			description: "point z with negative prec xy and explicit prec z",
			wkt:         "POINT Z (10 20 3)",
			precXY:      -1,
			opts:        []geom.TWKBWriterOption{geom.TWKBPrecisionZ(2)},
			wantHex:     "1108090204d804",
		},
		{
			description: "point m with negative prec xy",
			wkt:         "POINT M (10 20 3)",
			precXY:      -1,
			wantHex:     "110802020406",
		},
		{
			description: "point zm with negative prec xy",
			wkt:         "POINT ZM (10 20 3 4)",
			precXY:      -8,
			wantHex:     "f1080300000608",
		},
		{
			description: "point z with prec xy 2 defaults prec z to 2",
			wkt:         "POINT Z (1 2 3)",
			precXY:      2,
			wantHex:     "410809c8019003d804",
		},
		{
			description: "linestring z empty with negative prec xy",
			wkt:         "LINESTRING Z EMPTY",
			precXY:      -1,
			wantHex:     "121801",
		},
		{
			description: "explicit negative prec z is still rejected",
			wkt:         "POINT Z (10 20 3)",
			precXY:      -1,
			opts:        []geom.TWKBWriterOption{geom.TWKBPrecisionZ(-1)},
			wantErr:     true,
		},
		{
			description: "explicit negative prec m is still rejected",
			wkt:         "POINT M (10 20 3)",
			precXY:      -1,
			opts:        []geom.TWKBWriterOption{geom.TWKBPrecisionM(-1)},
			wantErr:     true,
		},
		{
			description: "out of range prec z is rejected for a geometry without z",
			wkt:         "POINT (1 2)",
			precXY:      0,
			opts:        []geom.TWKBWriterOption{geom.TWKBPrecisionZ(99)},
			wantErr:     true,
		},
		{
			description: "out of range prec m is rejected for a geometry without m",
			wkt:         "POINT Z (1 2 3)",
			precXY:      0,
			opts:        []geom.TWKBWriterOption{geom.TWKBPrecisionM(-1)},
			wantErr:     true,
		},
		{
			description: "out of range prec z is rejected for an empty geometry without z",
			wkt:         "LINESTRING EMPTY",
			precXY:      0,
			opts:        []geom.TWKBWriterOption{geom.TWKBPrecisionZ(8)},
			wantErr:     true,
		},
		{
			description: "in range prec z and m are left out for a geometry without z or m",
			wkt:         "POINT (1 2)",
			precXY:      0,
			opts:        []geom.TWKBWriterOption{geom.TWKBPrecisionZ(7), geom.TWKBPrecisionM(7)},
			wantHex:     "01000204",
		},
	} {
		t.Run(tc.description, func(t *testing.T) {
			g := test.FromWKT(t, tc.wkt)
			got, err := geom.MarshalTWKB(g, tc.precXY, tc.opts...)
			if tc.wantErr {
				hard.Err(t, err)
				return
			}
			hard.NoErr(t, err)
			hard.Eq(t, hex.EncodeToString(got), tc.wantHex)
		})
	}
}

func TestMarshalTWKBEmptyKeepsZM(t *testing.T) {
	for _, tc := range []struct {
		wkt     string
		wantHex string
	}{
		{"POINT Z EMPTY", "0118" + "01"},
		{"POINT M EMPTY", "0118" + "02"},
		{"POINT ZM EMPTY", "0118" + "03"},
		{"LINESTRING Z EMPTY", "0218" + "01"},
		{"POLYGON Z EMPTY", "0318" + "01"},
		{"MULTIPOINT M EMPTY", "0418" + "02"},
		{"MULTILINESTRING ZM EMPTY", "0518" + "03"},
		{"MULTIPOLYGON Z EMPTY", "0618" + "01"},
		{"GEOMETRYCOLLECTION Z EMPTY", "0718" + "01"},
		{"GEOMETRYCOLLECTION Z (POLYGON Z EMPTY,POINT Z (1 2 3))", "07080102031801010801020406"},
		{"GEOMETRYCOLLECTION M (POINT M EMPTY,POINT M (1 2 3))", "07080202011802010802020406"},
	} {
		t.Run(tc.wkt, func(t *testing.T) {
			g := test.FromWKT(t, tc.wkt)
			got, err := geom.MarshalTWKB(g, 0)
			hard.NoErr(t, err)
			hard.Eq(t, hex.EncodeToString(got), tc.wantHex)

			back, err := geom.UnmarshalTWKB(got)
			hard.NoErr(t, err)
			hard.ExactEqualsWKT(t, back, tc.wkt)
		})
	}
}

// TestMarshalTWKBMultiPointEmptyMembers checks that the empty Point members of
// a MultiPoint are left out of the output. TWKB writes MultiPoint members as
// bare coordinates, so it has no way to mark one as empty. An ID list still
// takes one ID per member, and the IDs of the empty members are left out with
// them.
func TestMarshalTWKBMultiPointEmptyMembers(t *testing.T) {
	for _, tc := range []struct {
		description string
		wkt         string
		opts        []geom.TWKBWriterOption
		wantHex     string
		wantWKT     string
		wantIDs     []int64
	}{
		{
			description: "empty first member",
			wkt:         "MULTIPOINT(EMPTY,5 5)",
			wantHex:     "040001" + "0a0a",
			wantWKT:     "MULTIPOINT(5 5)",
		},
		{
			description: "empty middle member",
			wkt:         "MULTIPOINT(1 1,EMPTY,3 3)",
			wantHex:     "040002" + "0202" + "0404",
			wantWKT:     "MULTIPOINT(1 1,3 3)",
		},
		{
			description: "empty member with Z",
			wkt:         "MULTIPOINT Z (EMPTY,1 2 3)",
			wantHex:     "04080101" + "020406",
			wantWKT:     "MULTIPOINT Z (1 2 3)",
		},
		{
			description: "empty member with bbox",
			wkt:         "MULTIPOINT(EMPTY,5 5)",
			opts:        []geom.TWKBWriterOption{geom.TWKBBoundingBoxHeader()},
			wantHex:     "0401" + "0a000a00" + "01" + "0a0a",
			wantWKT:     "MULTIPOINT(5 5)",
		},
		{
			description: "empty member with size",
			wkt:         "MULTIPOINT(EMPTY,5 5)",
			opts:        []geom.TWKBWriterOption{geom.TWKBSizeHeader()},
			wantHex:     "0402" + "03" + "01" + "0a0a",
			wantWKT:     "MULTIPOINT(5 5)",
		},
		{
			description: "empty member with ids",
			wkt:         "MULTIPOINT(EMPTY,5 5)",
			opts:        []geom.TWKBWriterOption{geom.TWKBIDList([]int64{7, 8})},
			wantHex:     "0404" + "01" + "10" + "0a0a",
			wantWKT:     "MULTIPOINT(5 5)",
			wantIDs:     []int64{8},
		},
		{
			description: "empty member in collection with bbox",
			wkt:         "GEOMETRYCOLLECTION(MULTIPOINT(EMPTY,5 5))",
			opts:        []geom.TWKBWriterOption{geom.TWKBBoundingBoxHeader()},
			wantHex:     "0701" + "0a000a00" + "01" + "040001" + "0a0a",
			wantWKT:     "GEOMETRYCOLLECTION(MULTIPOINT(5 5))",
		},
	} {
		t.Run(tc.description, func(t *testing.T) {
			g := test.FromWKT(t, tc.wkt)
			got, err := geom.MarshalTWKB(g, 0, tc.opts...)
			hard.NoErr(t, err)
			hard.Eq(t, hex.EncodeToString(got), tc.wantHex)

			back, err := geom.UnmarshalTWKB(got)
			hard.NoErr(t, err)
			hard.ExactEqualsWKT(t, back, tc.wantWKT)

			ids, _, err := geom.UnmarshalTWKBIDList(got)
			hard.NoErr(t, err)
			hard.DeepEqual(t, ids, tc.wantIDs)
		})
	}

	t.Run("id list must have one id per member", func(t *testing.T) {
		g := test.FromWKT(t, "MULTIPOINT(EMPTY,5 5)")
		_, err := geom.MarshalTWKB(g, 0, geom.TWKBIDList([]int64{8}))
		hard.Err(t, err)
	})
}

func minMax(a, b float64) (float64, float64) {
	return math.Min(a, b), math.Max(a, b)
}

// TestUnmarshalTWKBHugeCount checks that TWKBs specifying an element count that
// is wildly larger than the remaining buffer are rejected with an error.
func TestUnmarshalTWKBHugeCount(t *testing.T) {
	// A uvarint encoding of 2^64-1 (ten bytes).
	maxUvarint := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}
	for _, tc := range []struct {
		description string
		twkb        []byte
	}{
		{
			// LineString, precision 0, no metadata flags, huge point count.
			description: "linestring point count",
			twkb:        append([]byte{0x02, 0x00}, maxUvarint...),
		},
		{
			// Polygon, precision 0, no metadata flags, one ring with a huge
			// point count.
			description: "polygon ring point count",
			twkb:        append([]byte{0x03, 0x00, 0x01}, maxUvarint...),
		},
		{
			// MultiPoint, precision 0, ID list flag set, huge ID/point count.
			description: "multipoint id list count",
			twkb:        append([]byte{0x04, 0x04}, maxUvarint...),
		},
		{
			// A count of 2^64-1 in each collection type must return an error
			// because there aren't enough bytes remaining.
			description: "multipoint count",
			twkb:        append([]byte{0x04, 0x00}, maxUvarint...),
		},
		{
			description: "multilinestring count",
			twkb:        append([]byte{0x05, 0x00}, maxUvarint...),
		},
		{
			description: "multipolygon count",
			twkb:        append([]byte{0x06, 0x00}, maxUvarint...),
		},
		{
			description: "geometrycollection count",
			twkb:        append([]byte{0x07, 0x00}, maxUvarint...),
		},
		{
			// A valid POINT(1 2) follows the count and must not be read as if
			// the collection were empty.
			description: "geometrycollection count with a point after it",
			twkb:        append(append([]byte{0x07, 0x00}, maxUvarint...), 0x01, 0x00, 0x02, 0x04),
		},
	} {
		t.Run(tc.description, func(t *testing.T) {
			_, err := geom.UnmarshalTWKB(tc.twkb)
			hard.Err(t, err)
		})
	}

	t.Run("id list entry point", func(t *testing.T) {
		// MultiPoint, precision 0, ID list flag set, huge ID/point count.
		twkb := append([]byte{0x04, 0x04}, maxUvarint...)
		_, _, err := geom.UnmarshalTWKBIDList(twkb)
		hard.Err(t, err)
	})
}

func TestUnmarshalTWKBSizeBoundary(t *testing.T) {
	t.Run("concatenated points", func(t *testing.T) {
		// The first point has an X but no Y. The type byte of the second
		// point must not be read as the missing coordinate.
		buf := []byte{1, 2, 1, 2, 1, 0, 6, 8}
		size, ok, err := geom.UnmarshalTWKBSize(buf)
		hard.NoErr(t, err)
		hard.True(t, ok)
		hard.Eq(t, size, 4)
		_, err = geom.UnmarshalTWKB(buf)
		hard.Err(t, err)
		g, err := geom.UnmarshalTWKB(buf[size:])
		hard.NoErr(t, err)
		hard.ExactEqualsWKT(t, g, "POINT(3 4)")
	})
	t.Run("collection member", func(t *testing.T) {
		// The collection has room for both coordinates, but its point doesn't.
		_, err := geom.UnmarshalTWKB([]byte{7, 0, 1, 1, 2, 1, 2, 4})
		hard.Err(t, err)
	})
	t.Run("bounding box", func(t *testing.T) {
		// Only three of the four bounding box values fit.
		_, _, err := geom.UnmarshalTWKBEnvelope([]byte{1, 3, 3, 2, 0, 4, 0})
		hard.Err(t, err)
	})
	t.Run("size ignores truncated bounding box", func(t *testing.T) {
		// The first point only has room for three of its four bounding box
		// values. Its size can still be read to skip to the second point.
		buf := []byte{1, 3, 3, 2, 0, 4, 1, 0, 6, 8}
		size, ok, err := geom.UnmarshalTWKBSize(buf)
		hard.NoErr(t, err)
		hard.True(t, ok)
		hard.Eq(t, size, 6)
		_, err = geom.UnmarshalTWKB(buf)
		hard.Err(t, err)
		_, _, err = geom.UnmarshalTWKBEnvelope(buf)
		hard.Err(t, err)
		_, _, err = geom.UnmarshalTWKBIDList(buf)
		hard.Err(t, err)
		g, err := geom.UnmarshalTWKB(buf[size:])
		hard.NoErr(t, err)
		hard.ExactEqualsWKT(t, g, "POINT(3 4)")

		// The same holds when nothing follows the first point.
		size, ok, err = geom.UnmarshalTWKBSize(buf[:6])
		hard.NoErr(t, err)
		hard.True(t, ok)
		hard.Eq(t, size, 6)
	})
	t.Run("ID list", func(t *testing.T) {
		// The point count fits, but its ID is outside the declared size.
		_, _, err := geom.UnmarshalTWKBIDList([]byte{4, 6, 1, 1, 2})
		hard.Err(t, err)
	})
}

// TestUnmarshalTWKBHugeSize checks that a size varint larger than the
// remaining input is rejected, even when it is too large to fit in an int.
// Each input is POINT(1 2) with only the size flag set in the metadata header.
func TestUnmarshalTWKBHugeSize(t *testing.T) {
	for _, tc := range []struct {
		description string
		hex         string
	}{
		{"size 2^64-1", "0102ffffffffffffffffff010204"},
		{"size 2^64-100", "01029cffffffffffffffff010204"},
		{"size 2^63", "0102808080808080808080010204"},
		{"size 2^63-1", "0102ffffffffffffffff7f0204"},
		{"size one more than remaining", "0102030204"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			twkb, err := hex.DecodeString(tc.hex)
			hard.NoErr(t, err)

			size, ok, err := geom.UnmarshalTWKBSize(twkb)
			if err == nil {
				t.Fatalf("UnmarshalTWKBSize: expected error, got size=%d ok=%v", size, ok)
			}

			_, err = geom.UnmarshalTWKB(twkb)
			hard.Err(t, err)
		})
	}

	t.Run("size equal to remaining", func(t *testing.T) {
		twkb, err := hex.DecodeString("0102020204")
		hard.NoErr(t, err)

		size, ok, err := geom.UnmarshalTWKBSize(twkb)
		hard.NoErr(t, err)
		hard.True(t, ok)
		hard.Eq(t, size, len(twkb))

		g, err := geom.UnmarshalTWKB(twkb)
		hard.NoErr(t, err)
		hard.Eq(t, g.AsText(), "POINT(1 2)")
	})
}
