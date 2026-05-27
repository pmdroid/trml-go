package render

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func makeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8((x + y) * 255 / (w + h))
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestNormalizeToBMP_OutputShape(t *testing.T) {
	src := makeTestPNG(t, 1200, 600)
	bmpBytes, pngBytes, err := NormalizeToBMP(src)
	if err != nil {
		t.Fatalf("NormalizeToBMP: %v", err)
	}

	if got, want := len(bmpBytes), 48062; got != want {
		t.Errorf("bmp size: got %d, want %d", got, want)
	}
	if !bytes.HasPrefix(bmpBytes, []byte{'B', 'M'}) {
		t.Error("bmp: missing BM magic")
	}

	pngImg, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("png decode: %v", err)
	}
	b := pngImg.Bounds()
	if b.Dx() != 800 || b.Dy() != 480 {
		t.Errorf("png dims: got %dx%d, want 800x480", b.Dx(), b.Dy())
	}

	if os.Getenv("KEEP_ARTIFACTS") == "1" {
		dir := t.TempDir()
		_ = os.WriteFile(filepath.Join(dir, "out.bmp"), bmpBytes, 0o644)
		_ = os.WriteFile(filepath.Join(dir, "out.png"), pngBytes, 0o644)
		t.Logf("artefacts in %s", dir)
	}
}

func TestNormalizeToBMP_UnsupportedFormat(t *testing.T) {
	_, _, err := NormalizeToBMP([]byte("not an image"))
	if err == nil {
		t.Fatal("expected decode error, got nil")
	}
}
