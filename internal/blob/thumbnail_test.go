package blob

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestThumbnail(t *testing.T) {
	root := t.TempDir()
	src := image.NewNRGBA(image.Rect(0, 0, 640, 320))
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 128})
	var data bytes.Buffer
	if err := png.Encode(&data, src); err != nil {
		t.Fatal(err)
	}
	original, err := Import(root, &data)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := Thumbnail(root, original.SHA256)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(preview))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 320 || img.Bounds().Dy() != 160 {
		t.Fatal("incorrect dimensions")
	}
	_, _, _, alpha := img.At(0, 0).RGBA()
	if alpha != 128*257 {
		t.Fatal("alpha not preserved")
	}
	if _, err := Thumbnail(root, "../invalid"); err == nil {
		t.Fatal("invalid digest accepted")
	}
}
