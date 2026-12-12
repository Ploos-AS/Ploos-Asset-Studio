package gumroad

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/wallpaper"
)

type fake struct {
	caps          Capabilities
	account       Account
	product       Snapshot
	writes        int
	fail, corrupt bool
}

func (f *fake) Capabilities() Capabilities                         { return f.caps }
func (f *fake) Account(context.Context) (Account, error)           { return f.account, nil }
func (f *fake) Products(context.Context) ([]Snapshot, error)       { return []Snapshot{f.product}, nil }
func (f *fake) Get(_ context.Context, id string) (Snapshot, error) { return f.product, nil }
func (f *fake) Create(_ context.Context, l Listing) (string, error) {
	f.writes++
	f.product = Snapshot{Listing: l, ID: "draft"}
	if f.fail {
		return "", errors.New("Bearer leaked https://secret")
	}
	return "draft", nil
}
func (f *fake) Update(_ context.Context, id string, l Listing) error {
	f.writes++
	f.product.Listing = l
	if f.fail {
		return errors.New("sensitive error")
	}
	return nil
}
func (f *fake) Upload(_ context.Context, id, kind string, ref Reference, r io.Reader, size int64) error {
	f.writes++
	h := sha256.New()
	n, err := io.Copy(h, r)
	if err != nil || n != size || fmt.Sprintf("%x", h.Sum(nil)) != ref.SHA {
		return errors.New("incorrect bytes")
	}
	if f.corrupt {
		ref.SHA = "wrong"
	}
	switch kind {
	case "delivery":
		f.product.ZIP = ref
		f.product.Files++
	case "cover":
		f.product.Cover = ref
		f.product.Covers++
	default:
		panic("unexpected transfer")
	}
	return nil
}
func (f *fake) Publish(context.Context, string) error {
	f.writes++
	f.product.Published = true
	return nil
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func fixture(t *testing.T) (Command, *fake) {
	t.Helper()
	src := t.TempDir()
	base := filepath.Join(t.TempDir(), "private")
	put := func(name, s string) { must(t, os.WriteFile(filepath.Join(src, name), []byte(s), 0600)) }
	put("collection.json", `{"schema_version":2,"id":"ART-001","brand":"ART","title":"Rain","count":1,"status":"produced","target_pixels":[180,320],"minimum_pixels":[180,320],"format":"JPEG","color_space":"sRGB","watermark_preview":"Art Studio","watermark_delivery":false,"previews":{"cover":[360,360],"thumbnail":[360,360],"pinterest":[360,360]}}`)
	for _, name := range []string{"manifest.json", "production-plan.json"} {
		put(name, `{"collection_id":"ART-001","assets":[{"id":"ART-001-001","filename":"ART-001-001.jpg","title":"Rain","status":"produced"}]}`)
	}
	put("gumroad.json", `{"collection_id":"ART-001","currency":"usd","price_cents":199,"published":false}`)
	put("README.txt", "Read me")
	put("LICENSE.txt", "Personal use")
	var b bytes.Buffer
	must(t, jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 180, 320)), nil))
	put("ART-001-001.jpg", b.String())
	f := &fake{caps: Capabilities{true, true, true, true, true, true, true}, account: Account{"seller", true}}
	c := Config{Version: 1, Brand: "ART", Collection: "ART-001", Account: "seller", Listing: Listing{"Rain", "<p>Cool</p>", "One image", "design", []string{"rain", "blue"}, 199, "USD"}}
	return Command{Config: c, Source: src, Base: base, Out: io.Discard, Provider: f}, f
}
func qa(t *testing.T, c *Command) {
	t.Helper()
	var b bytes.Buffer
	o := wallpaper.Options{Source: c.Source, Data: c.Base}
	must(t, wallpaper.Run(o, &b))
	fields := strings.Fields(b.String())
	o.Approve = fields[len(fields)-1]
	c.Config.Release.Digest = o.Approve
	if _, err := resolve(c.Base, c.Source, c.Config); err == nil {
		t.Fatal("review without QA")
	}
	must(t, wallpaper.Run(o, io.Discard))
	a, err := resolve(c.Base, c.Source, c.Config)
	must(t, err)
	c.Config.Release = a.release
}
func preview(t *testing.T, c Command, action string) Command {
	t.Helper()
	var b bytes.Buffer
	c.Action = action
	c.Dry = true
	c.Out = &b
	must(t, c.Run(t.Context()))
	fields := strings.Fields(b.String())
	if fields[len(fields)-2] != "confirm" {
		t.Fatal(b.String())
	}
	c.Dry = false
	c.Confirm = fields[len(fields)-1]
	c.Out = io.Discard
	return c
}
func commit(t *testing.T, c Command, action string) {
	t.Helper()
	must(t, preview(t, c, action).Run(t.Context()))
}
func reject(t *testing.T, c Command, action string) {
	t.Helper()
	c.Action = action
	c.Dry = true
	if err := c.Run(t.Context()); err == nil {
		t.Fatalf("accepted %s", action)
	}
}
func TestLifecycle(t *testing.T) {
	c, f := fixture(t)
	create := preview(t, c, "create")
	if _, err := os.Stat(c.Base); !os.IsNotExist(err) || f.writes != 0 {
		t.Fatal("dry mutation")
	}
	must(t, create.Run(t.Context()))
	reject(t, c, "create")
	c.Config.Product = "draft"
	c.Config.Currency = "EUR"
	c.Config.Price = 299
	c.Config.Summary = "Updated"
	c.Config.Tags = []string{"autumn"}
	commit(t, c, "update")
	commit(t, c, "update")
	if f.writes != 2 || !match(f.product, c.Config) {
		t.Fatal("metadata")
	}
	reject(t, c, "delivery")
	qa(t, &c)
	commit(t, c, "delivery")
	commit(t, c, "cover")
	c.Action = "verify"
	must(t, c.Run(t.Context()))
	reject(t, c, "publish")
	f.account.Ready = false
	reject(t, c, "approve")
	f.account.Ready = true
	commit(t, c, "approve")
	publish := preview(t, c, "publish")
	f.product.Revision = "changed"
	if publish.Run(t.Context()) == nil {
		t.Fatal("stale publication")
	}
	reject(t, c, "publish")
	f.product.Revision = ""
	c.Config.Price++
	f.product.Price++
	reject(t, c, "publish")
	commit(t, c, "approve")
	c.Config.Title = "New"
	f.product.Title = "New"
	reject(t, c, "publish")
	commit(t, c, "approve")
	f.product.Cover.SHA = "bad"
	reject(t, c, "publish")
	f.product.Cover = c.Config.Release.Cover
	f.account.ID = "other"
	reject(t, c, "publish")
	f.account.ID = "seller"
	commit(t, c, "publish")
	if !f.product.Published || f.writes != 5 {
		t.Fatal(f.writes)
	}
	reject(t, c, "publish")
	reject(t, c, "update")
}
func TestBindingAndRecovery(t *testing.T) {
	c, f := fixture(t)
	f.fail = true
	cmd := preview(t, c, "create")
	if err := cmd.Run(t.Context()); err == nil || strings.Contains(err.Error(), "leaked") {
		t.Fatal(err)
	}
	reject(t, c, "create")
	reject(t, c, "reconcile")
	c.Config.Product = "draft"
	commit(t, c, "bind")
	commit(t, c, "bind")
	if f.writes != 1 {
		t.Fatal("duplicate create")
	}
	c.Config.Price++
	if preview(t, c, "update").Run(t.Context()) == nil {
		t.Fatal("ambiguous result")
	}
	reject(t, c, "update")
	commit(t, c, "reconcile")
	commit(t, c, "update")
	if f.writes != 2 {
		t.Fatal("retried update")
	}
	c.Config.Product = "wrong"
	reject(t, c, "bind")
}
func TestManualAndTampering(t *testing.T) {
	c, f := fixture(t)
	f.product = Snapshot{Listing: c.Config.Listing, ID: "draft"}
	reject(t, c, "create")
	c.Config.Product = "draft"
	commit(t, c, "bind")
	qa(t, &c)
	f.caps = Capabilities{}
	reject(t, c, "update")
	reject(t, c, "cover")
	reject(t, c, "delivery")
	f.product.Files = 1
	f.product.Covers = 1
	commit(t, c, "attest")
	reject(t, c, "verify")
	reject(t, c, "approve")
	reject(t, c, "publish")
	if f.writes != 0 {
		t.Fatal("manual fallback mutated provider")
	}
	c.Action = "handoff"
	c.Provider = nil
	must(t, c.Run(t.Context()))
	a, err := resolve(c.Base, c.Source, c.Config)
	must(t, err)
	must(t, os.WriteFile(a.zip.Path, []byte("changed"), 0600))
	if c.Run(t.Context()) == nil {
		t.Fatal("tamper")
	}
}
func TestIntegrity(t *testing.T) {
	c, f := fixture(t)
	commit(t, c, "create")
	qa(t, &c)
	f.corrupt = true
	if preview(t, c, "delivery").Run(t.Context()) == nil {
		t.Fatal("wrong digest accepted")
	}
	reject(t, c, "delivery")
	reject(t, c, "publish")
}
func TestPilot(t *testing.T) {
	c, _ := fixture(t)
	c.Config.Collection = pilot
	c.Config.Brand = "CAC"
	c.Config.Title = "Dark Tomorrow"
	c.Config.Price = 599
	if c.Config.validate() == nil {
		t.Fatal("unbound pilot")
	}
	c.Config.Product = pilotID
	b, _ := json.Marshal(c.Config)
	_, err := Parse(b)
	must(t, err)
	c.Config.Description = "Bearer fake"
	if c.Config.validate() == nil {
		t.Fatal("secret")
	}
}

func TestExistingPilotOnly(t *testing.T) {
	c, f := fixture(t)
	c.Config.Brand = "CAC"
	c.Config.Collection = pilot
	c.Config.Product = pilotID
	c.Config.Title = "Dark Tomorrow"
	c.Config.Price = 599
	put := func(name, s string) { must(t, os.WriteFile(filepath.Join(c.Source, name), []byte(s), 0600)) }
	put("collection.json", `{"schema_version":1,"brand":"Cacotopia","id":"CAC-PW-001","title":"Dark Tomorrow","status":"planned","count":20,"target_pixels":[2160,4800],"minimum_pixels":[1440,3200],"format":"JPEG","color_space":"sRGB","watermark_preview":"www.cacotopia.no","watermark_delivery":false}`)
	var items []map[string]string
	for i := 1; i <= 20; i++ {
		id := fmt.Sprintf("%s-%03d", pilot, i)
		items = append(items, map[string]string{"id": id, "filename": id + ".jpg", "title": "Art", "status": "planned"})
	}
	b, _ := json.Marshal(map[string]any{"collection_id": pilot, "assets": items})
	put("production-plan.json", string(b))
	put("manifest.json", string(b))
	put("gumroad.json", `{"collection_id":"CAC-PW-001","product_id":"ZYWL05RqeKFZfaKjb7WBhw==","price_cents":599,"currency":"usd","published":false}`)
	f.product = Snapshot{ID: pilotID, Listing: c.Config.Listing, URL: "wrong"}
	reject(t, c, "bind")
	f.product.URL = pilotURL
	reject(t, c, "create")
	commit(t, c, "bind")
	reject(t, c, "create")
	reject(t, c, "delivery")
	if f.writes != 0 {
		t.Fatal("touched pilot")
	}
}

func TestApprovalNeedsFreshRelease(t *testing.T) {
	c, f := fixture(t)
	commit(t, c, "create")
	qa(t, &c)
	commit(t, c, "delivery")
	commit(t, c, "cover")
	commit(t, c, "approve")
	publish := preview(t, c, "publish")
	must(t, os.WriteFile(filepath.Join(c.Source, "README.txt"), []byte("New instructions"), 0600))
	if publish.Run(t.Context()) == nil || f.product.Published {
		t.Fatal("changed release published")
	}
	qa(t, &c)
	f.product.ZIP = c.Config.Release.ZIP
	reject(t, c, "publish")
}
