package rasterize_test

import (
	"bytes"
	"flag"
	"image"
	"image/draw"
	"image/png"
	"os"
	"testing"

	"github.com/peterstace/simplefeatures/internal/test"
	"github.com/peterstace/simplefeatures/internal/test/hard"
)

// update makes the tests write the images they render over the golden PNGs in
// testdata instead of comparing against them:
//
//	go test ./internal/cartodemo/rasterize -update
var update = flag.Bool("update", false, "write the rendered images over the golden PNGs in testdata")

// checkGolden compares img pixel by pixel with the PNG at path, or overwrites
// that PNG when the -update flag is set.
func checkGolden(t *testing.T, path string, img *image.RGBA) {
	t.Helper()
	if *update {
		err := os.WriteFile(path, test.ImageToPNG(t, img), 0o600)
		hard.NoErr(t, err)
		return
	}

	buf, err := os.ReadFile(path)
	hard.NoErr(t, err)
	decoded, err := png.Decode(bytes.NewReader(buf))
	hard.NoErr(t, err)
	want := image.NewRGBA(decoded.Bounds())
	draw.Draw(want, want.Bounds(), decoded, decoded.Bounds().Min, draw.Src)

	if want.Bounds() != img.Bounds() {
		t.Fatalf("image bounds %v differ from %v in %s", img.Bounds(), want.Bounds(), path)
	}
	if !bytes.Equal(want.Pix, img.Pix) {
		t.Errorf("rendered image differs from %s (run with -update to regenerate it)", path)
	}
}
