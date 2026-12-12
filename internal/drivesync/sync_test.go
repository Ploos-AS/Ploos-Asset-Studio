package drivesync

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/drive"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/wallpaper"
)

type remote struct {
	files   map[string][]drive.File
	data    map[string][]byte
	creates int
	fail    string
}

func (r *remote) add(parent, name string, b []byte) drive.File {
	f := drive.File{ID: fmt.Sprintf("file%d", len(r.data)), Name: name, SHA: sum(b), Size: int64(len(b))}
	r.files[parent] = append(r.files[parent], f)
	r.data[f.ID] = b
	return f
}
func (r *remote) List(ctx context.Context, p string) ([]drive.File, error) {
	return r.files[p], ctx.Err()
}
func (r *remote) Download(ctx context.Context, f drive.File, max int64) ([]byte, error) {
	if f.Name == r.fail {
		return nil, context.Canceled
	}
	return r.data[f.ID], ctx.Err()
}
func (r *remote) Create(ctx context.Context, parent, name string, src io.ReaderAt, size int64, sha string) (drive.File, error) {
	b := make([]byte, size)
	if _, err := src.ReadAt(b, 0); err != nil {
		return drive.File{}, err
	}
	r.creates++
	return r.add(parent, name, b), nil
}
func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func fixture(t *testing.T, base, brand string, count, w, h int) (Sync, *remote, string) {
	t.Helper()
	m := Mapping{collection.Identity{Brand: brand, ID: brand + "-PW-01"}, brand + "meta", brand + "masters", brand + "paid", brand + "pre", brand + "market", brand + "zip"}
	r := &remote{files: map[string][]drive.File{}, data: map[string][]byte{}}
	r.add(m.Metadata, "collection.json", fmt.Appendf(nil, `{"schema_version":2,"id":"%s","brand":"%s","title":"Test","count":%d,"status":"produced","target_pixels":[%d,%d],"minimum_pixels":[%d,%d],"format":"JPEG","color_space":"sRGB","watermark_preview":"%s.example","watermark_delivery":false,"previews":{"cover":[400,360],"thumbnail":[360,360],"pinterest":[360,540]}}`, m.ID, brand, count, w*2, h*2, w, h, brand))
	var items []map[string]any
	for i := 1; i <= count; i++ {
		id := fmt.Sprintf("%s-%03d", m.ID, i)
		items = append(items, map[string]any{"id": id, "filename": id + ".jpg", "status": "produced", "title": "Title", "upscale_approved": true})
		im := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{uint8(i * 40), 120, 140, 255}), image.Point{}, draw.Src)
		var buf bytes.Buffer
		check(t, jpeg.Encode(&buf, im, nil))
		r.add(m.Masters, id+".jpg", buf.Bytes())
	}
	a, err := json.Marshal(map[string]any{"collection_id": m.ID, "assets": items})
	check(t, err)
	for _, name := range []string{"manifest.json", "production-plan.json"} {
		r.add(m.Metadata, name, a)
	}
	r.add(m.Metadata, "gumroad.json", fmt.Appendf(nil, `{"collection_id":"%s","price_cents":%d,"currency":"USD","published":false}`, m.ID, 100*count))
	for _, name := range []string{"LICENSE.txt", "README.txt"} {
		r.add(m.Metadata, name, []byte(brand))
	}
	return Sync{API: r, Map: m, Data: base, Out: io.Discard}, r, filepath.Join(base, "drive", m.Namespace())
}

func review(t *testing.T, s Sync, src string) string {
	var buf bytes.Buffer
	check(t, wallpaper.Run(wallpaper.Options{Source: src, Data: s.Data}, &buf))
	fields := strings.Fields(buf.String())
	return fields[len(fields)-1]
}
func release(t *testing.T, s Sync, src, key string) {
	check(t, wallpaper.Run(wallpaper.Options{Source: src, Data: s.Data, Approve: key}, io.Discard))
}
func TestMultiBrand(t *testing.T) {
	base := filepath.Join(t.TempDir(), "data")
	ctx := t.Context()
	var previous string
	for _, tc := range []struct {
		brand   string
		n, w, h int
	}{{"FOO", 2, 180, 320}, {"BAR", 3, 200, 400}} {
		s, r, src := fixture(t, base, tc.brand, tc.n, tc.w, tc.h)
		s.Dry = true
		check(t, s.Pull(ctx))
		if _, err := os.Stat(src); !os.IsNotExist(err) {
			t.Fatal("dry mutation")
		}
		s.Dry = false
		check(t, s.Pull(ctx))
		check(t, s.Pull(ctx))
		key := review(t, s, src)
		groups := []string{"Wallpapers", "Previews", "Marketing", "Distribution"}
		if s.Push(ctx, src, key, groups) == nil {
			t.Fatal("unapproved release")
		}
		release(t, s, src, key)
		release(t, s, src, key)
		if previous != "" && s.Push(ctx, src, previous, groups) == nil {
			t.Fatal("cross approval")
		}
		previous = key
		s.Dry = true
		check(t, s.Push(ctx, src, key, groups))
		if r.creates != 0 {
			t.Fatal("dry upload")
		}
		s.Dry = false
		check(t, s.Push(ctx, src, key, []string{"Distribution"}))
		if r.creates != 1 || len(r.files[s.Map.Distribution]) != 1 {
			t.Fatal("selection")
		}
		zdata := r.data[r.files[s.Map.Distribution][0].ID]
		z, err := zip.NewReader(bytes.NewReader(zdata), int64(len(zdata)))
		check(t, err)
		if len(z.File) != tc.n+3 || z.File[0].Name != "Wallpapers/"+s.Map.ID+"-001.jpg" {
			t.Fatal("archive membership")
		}
		check(t, s.Push(ctx, src, key, groups))
		check(t, s.Push(ctx, src, key, groups))
		if r.creates != tc.n+4 {
			t.Fatal("idempotence", r.creates)
		}
		img, err := jpeg.Decode(bytes.NewReader(r.data[r.files[s.Map.Wallpapers][0].ID]))
		check(t, err)
		if img.Bounds() != image.Rect(0, 0, tc.w*2, tc.h*2) {
			t.Fatal(img.Bounds())
		}
		r.files[s.Map.Previews][0].SHA = "changed"
		if s.Push(ctx, src, key, groups) == nil {
			t.Fatal("remote conflict")
		}
		p := filepath.Join(src, "gumroad.json")
		b, err := os.ReadFile(p)
		check(t, err)
		check(t, os.WriteFile(p, append(b, ' '), 0600))
		if s.Pull(ctx) == nil || s.Push(ctx, src, key, []string{"Distribution"}) == nil {
			t.Fatal("local change accepted")
		}
	}
}

func TestPullConflicts(t *testing.T) {
	base := filepath.Join(t.TempDir(), "private")
	s, r, src := fixture(t, base, "FOO", 2, 180, 320)
	ctx := t.Context()
	s.Dry = true
	check(t, s.Pull(ctx))
	if _, err := os.Stat(base); !os.IsNotExist(err) {
		t.Fatal("dry workspace created")
	}
	s.Dry = false
	masters := r.files[s.Map.Masters]
	r.files[s.Map.Masters] = masters[:1]
	if s.Pull(ctx) == nil {
		t.Fatal("missing")
	}
	r.files[s.Map.Masters] = append(masters, masters[0])
	if s.Pull(ctx) == nil {
		t.Fatal("duplicate")
	}
	r.files[s.Map.Masters] = masters
	r.fail = masters[1].Name
	if err := s.Pull(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("partial pull exposed")
	}
	r.fail = ""
	masters[1].SHA = "bad"
	if s.Pull(ctx) == nil {
		t.Fatal("integrity")
	}
	masters[1].SHA = sum(r.data[masters[1].ID])
	check(t, s.Pull(ctx))
	foreign, _, _ := fixture(t, base, "BAR", 1, 180, 320)
	foreign.Map.Marketing = s.Map.Masters
	if foreign.Pull(ctx) == nil {
		t.Fatal("folder reused")
	}
	masters[1].ID = "replacement"
	if s.Pull(ctx) == nil {
		t.Fatal("remote replacement")
	}
}

func TestUnsafeMappings(t *testing.T) {
	s, _, _ := fixture(t, t.TempDir(), "FOO", 1, 180, 320)
	b, _ := json.Marshal(s.Map)
	if _, err := Parse(b); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"../foo", "FOO-/../A", "BAR-PW-01", "foo-pw-01", "FOO-", "FOO-A\\B"} {
		if _, err := Parse(bytes.ReplaceAll(b, []byte(s.Map.ID), []byte(bad))); err == nil {
			t.Fatal(bad)
		}
	}
	s.Map.Marketing = s.Map.Masters
	b, _ = json.Marshal(s.Map)
	if _, err := Parse(b); err == nil {
		t.Fatal("overlap")
	}
}

func TestProfilesAndIsolation(t *testing.T) {
	base := filepath.Join(t.TempDir(), "data")
	s, r, src := fixture(t, base, "FOO", 2, 180, 320)
	f := &r.files[s.Map.Metadata][0]
	original := r.data[f.ID]
	replace := func(b []byte) { r.data[f.ID] = b; f.Size = int64(len(b)); f.SHA = sum(b) }
	for _, pair := range [][2]string{
		{"FOO-PW-01", "../escape"}, {"FOO-PW-01", "BAR-PW-01"}, {"[180,320]", "[180,321]"},
		{"[360,640]", "[18000,32000]"}, {"FOO.example", ""}, {"FOO.example", "ya29.fake"},
		{`"schema_version":2`, `"schema_version":3`}, {`"count":2`, `"count":101`},
	} {
		replace(bytes.Replace(original, []byte(pair[0]), []byte(pair[1]), 1))
		if s.Pull(t.Context()) == nil {
			t.Fatal(pair)
		}
	}
	replace(original)
	check(t, s.Pull(t.Context()))
	key := review(t, s, src)
	release(t, s, src, key)
	r.add(s.Map.Marketing, "FOO-PW-01-OTHER-thumbnail.jpg", []byte("other"))
	if s.Push(t.Context(), src, key, []string{"Wallpapers", "Marketing"}) == nil || r.creates != 0 {
		t.Fatal("partial or foreign push")
	}
	delete(r.files, s.Map.Marketing)
	path := filepath.Join(base, "collections", s.Map.Namespace(), s.Map.ID+"-"+key+".zip")
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	check(t, err)
	_, err = file.WriteString("extra")
	check(t, err)
	check(t, file.Close())
	if s.Push(t.Context(), src, key, []string{"Previews"}) == nil || r.creates != 0 {
		t.Fatal("tampered ZIP accepted")
	}
}

func TestSymlinkBoundary(t *testing.T) {
	base := filepath.Join(t.TempDir(), "private")
	check(t, os.Mkdir(base, 0700))
	other := t.TempDir()
	check(t, os.Symlink(other, filepath.Join(base, "drive")))
	s, _, _ := fixture(t, base, "FOO", 1, 180, 320)
	if s.Pull(t.Context()) == nil {
		t.Fatal("followed workspace symlink")
	}
	entries, err := os.ReadDir(other)
	check(t, err)
	if len(entries) > 0 {
		t.Fatal("escaped workspace")
	}
}
