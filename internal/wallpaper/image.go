package wallpaper

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// Accept flattened sRGB exports only. Never silently discard a profile or rotation.
func decode(b []byte) (image.Image, error) {
	bad := errors.New("expected opaque portrait sRGB JPEG or PNG without profiles or EXIF")
	c, f, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width <= 0 || c.Height <= c.Width || c.Width > blob.MaxPixels/c.Height || c.Height > 16384 {
		return nil, bad
	}
	switch f {
	case "jpeg":
		if c.ColorModel != color.YCbCrModel {
			return nil, bad
		}
		for marker := byte(0xe1); marker <= 0xef; marker++ {
			if bytes.Contains(b, []byte{0xff, marker}) {
				return nil, bad
			}
		}
	case "png":
		if b[24] != 8 || b[25] != 2 {
			return nil, bad
		}
		for pos := 8; pos+12 <= len(b); {
			switch string(b[pos+4 : pos+8]) {
			case "IHDR", "IDAT", "IEND", "sRGB", "pHYs":
			default:
				return nil, bad
			}
			pos += 12 + int(binary.BigEndian.Uint32(b[pos:]))
		}
	default:
		return nil, bad
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, bad
	}
	return im, nil
}

type policy struct{ minimum, target int }

func (p policy) geometry(r image.Rectangle, a entry) (image.Rectangle, int, error) {
	return p.fit(r, a, 9, 20)
}
func (p policy) fit(r image.Rectangle, a entry, x, y int) (image.Rectangle, int, error) {
	units := min(r.Dx()/x, r.Dy()/y)
	if units < p.minimum {
		return r, 0, errors.New("below minimum after crop, review required")
	}
	crop := image.Rect(0, 0, x*units, y*units).Add(image.Pt((r.Dx()-x*units)/2, (r.Dy()-y*units)/2))
	if crop != r && !a.CropApproved {
		return r, 0, errors.New("center crop requires approval")
	}
	out := min(units, p.target)
	if a.UpscaleApproved {
		out = p.target
	}
	return crop, out, nil
}
func scale(src image.Image, r image.Rectangle, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if r.Dx() == w && r.Dy() == h {
		draw.Draw(dst, dst.Bounds(), src, r.Min, draw.Src)
		return dst
	}
	xdraw.BiLinear.Scale(dst, dst.Bounds(), src, r, draw.Src, nil)
	return dst
}
func encode(im image.Image) ([]byte, error) {
	var b bytes.Buffer
	err := jpeg.Encode(&b, im, &jpeg.Options{Quality: 95})
	return b.Bytes(), err
}

// Fill promotional frames from the center, drawing the URL only on a new canvas.
func preview(src image.Image, s []int, mark string) ([]byte, error) {
	w, h := s[0], s[1]
	r := src.Bounds()
	cw, ch := min(r.Dx(), r.Dy()*w/h), min(r.Dy(), r.Dx()*h/w)
	crop := image.Rect(0, 0, cw, ch).Add(image.Pt((r.Dx()-cw)/2, (r.Dy()-ch)/2))
	dst := scale(src, crop, w, h)
	width := 16 + 7*len(mark)
	label := image.NewRGBA(image.Rect(0, 0, width, 22))
	draw.Draw(label, label.Bounds(), image.Black, image.Point{}, draw.Src)
	d := font.Drawer{Dst: label, Src: image.White, Face: basicfont.Face7x13, Dot: fixed.P(8, 15)}
	d.DrawString(mark)
	k := min((w-16)/width, max(2, min(w, h)/260))
	box := image.Rect(0, 0, width*k, 22*k).Add(image.Pt((w-width*k)/2, h-22*k-16))
	xdraw.NearestNeighbor.Scale(dst, box, label, label.Bounds(), draw.Src, nil)
	return encode(dst)
}

func (m metadata) geometry() (policy, int, int) {
	w, h := m.profile.Target[0], m.profile.Target[1]
	a, b := w, h
	for b != 0 {
		a, b = b, a%b
	}
	x, y := w/a, h/a
	return policy{m.profile.Minimum[0] / x, a}, x, y
}
