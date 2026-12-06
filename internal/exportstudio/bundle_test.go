package exportstudio

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

func TestBundle(t *testing.T) {
	var original bytes.Buffer
	if err := png.Encode(&original, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(original.Bytes())
	v := listing.Revision{ID: "l1", Revision: 1, AssetID: "a1", VersionID: "v1", SHA256: hex.EncodeToString(sum[:]), BrandID: "b1", Destination: "synthetic", Locale: "nb-NO", Title: "Test", CreatedAt: time.Now()}
	data, err := Bundle(v, original.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"original.png", "listing.json", "listing.txt", "manifest.json"}
	if len(z.File) != len(want) {
		t.Fatal("unexpected bundle contents")
	}
	for i, f := range z.File {
		if f.Name != want[i] {
			t.Fatalf("unexpected entry %q", f.Name)
		}
	}
	if _, err := Bundle(v, []byte("tampered")); err == nil {
		t.Fatal("digest mismatch accepted")
	}
}
