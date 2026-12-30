package picture

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/stretchr/testify/require"
)

// red, with a green area from 100,50 to 140,80
func example(t *testing.T) []byte {
	t.Helper()
	p := image.NewRGBA(image.Rect(0, 0, 400, 200))
	draw.Draw(p, p.Bounds(), image.NewUniform(color.RGBA{200, 0, 0, 255}), image.Point{}, draw.Src)
	draw.Draw(p, image.Rect(100, 50, 140, 80), image.NewUniform(color.RGBA{0, 200, 0, 255}), image.Point{}, draw.Src)
	var b bytes.Buffer
	require.NoError(t, png.Encode(&b, p))
	return b.Bytes()
}

var green = Area{0.25, 0.25, 0.1, 0.15}

func TestValid(t *testing.T) {
	for a, ok := range map[Area]bool{
		green: true, {0, 0, 1, 1}: true, {0.7, 0.9, 0.3, 0.1}: true,
		{}: false, {0.5, 0.5, 0, 0.1}: false, {-0.1, 0, 0.5, 0.5}: false, {0.9, 0, 0.2, 0.1}: false, {0, 0.9, 0.1, 0.2}: false,
	} {
		require.Equal(t, ok, a.Valid(), a)
	}
}

func TestPixels(t *testing.T) {
	size := image.Pt(400, 200)
	require.Equal(t, image.Rect(100, 50, 140, 80), green.In(size))
	require.Equal(t, image.Rect(399, 199, 400, 200), Area{0.999, 0.999, 0.001, 0.001}.In(size), "at least one")
}

func TestCut(t *testing.T) {
	b, err := Cut(example(t), green)
	require.NoError(t, err)
	p, err := jpeg.Decode(bytes.NewReader(b))
	require.NoError(t, err)
	require.Equal(t, image.Pt(40+2*margin, 30+50+margin), p.Bounds().Size(), "the picture ends 50 above it")
	is := func(x, y int, want color.RGBA) {
		t.Helper()
		r, g, b, _ := p.At(x, y).RGBA()
		for i, c := range []uint32{r, g, b} {
			require.InDelta(t, []uint8{want.R, want.G, want.B}[i], c>>8, 40, "%d,%d", x, y)
		}
	}
	is(margin+20, 50+15, color.RGBA{0, 200, 0, 255}) // the area is whole
	is(20, 20, color.RGBA{200, 0, 0, 255})           // and what is around it is there
	is(margin+20, 50-line-1, color.RGBA{0, 0, 0, 255})
	is(margin+20, 50-1, color.RGBA{255, 255, 255, 255})
}

func TestNotToCut(t *testing.T) {
	_, err := Cut([]byte("<svg/>"), green)
	require.Error(t, err)
	_, err = Cut(example(t)[:200], green)
	require.Error(t, err, "it ends too early")
}

func TestTurned(t *testing.T) {
	p, _, err := image.Decode(bytes.NewReader(example(t)))
	require.NoError(t, err)
	var b bytes.Buffer
	require.NoError(t, jpeg.Encode(&b, p, nil))
	_, ok := Size(b.Bytes())
	require.True(t, ok)
	for value, turn := range map[byte]bool{1: false, 6: true} {
		notes := append([]byte("Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00"), value, 0, 0, 0)
		app := append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, byte(len(notes) + 2)}, notes...)
		size, ok := Size(append(app, b.Bytes()[2:]...))
		require.Equal(t, !turn, ok)
		if ok {
			require.Equal(t, image.Pt(400, 200), size)
		}
	}
}
