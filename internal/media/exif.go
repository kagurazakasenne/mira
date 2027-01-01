package media

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"
	"github.com/rwcarlsen/goexif/tiff"
)

// Metadata is the subset of EXIF we surface in the preview card.
type Metadata struct {
	TakenAt    time.Time
	HasTakenAt bool
	Make       string
	Model      string
	Lens       string
	Aperture   string
	Shutter    string
	ISO        int
	Focal      string
	Lat        *float64
	Lon        *float64
	Altitude   *float64
}

// ReadMetadata parses EXIF from a file. Missing or malformed EXIF is never an
// error: photos without metadata are normal and simply show graceful fallbacks.
func ReadMetadata(path string) (md Metadata) {
	defer func() {
		// goexif is battle-tested but can panic on truncated vendor blobs.
		if recover() != nil {
			md = Metadata{}
		}
	}()
	f, err := os.Open(path)
	if err != nil {
		return md
	}
	defer f.Close()

	x, err := exif.Decode(f)
	if err != nil || x == nil {
		return md
	}
	if t, err := x.DateTime(); err == nil && !t.IsZero() {
		md.TakenAt = t
		md.HasTakenAt = true
	}
	md.Make = cleanText(tagString(x, exif.Make), 80)
	md.Model = cleanText(tagString(x, exif.Model), 80)
	md.Lens = cleanText(tagString(x, exif.FieldName("LensModel")), 100)

	if fnum, err := tagRat(x, exif.FNumber); err == nil && fnum > 0 {
		md.Aperture = "f/" + trimFloat(fnum, 1)
	} else if av, err := tagRat(x, exif.ApertureValue); err == nil && av > 0 {
		// APEX aperture value: f = 2^(Av/2)
		md.Aperture = "f/" + trimFloat(math.Pow(2, av/2), 1)
	}
	if exp, err := tagRat(x, exif.ExposureTime); err == nil && exp > 0 {
		md.Shutter = formatShutter(exp)
	} else if sv, err := tagRat(x, exif.ShutterSpeedValue); err == nil && sv > 0 {
		md.Shutter = formatShutter(math.Pow(2, -sv))
	}
	if iso, err := tagInt(x, exif.ISOSpeedRatings); err == nil && iso > 0 {
		md.ISO = iso
	} else if iso, err := tagInt(x, exif.FieldName("PhotographicSensitivity")); err == nil && iso > 0 {
		md.ISO = iso
	}
	if fl, err := tagInt(x, exif.FocalLengthIn35mmFilm); err == nil && fl > 0 {
		md.Focal = fmt.Sprintf("%dmm", fl)
	} else if fl, err := tagRat(x, exif.FocalLength); err == nil && fl > 0 {
		md.Focal = trimFloat(fl, 1) + "mm"
	}

	if lat, lon, err := x.LatLong(); err == nil && validCoords(lat, lon) {
		md.Lat = &lat
		md.Lon = &lon
		if alt, err := tagRat(x, exif.GPSAltitude); err == nil {
			if ref, err := tagInt(x, exif.GPSAltitudeRef); err == nil && ref == 1 {
				alt = -alt
			}
			md.Altitude = &alt
		}
	}
	return md
}

// CameraName merges make and model without repeating the brand
// ("NIKON CORPORATION" + "NIKON D750" -> "NIKON D750").
func CameraName(make, model string) string {
	mk := strings.TrimSpace(make)
	md := strings.TrimSpace(model)
	if md == "" {
		return mk
	}
	if mk == "" {
		return md
	}
	first := strings.Fields(mk)[0]
	if strings.HasPrefix(strings.ToUpper(md), strings.ToUpper(first)) {
		return md
	}
	return mk + " " + md
}

func validCoords(lat, lon float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lon) || math.IsInf(lat, 0) || math.IsInf(lon, 0) {
		return false
	}
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return false
	}
	// (0,0) is overwhelmingly "no fix" rather than a photo in the Gulf of Guinea.
	if math.Abs(lat) < 0.0001 && math.Abs(lon) < 0.0001 {
		return false
	}
	return true
}

func tagString(x *exif.Exif, name exif.FieldName) string {
	t, err := x.Get(name)
	if err != nil || t == nil {
		return ""
	}
	s, err := t.StringVal()
	if err != nil {
		s = string(t.Val)
	}
	return s
}

func tagRat(x *exif.Exif, name exif.FieldName) (float64, error) {
	t, err := x.Get(name)
	if err != nil || t == nil {
		return 0, err
	}
	return tagRatFromTag(t)
}

func tagRatFromTag(t *tiff.Tag) (float64, error) {
	if r, err := t.Rat(0); err == nil && r != nil {
		f, _ := new(big.Rat).Set(r).Float64()
		return f, nil
	}
	if f, err := t.Float(0); err == nil {
		return f, nil
	}
	return 0, fmt.Errorf("not a number")
}

func tagInt(x *exif.Exif, name exif.FieldName) (int, error) {
	t, err := x.Get(name)
	if err != nil || t == nil {
		return 0, err
	}
	return t.Int(0)
}

func cleanText(s string, max int) string {
	s = strings.Trim(strings.TrimSpace(s), "\x00\"'")
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

func trimFloat(v float64, decimals int) string {
	if math.Abs(v-math.Round(v)) < 0.05 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

func formatShutter(seconds float64) string {
	if seconds <= 0 {
		return ""
	}
	if seconds >= 1 {
		return trimFloat(seconds, 1) + "s"
	}
	den := int(math.Round(1 / seconds))
	if den < 2 {
		den = 2
	}
	return "1/" + strconv.Itoa(den) + "s"
}
