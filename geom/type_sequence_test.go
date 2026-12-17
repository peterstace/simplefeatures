package geom_test

import (
	"math/rand"
	"strconv"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

func TestSequenceZeroValue(t *testing.T) {
	var seq geom.Sequence
	hard.Eq(t, seq.Length(), 0)
	hard.Eq(t, seq.CoordinatesType(), geom.DimXY)
}

func TestSequenceCoordinatesType(t *testing.T) {
	for _, ct := range []geom.CoordinatesType{
		geom.DimXY,
		geom.DimXYZ,
		geom.DimXYM,
		geom.DimXYZM,
	} {
		t.Run(ct.String(), func(t *testing.T) {
			seq := geom.NewSequence(nil, ct)
			hard.Eq(t, seq.CoordinatesType(), ct)
		})
	}
}

func checkSequence(t *testing.T, seq geom.Sequence, coords []geom.Coordinates) {
	t.Helper()
	gotLen := seq.Length()
	hard.Eq(t, gotLen, len(coords))
	hard.Panics(t, func() { seq.Get(-1) })
	hard.Panics(t, func() { seq.GetXY(-1) })
	for j, c := range coords {
		hard.Eq(t, c, seq.Get(j))
		hard.Eq(t, c.XY, seq.GetXY(j))
	}
	hard.Panics(t, func() { seq.Get(len(coords)) })
	hard.Panics(t, func() { seq.GetXY(len(coords)) })
}

func TestSequenceLengthAndGet(t *testing.T) {
	for i, tt := range []struct {
		seq    geom.Sequence
		coords []geom.Coordinates
		rev    []geom.Coordinates
	}{
		{
			geom.NewSequence(nil, geom.DimXY),
			nil,
			nil,
		},
		{
			geom.NewSequence(nil, geom.DimXYZ),
			nil,
			nil,
		},
		{
			geom.NewSequence(nil, geom.DimXYM),
			nil,
			nil,
		},
		{
			geom.NewSequence(nil, geom.DimXYZM),
			nil,
			nil,
		},

		{
			geom.NewSequence([]float64{1, 2}, geom.DimXY),
			[]geom.Coordinates{
				{Type: geom.DimXY, XY: geom.XY{X: 1, Y: 2}},
			},
			[]geom.Coordinates{
				{Type: geom.DimXY, XY: geom.XY{X: 1, Y: 2}},
			},
		},
		{
			geom.NewSequence([]float64{1, 2, 3}, geom.DimXYZ),
			[]geom.Coordinates{
				{Type: geom.DimXYZ, XY: geom.XY{X: 1, Y: 2}, Z: 3},
			},
			[]geom.Coordinates{
				{Type: geom.DimXYZ, XY: geom.XY{X: 1, Y: 2}, Z: 3},
			},
		},
		{
			geom.NewSequence([]float64{1, 2, 3}, geom.DimXYM),
			[]geom.Coordinates{
				{Type: geom.DimXYM, XY: geom.XY{X: 1, Y: 2}, M: 3},
			},
			[]geom.Coordinates{
				{Type: geom.DimXYM, XY: geom.XY{X: 1, Y: 2}, M: 3},
			},
		},
		{
			geom.NewSequence([]float64{1, 2, 3, 4}, geom.DimXYZM),
			[]geom.Coordinates{
				{Type: geom.DimXYZM, XY: geom.XY{X: 1, Y: 2}, Z: 3, M: 4},
			},
			[]geom.Coordinates{
				{Type: geom.DimXYZM, XY: geom.XY{X: 1, Y: 2}, Z: 3, M: 4},
			},
		},

		{
			geom.NewSequence([]float64{1, 2, 3, 4}, geom.DimXY),
			[]geom.Coordinates{
				{Type: geom.DimXY, XY: geom.XY{X: 1, Y: 2}},
				{Type: geom.DimXY, XY: geom.XY{X: 3, Y: 4}},
			},
			[]geom.Coordinates{
				{Type: geom.DimXY, XY: geom.XY{X: 3, Y: 4}},
				{Type: geom.DimXY, XY: geom.XY{X: 1, Y: 2}},
			},
		},
		{
			geom.NewSequence([]float64{1, 2, 3, 4, 5, 6}, geom.DimXYZ),
			[]geom.Coordinates{
				{Type: geom.DimXYZ, XY: geom.XY{X: 1, Y: 2}, Z: 3},
				{Type: geom.DimXYZ, XY: geom.XY{X: 4, Y: 5}, Z: 6},
			},
			[]geom.Coordinates{
				{Type: geom.DimXYZ, XY: geom.XY{X: 4, Y: 5}, Z: 6},
				{Type: geom.DimXYZ, XY: geom.XY{X: 1, Y: 2}, Z: 3},
			},
		},
		{
			geom.NewSequence([]float64{1, 2, 3, 4, 5, 6}, geom.DimXYM),
			[]geom.Coordinates{
				{Type: geom.DimXYM, XY: geom.XY{X: 1, Y: 2}, M: 3},
				{Type: geom.DimXYM, XY: geom.XY{X: 4, Y: 5}, M: 6},
			},
			[]geom.Coordinates{
				{Type: geom.DimXYM, XY: geom.XY{X: 4, Y: 5}, M: 6},
				{Type: geom.DimXYM, XY: geom.XY{X: 1, Y: 2}, M: 3},
			},
		},
		{
			geom.NewSequence([]float64{1, 2, 3, 4, 5, 6, 7, 8}, geom.DimXYZM),
			[]geom.Coordinates{
				{Type: geom.DimXYZM, XY: geom.XY{X: 1, Y: 2}, Z: 3, M: 4},
				{Type: geom.DimXYZM, XY: geom.XY{X: 5, Y: 6}, Z: 7, M: 8},
			},
			[]geom.Coordinates{
				{Type: geom.DimXYZM, XY: geom.XY{X: 5, Y: 6}, Z: 7, M: 8},
				{Type: geom.DimXYZM, XY: geom.XY{X: 1, Y: 2}, Z: 3, M: 4},
			},
		},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			checkSequence(t, tt.seq, tt.coords)
			checkSequence(t, tt.seq.Reverse(), tt.rev)

			for _, ct := range []geom.CoordinatesType{
				geom.DimXY,
				geom.DimXYZ,
				geom.DimXYM,
				geom.DimXYZM,
			} {
				t.Run(ct.String(), func(t *testing.T) {
					var wantCoords []geom.Coordinates
					for _, c := range tt.coords {
						c.Type = ct
						if !ct.Is3D() {
							c.Z = 0
						}
						if !ct.IsMeasured() {
							c.M = 0
						}
						wantCoords = append(wantCoords, c)
					}
					forced := tt.seq.ForceCoordinatesType(ct)
					checkSequence(t, forced, wantCoords)
					hard.Eq(t, forced.CoordinatesType(), ct)
				})
			}
		})
	}
}

func TestSequencEnvelope(t *testing.T) {
	for i, tc := range []struct {
		floats []float64
		ct     geom.CoordinatesType
		want   geom.Envelope
	}{
		{nil, geom.DimXY, geom.Envelope{}},
		{[]float64{1, 2}, geom.DimXY, geom.NewEnvelopeXY(1, 2)},
		{[]float64{3, 2, 1, 4}, geom.DimXY, geom.NewEnvelopeXY(1, 2, 3, 4)},
		{[]float64{3, 6, 1, 4, 5, 2}, geom.DimXY, geom.NewEnvelopeXY(1, 2, 5, 6)},
		{nil, geom.DimXYZ, geom.Envelope{}},
		{[]float64{1, 2, 3}, geom.DimXYZ, geom.NewEnvelopeXY(1, 2)},
		{[]float64{3, 2, 0, 1, 4, 0}, geom.DimXYZ, geom.NewEnvelopeXY(1, 2, 3, 4)},
		{[]float64{3, 6, -1, 1, 4, -1, 5, 2, -1}, geom.DimXYZ, geom.NewEnvelopeXY(1, 2, 5, 6)},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			seq := geom.NewSequence(tc.floats, tc.ct)
			hard.Eq(t, seq.Envelope(), tc.want)
		})
	}
}

func BenchmarkSequenceEnvelope(b *testing.B) {
	for _, sz := range []int{10, 100, 1000, 10_000} {
		b.Run(strconv.Itoa(sz), func(b *testing.B) {
			rnd := rand.New(rand.NewSource(1))
			flts := make([]float64, sz*2)
			for i := range flts {
				flts[i] = rnd.Float64()
			}
			seq := geom.NewSequence(flts, geom.DimXY)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				seq.Envelope()
			}
		})
	}
}

func TestSequenceSlice(t *testing.T) {
	seq := geom.NewSequence([]float64{0, 1, 2, 3, 4, 5}, geom.DimXY)
	for _, tc := range []struct {
		i, j int
		want []float64
	}{
		{0, 3, []float64{0, 1, 2, 3, 4, 5}},
		{0, 1, []float64{0, 1}},
		{1, 3, []float64{2, 3, 4, 5}},
		{1, 1, nil},
		{3, 3, nil},
	} {
		tc := tc
		t.Run(strconv.Itoa(tc.i)+"_"+strconv.Itoa(tc.j), func(t *testing.T) {
			hard.DeepEqual(t, seq.Slice(tc.i, tc.j), geom.NewSequence(tc.want, geom.DimXY))
		})
	}
}

func TestSequenceSlicePanicsOutOfRange(t *testing.T) {
	seq := geom.NewSequence([]float64{0, 1, 2, 3}, geom.DimXY)
	spare := make([]float64, 4, 6)
	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{"negative start", func() { seq.Slice(-1, 1) }},
		{"start after end", func() { seq.Slice(2, 1) }},
		{"end after length", func() { seq.Slice(0, 3) }},
		{"extend non-empty sub-sequence", func() { seq.Slice(0, 1).Slice(0, 2) }},
		{"extend empty sub-sequence", func() { seq.Slice(0, 0).Slice(0, 2) }},
		{"extend into spare capacity", func() { geom.NewSequence(spare, geom.DimXY).Slice(0, 3) }},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			hard.Panics(t, tc.fn)
		})
	}
}
