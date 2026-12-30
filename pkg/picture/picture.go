// Package picture knows what a person points at in a picture, and cuts it out for
// somebody who was not there. It knows nothing of comments.
package picture

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif" // the formats that Cut can read
	"image/jpeg"
	_ "image/png"
	"math"

	"github.com/pkg/errors"
)

const (
	margin = 60          // pixels around the area, at least: one has to see where it is
	line   = 2           // pixels: each of the two lines of the frame
	most   = 120_000_000 // pixels of a picture that is read into the memory
)

// An Area is a frame in a picture: x, y, width and height, as fractions of the picture's
// own width and height. The page shows a picture smaller than it is, and an SVG has no
// pixels, so there are none here.
type Area [4]float64

// Valid says whether the frame has a size and is inside the picture. The page computes
// with fractions, so the last digit may be wrong.
func (a Area) Valid() bool {
	const much = 1 + 1e-6
	return a[0] >= 0 && a[1] >= 0 && a[2] > 0 && a[3] > 0 && a[0]+a[2] <= much && a[1]+a[3] <= much
}

// In gives the area in the pixels of a picture of this size, at least one of them.
func (a Area) In(size image.Point) image.Rectangle {
	at := func(f float64, n int) int { return int(math.Round(f * float64(n))) }
	x, y := min(at(a[0], size.X), size.X-1), min(at(a[1], size.Y), size.Y-1)
	return image.Rect(x, y, max(x+1, at(a[0]+a[2], size.X)), max(y+1, at(a[1]+a[3], size.Y))).
		Intersect(image.Rectangle{Max: size})
}

// Hash tells whether a picture is still the same.
func Hash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Size gives width and height as a browser shows them, or false for a picture that Cut
// cannot read: an SVG, a WebP, or a photograph that has to be turned.
func Size(b []byte) (image.Point, bool) {
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || turned(b) {
		return image.Point{}, false
	}
	return image.Pt(c.Width, c.Height), true
}

// Cut gives the area as a JPEG, with what is around it and a frame at its edges.
func Cut(b []byte, a Area) ([]byte, error) {
	size, ok := Size(b)
	if !ok {
		return nil, errors.New("this kind of picture cannot be cut")
	}
	if size.X*size.Y > most {
		return nil, errors.Errorf("%d x %d pixels are too many", size.X, size.Y)
	}
	p, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	area := a.In(size)
	if area.Empty() {
		return nil, errors.New("this is outside of the picture")
	}
	x, y := max(margin, area.Dx()/2), max(margin, area.Dy()/2)
	all := image.Rect(area.Min.X-x, area.Min.Y-y, area.Max.X+x, area.Max.Y+y).Intersect(image.Rectangle{Max: size})
	out := image.NewRGBA(image.Rectangle{Max: all.Size()})
	draw.Draw(out, out.Bounds(), image.White, image.Point{}, draw.Src) // below what is transparent
	draw.Draw(out, out.Bounds(), p, p.Bounds().Min.Add(all.Min), draw.Over)
	// outside of the area, so that nothing in it is covered; two lines, because one of
	// them is visible on any ground
	in := area.Sub(all.Min)
	frame(out, in.Inset(-line), color.White)
	frame(out, in.Inset(-2*line), color.Black)
	var w bytes.Buffer
	err = jpeg.Encode(&w, out, &jpeg.Options{Quality: 92})
	return w.Bytes(), err
}

// frame draws a line along the inner edge of r.
func frame(on draw.Image, r image.Rectangle, c color.Color) {
	for _, side := range []image.Rectangle{
		{r.Min, image.Pt(r.Max.X, r.Min.Y+line)}, {image.Pt(r.Min.X, r.Max.Y-line), r.Max},
		{r.Min, image.Pt(r.Min.X+line, r.Max.Y)}, {image.Pt(r.Max.X-line, r.Min.Y), r.Max},
	} {
		draw.Draw(on, side, image.NewUniform(c), image.Point{}, draw.Src)
	}
}

// turned says whether a camera has noted that its picture has to be turned. A browser
// does that and image.Decode does not, so an area would be in another place.
func turned(b []byte) bool {
	b = b[:min(len(b), 1<<16)]
	i := bytes.Index(b, []byte("Exif\x00\x00"))
	if i < 0 || len(b) < i+14 {
		return false
	}
	t := b[i+6:] // the notes: a byte order, and a list of entries of 12 bytes
	var order binary.ByteOrder = binary.LittleEndian
	if t[0] == 'M' {
		order = binary.BigEndian
	}
	at := int(order.Uint32(t[4:]))
	if at < 8 || at+2 > len(t) {
		return false
	}
	for k := range int(order.Uint16(t[at:])) {
		e := at + 2 + 12*k
		if e+12 > len(t) {
			return false
		}
		if order.Uint16(t[e:]) == 0x0112 { // the orientation; 1 is as it is
			return order.Uint16(t[e+8:]) > 1
		}
	}
	return false
}
