package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestProcessImageWritesCachesAndDerivesThumbFromPreview(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.png")
	img := image.NewNRGBA(image.Rect(0, 0, 400, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			if x < 300 {
				img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 60, B: 20, A: 255})
			}
			// The right quarter stays fully transparent to exercise flattening.
		}
	}
	f, err := os.Create(src)
	if err != nil {
		t.Fatalf("create source: %v", err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode source: %v", err)
	}
	_ = f.Close()

	thumb := filepath.Join(dir, "cache", "thumb", "ph.jpg")
	preview := filepath.Join(dir, "cache", "preview", "ph.jpg")
	got, err := ProcessImage(src, thumb, preview, 100, 300, 80)
	if err != nil {
		t.Fatalf("process image: %v", err)
	}
	if got.Width != 400 || got.Height != 200 {
		t.Fatalf("dimensions = %dx%d, want 400x200", got.Width, got.Height)
	}
	if len(got.Color) != 7 || got.Color[0] != '#' {
		t.Fatalf("average color = %q", got.Color)
	}
	// Transparent pixels are composited over a light backdrop, so the average
	// must stay bright rather than collapsing toward black.
	if got.Color < "#80" {
		t.Fatalf("average color too dark: %q", got.Color)
	}

	check := func(path string, wantW, wantH int) {
		t.Helper()
		f, err := os.Open(path)
		if err != nil {
			t.Fatalf("missing cache %s: %v", path, err)
		}
		defer f.Close()
		cfg, err := jpeg.DecodeConfig(f)
		if err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		if cfg.Width != wantW || cfg.Height != wantH {
			t.Fatalf("%s is %dx%d, want %dx%d", filepath.Base(path), cfg.Width, cfg.Height, wantW, wantH)
		}
	}
	check(preview, 300, 150)
	check(thumb, 100, 50)

	// No temp files may be left behind by the atomic writers.
	entries, err := os.ReadDir(filepath.Dir(thumb))
	if err != nil {
		t.Fatalf("read thumb dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "ph.jpg" {
		t.Fatalf("unexpected files in thumb dir: %v", entries)
	}
}

func TestProcessImageRejectsUnsupportedData(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "broken.jpg")
	if err := os.WriteFile(bad, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessImage(bad, filepath.Join(dir, "t.jpg"), filepath.Join(dir, "p.jpg"), 100, 300, 80); err == nil {
		t.Fatal("expected an error for non-image data")
	}
}

func TestCheckDimensionsRejectsOversizedHeader(t *testing.T) {
	dir := t.TempDir()
	huge := filepath.Join(dir, "huge.png")
	// A PNG header alone is enough: DecodeConfig only reads IHDR, so this
	// 200 MP declaration costs no memory while still tripping the guard.
	if err := os.WriteFile(huge, pngHeader(20000, 10000), 0o644); err != nil {
		t.Fatal(err)
	}
	err := checkDimensions(huge)
	var tooLarge *TooLargeError
	if !errors.As(err, &tooLarge) {
		t.Fatalf("expected TooLargeError, got %v", err)
	}
	if tooLarge.Width != 20000 || tooLarge.Height != 10000 {
		t.Fatalf("reported dimensions = %dx%d", tooLarge.Width, tooLarge.Height)
	}
	if _, err := ProcessImage(huge, filepath.Join(dir, "t.jpg"), filepath.Join(dir, "p.jpg"), 100, 300, 80); err == nil {
		t.Fatal("ProcessImage must refuse the oversized image before decoding pixels")
	}
}

func pngHeader(w, h uint32) []byte {
	var b bytes.Buffer
	b.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 2 // truecolor
	writeChunk(&b, "IHDR", ihdr)
	writeChunk(&b, "IEND", nil)
	return b.Bytes()
}

func writeChunk(b *bytes.Buffer, typ string, data []byte) {
	_ = binary.Write(b, binary.BigEndian, uint32(len(data)))
	b.WriteString(typ)
	b.Write(data)
	crc := crc32.NewIEEE()
	_, _ = crc.Write([]byte(typ))
	_, _ = crc.Write(data)
	_ = binary.Write(b, binary.BigEndian, crc.Sum32())
}
