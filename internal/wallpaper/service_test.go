package wallpaper

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func put(t *testing.T, dir, name string, b []byte) {
	t.Helper()
	check(t, os.WriteFile(filepath.Join(dir, name), b, 0600))
}
func fixture(t *testing.T, n int) Options {
	t.Helper()
	o := Options{Source: t.TempDir(), Data: filepath.Join(t.TempDir(), "private")}
	put(t, o.Source, files[0], []byte(`{"schema_version":1,"id":"CAC-PW-001","status":"produced","title":"Demo","count":20,"target_pixels":[2160,4800],"minimum_pixels":[1440,3200],"format":"JPEG","color_space":"sRGB","watermark_preview":"www.cacotopia.no","watermark_delivery":false,"extra":"keep","previews":{"cover":[640,360],"thumbnail":[360,360],"pinterest":[360,540]}}`))
	put(t, o.Source, files[3], []byte(`{"collection_id":"CAC-PW-001","price_cents":599,"currency":"usd","published":false}`))
	for _, name := range files[4:] {
		put(t, o.Source, name, []byte(name))
	}
	var items []map[string]any
	im := image.NewRGBA(image.Rect(0, 0, 9*n, 20*n))
	for i := 1; i <= 20; i++ {
		id := fmt.Sprintf("CAC-PW-001-%03d", i)
		items = append(items, map[string]any{"id": id, "filename": id + ".jpg", "title": "Demo", "status": "produced"})
		draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{uint8(i * 10), 120, 120, 255}), image.Point{}, draw.Src)
		jpg, err := encode(im)
		check(t, err)
		put(t, o.Source, id+".jpg", jpg)
	}
	data, err := json.Marshal(map[string]any{"collection_id": collectionID, "assets": items})
	check(t, err)
	for _, name := range files[1:3] {
		put(t, o.Source, name, data)
	}
	return o
}
func get(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	check(t, err)
	return b
}
func TestRelease(t *testing.T) {
	p := policy{16, 24}
	if os.Getenv("FULL_WALLPAPER_TEST") == "1" {
		p = policy{160, 240}
	}
	o := fixture(t, p.minimum)
	var out bytes.Buffer
	check(t, run(o, &out, p))
	fields := strings.Fields(out.String())
	key := fields[len(fields)-1]
	dir := filepath.Join(o.Data, "review-"+key)
	if !bytes.Contains(get(t, filepath.Join(dir, "metadata", files[0])), []byte("keep")) {
		t.Fatal("lost extension")
	}
	sum := digest(get(t, filepath.Join(o.Source, "CAC-PW-001-001.jpg")))
	master := filepath.Join(o.Data, "originals", sum[:2], sum)
	before, err := os.Stat(master)
	check(t, err)
	path := filepath.Join(o.Data, collectionID+"-"+key+".zip")
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("premature ZIP")
	}
	o.Approve = key
	check(t, run(o, io.Discard, p))
	z, err := zip.OpenReader(path)
	check(t, err)
	defer z.Close()
	if len(z.File) != 23 {
		t.Fatal(len(z.File))
	}
	for i, f := range z.File {
		name := fmt.Sprintf("Wallpapers/CAC-PW-001-%03d.jpg", i+1)
		if i >= 20 {
			name = []string{"README.txt", "LICENSE.txt", "Collection-Preview.jpg"}[i-20]
		}
		if f.Name != name {
			t.Fatal(f.Name)
		}
		r, err := f.Open()
		check(t, err)
		data, err := io.ReadAll(r)
		check(t, err)
		r.Close()
		if i == 20 || i == 21 {
			if string(data) != name {
				t.Fatal(name)
			}
			continue
		}
		im, err := jpeg.Decode(bytes.NewReader(data))
		check(t, err)
		if i < 20 {
			if im.Bounds() != image.Rect(0, 0, p.minimum*9, p.minimum*20) {
				t.Fatal(im.Bounds())
			}
			if i == 0 && im.At(0, 0) != im.At(im.Bounds().Dx()/2, im.Bounds().Dy()-30) {
				t.Fatal("paid image modified")
			}
		} else {
			if im.Bounds() != image.Rect(0, 0, 640, 360) {
				t.Fatal(im.Bounds())
			}
			_, green, _, _ := im.At(194, 302).RGBA()
			if green > 5000 {
				t.Fatal("missing watermark background")
			}
		}
	}
	check(t, run(o, io.Discard, p))
	after, err := os.Stat(master)
	check(t, err)
	if !os.SameFile(before, after) || before.ModTime() != after.ModTime() || digest(get(t, master)) != sum {
		t.Fatal("master replaced")
	}
	put(t, dir, "cover.jpg", []byte("tampered"))
	if run(o, io.Discard, p) == nil {
		t.Fatal("accepted altered review")
	}
}

func TestGeometry(t *testing.T) {
	p := policy{160, 240}
	for _, tc := range []struct {
		w, h     int
		crop, up bool
		want     int
	}{
		{1440, 3200, false, false, 160}, {1440, 3200, false, true, 240}, {1439, 3200, true, true, 0},
		{1800, 3200, false, false, 0}, {1800, 3200, true, false, 160}, {2700, 6000, false, false, 240},
	} {
		r, n, err := p.geometry(image.Rect(0, 0, tc.w, tc.h), entry{CropApproved: tc.crop, UpscaleApproved: tc.up})
		if n != tc.want || (err != nil) != (tc.want == 0) || err == nil && r.Dx()*20 != r.Dy()*9 {
			t.Errorf("%v: %v %d %v", tc, r, n, err)
		}
	}
}

func TestInputs(t *testing.T) {
	p := policy{16, 24}
	o := fixture(t, 16)
	o.Dry = true
	check(t, run(o, io.Discard, p))
	if _, err := os.Stat(o.Data); !os.IsNotExist(err) {
		t.Fatal("dry run wrote data")
	}
	first := "CAC-PW-001-001.jpg"
	original := get(t, filepath.Join(o.Source, first))
	reject := func(want string) {
		t.Helper()
		if err := run(o, io.Discard, p); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected %s, got %v", want, err)
		}
	}
	o.Approve = "wrong"
	reject("approval")
	o.Approve = ""
	put(t, o.Source, first, get(t, filepath.Join(o.Source, "CAC-PW-001-002.jpg")))
	reject("duplicate")
	put(t, o.Source, first, original[:len(original)/2])
	reject("portrait")
	for _, marker := range []byte{0xe1, 0xe2} {
		tagged := append([]byte{255, 216, 255, marker, 0, 2}, original[2:]...)
		put(t, o.Source, first, tagged)
		reject("portrait")
	}
	check(t, os.Remove(filepath.Join(o.Source, first)))
	reject("missing")
	check(t, os.Symlink("CAC-PW-001-002.jpg", filepath.Join(o.Source, first)))
	reject("unsafe")
	manifest := get(t, filepath.Join(o.Source, files[1]))
	put(t, o.Source, files[1], bytes.Replace(manifest, []byte("produced"), []byte("planned"), 1))
	reject("planned")
	o.ImportOnly = true
	check(t, run(o, io.Discard, p))
	put(t, o.Source, files[1], bytes.Replace(manifest, []byte(first), []byte("../file"), 1))
	reject("slot")
	put(t, o.Source, files[1], append([]byte(`{"schema_version":2,`), manifest[1:]...))
	reject("invalid")
	put(t, o.Source, files[1], append([]byte(`{"api_key":"fake",`), manifest[1:]...))
	reject("sensitive")
}
