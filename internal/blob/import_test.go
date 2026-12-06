package blob

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestImport(t *testing.T) {
	root := t.TempDir()
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 4, 3))); err != nil {
		t.Fatal(err)
	}
	a, err := Import(root, bytes.NewReader(data.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Import(root, bytes.NewReader(data.Bytes()))
	if err != nil || a != b || a.Width != 4 || a.Height != 3 {
		t.Fatalf("duplicate import: %v %v", b, err)
	}
	path := filepath.Join(root, "originals", a.SHA256[:2], a.SHA256)
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, data.Bytes()) {
		t.Fatal("original changed")
	}
	if _, err := Import(root, bytes.NewBufferString("not an image")); err == nil {
		t.Fatal("invalid image accepted")
	}
	if err := os.WriteFile(path, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(root, bytes.NewReader(data.Bytes())); err == nil {
		t.Fatal("corrupt existing object accepted")
	}
}
