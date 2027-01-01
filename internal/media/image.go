package media

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// maxPixels caps the decoded size of one photo. The container is limited to
// 384 MB, and a single 200 MP panorama would otherwise need >800 MB of RGBA
// while decoding and get the whole process OOM-killed mid-scan.
const maxPixels = 80_000_000

// TooLargeError reports a photo whose pixel dimensions exceed maxPixels.
type TooLargeError struct {
	Width  int
	Height int
}

func (e *TooLargeError) Error() string {
	return fmt.Sprintf("图片分辨率过大（%d×%d 像素）", e.Width, e.Height)
}

// checkDimensions reads only the image header so oversized files are rejected
// before any pixel buffer is allocated.
func checkDimensions(srcPath string) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return fmt.Errorf("decode image: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return fmt.Errorf("decode image: empty bounds")
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return &TooLargeError{Width: cfg.Width, Height: cfg.Height}
	}
	return nil
}

// SupportedExts lists image extensions the indexer understands.
var SupportedExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
	".gif": true, ".bmp": true, ".tif": true, ".tiff": true,
}

type Rendered struct {
	Width  int
	Height int
	Color  string
}

// ProcessImage decodes a source photo once and writes two SSD-cached JPEGs:
// a compact grid thumbnail and a screen-sized preview used by the wall and
// lightbox. Originals are never modified and are not needed for normal browsing.
func ProcessImage(srcPath, thumbPath, previewPath string, thumbSize, previewSize, quality int) (Rendered, error) {
	var out Rendered
	if err := checkDimensions(srcPath); err != nil {
		return out, err
	}
	img, err := imaging.Open(srcPath, imaging.AutoOrientation(true))
	if err != nil {
		return out, fmt.Errorf("decode image: %w", err)
	}
	if img == nil {
		return out, fmt.Errorf("decode image: empty image")
	}
	img = flattenAlpha(img)
	b := img.Bounds()
	out.Width = b.Dx()
	out.Height = b.Dy()
	if out.Width <= 0 || out.Height <= 0 {
		return out, fmt.Errorf("decode image: empty bounds")
	}
	out.Color = averageColor(img)

	// Resize once to preview size, then derive the thumbnail from that smaller
	// image: the second CatmullRom pass then touches far fewer pixels than it
	// would on the full-resolution original. imaging.Fit never upscales, so
	// small photos keep their own size for both caches.
	preview := imaging.Fit(img, previewSize, previewSize, imaging.CatmullRom)
	if err := writeJPEGAtomic(previewPath, preview, quality); err != nil {
		return out, fmt.Errorf("write preview: %w", err)
	}
	thumb := imaging.Fit(preview, thumbSize, thumbSize, imaging.CatmullRom)
	if err := writeJPEGAtomic(thumbPath, thumb, quality); err != nil {
		return out, fmt.Errorf("write thumbnail: %w", err)
	}
	return out, nil
}

func writeJPEGAtomic(dst string, img image.Image, quality int) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*.jpg")
	if err != nil {
		return err
	}
	name := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(name)
		}
	}()
	if err := imaging.Encode(tmp, img, imaging.JPEG, imaging.JPEGQuality(quality)); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, 0o644); err != nil {
		return err
	}
	if err := os.Rename(name, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// flattenAlpha composites transparent images over a soft neutral backdrop so
// JPEG output never turns transparent pixels black.
func flattenAlpha(img image.Image) image.Image {
	if o, ok := img.(interface{ Opaque() bool }); ok && o.Opaque() {
		return img
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	bg := &image.Uniform{C: color.RGBA{R: 0xF2, G: 0xF3, B: 0xF5, A: 0xFF}}
	draw.Draw(dst, dst.Bounds(), bg, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)
	return dst
}

func averageColor(img image.Image) string {
	small := imaging.Resize(img, 1, 1, imaging.Linear)
	c := color.NRGBAModel.Convert(small.At(0, 0)).(color.NRGBA)
	const bgR, bgG, bgB = 0xEC, 0xEE, 0xF2
	a := float64(c.A) / 255
	r := uint8(float64(c.R)*a + bgR*(1-a))
	g := uint8(float64(c.G)*a + bgG*(1-a))
	bl := uint8(float64(c.B)*a + bgB*(1-a))
	return fmt.Sprintf("#%02x%02x%02x", r, g, bl)
}
