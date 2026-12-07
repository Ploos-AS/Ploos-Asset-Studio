package storage

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/rights"
)

func TestExportWorkflow(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(root, "assets.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(Initialize(ctx, db))
	r := NewRepository(db)
	var original bytes.Buffer
	must(png.Encode(&original, image.NewNRGBA(image.Rect(0, 0, 2, 2))))
	b, err := blob.Import(root, bytes.NewReader(original.Bytes()))
	must(err)
	now := time.Now().UTC().Add(-time.Minute)
	must(r.Create(ctx, asset.Manifest{SchemaVersion: 1, ID: "a1", Title: "Synthetic", Versions: []asset.Version{{ID: "v1", SHA256: b.SHA256, ImportedAt: now, Provenance: asset.Provenance{Source: "human-created"}}}}))
	v := listing.Revision{ID: "l1", Revision: 1, AssetID: "a1", VersionID: "v1", SHA256: b.SHA256, BrandID: "brand", Destination: "shop", Locale: "en", Title: "Synthetic", CreatedAt: now}
	must(r.AppendListing(ctx, v))
	p := listing.ChannelProfile{ID: "shop", Revision: 1, Destination: "shop", Locales: []string{"en"}, MaxTitle: 100, MaxDescription: 1000, MaxTags: 10, MaxTagLength: 50, SourceURL: "https://example.invalid/rules", VerifiedAt: now, ReviewBy: now.Add(time.Hour)}
	must(r.AppendChannel(ctx, p))
	blocked := func(territory string) {
		t.Helper()
		data, err := r.ExportSnapshot(ctx, root, "l1", "shop", territory)
		if err == nil || len(data) != 0 {
			t.Fatal("unauthorized export returned data")
		}
	}
	blocked("NO")
	must(r.AppendListingReview(ctx, listing.Review{ID: "lr1", ListingID: "l1", ListingRevision: 1, ChannelID: "shop", ChannelRevision: 1, Decision: "approved", Reviewer: "local", ReviewedAt: now}))
	blocked("NO")
	rr := rights.Review{ID: "rr1", AssetID: "a1", VersionID: "v1", SHA256: b.SHA256, Use: "commercial", Destination: "shop", Territory: "NO", Assessment: "permitted", Decision: "approved", EvidenceRef: "e1", Reviewer: "local", ReviewedAt: now}
	if err := r.RecordRightsReview(ctx, root, rr); err == nil {
		t.Fatal("approval without evidence accepted")
	}
	e, err := r.ImportEvidence(ctx, root, rights.Evidence{ID: "e1", Kind: "license", Title: "Synthetic license", CapturedAt: now}, strings.NewReader("synthetic permission"))
	must(err)
	must(r.RecordRightsReview(ctx, root, rr))
	blocked("US")
	data, err := r.ExportSnapshot(ctx, root, "l1", "shop", "NO")
	must(err)
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	must(err)
	want := map[string]bool{"original.png": true, "listing.json": true, "listing.txt": true, "manifest.json": true}
	for _, f := range z.File {
		if !want[f.Name] {
			t.Fatalf("unexpected export entry %s", f.Name)
		}
		delete(want, f.Name)
	}
	if len(want) != 0 {
		t.Fatal("missing export entries", want)
	}
	path := filepath.Join(root, "evidence", e.SHA256[:2], e.SHA256)
	must(os.WriteFile(path, []byte("corrupt"), 0600))
	blocked("NO")
	must(os.WriteFile(path, []byte("synthetic permission"), 0600))
	rr.ID = "rr2"
	rr.Decision = "revoked"
	must(r.RecordRightsReview(ctx, root, rr))
	blocked("NO")
}
