package storage

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
	_ "modernc.org/sqlite"
)

func TestListingRevisions(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Initialize(ctx, db); err != nil {
		t.Fatal(err)
	}
	r := NewRepository(db)
	now := time.Now().UTC()
	hash := strings.Repeat("a", 64)
	m := asset.Manifest{SchemaVersion: 1, ID: "a1", Title: "Synthetic", Versions: []asset.Version{{ID: "v1", SHA256: hash, ImportedAt: now, Provenance: asset.Provenance{Source: "unknown"}}}}
	if err := r.Create(ctx, m); err != nil {
		t.Fatal(err)
	}
	v := listing.Revision{ID: "l1", Revision: 1, AssetID: "a1", VersionID: "v1", SHA256: hash, BrandID: "synthetic", Destination: "spreadshop", Locale: "nb-NO", Title: "Original", CreatedAt: now}
	if err := r.AppendListing(ctx, v); err != nil {
		t.Fatal(err)
	}
	v.Revision = 2
	v.Locale = "en-US"
	if err := r.AppendListing(ctx, v); err == nil {
		t.Fatal("scope change accepted")
	}
	v.Locale = "nb-NO"
	v.Title = "Updated"
	if err := r.AppendListing(ctx, v); err != nil {
		t.Fatal(err)
	}
	got, err := r.GetListing(ctx, v.ID, 1)
	if err != nil || got.Title != "Original" {
		t.Fatalf("original lost: %+v %v", got, err)
	}
	v.Revision = 3
	v.SHA256 = strings.Repeat("b", 64)
	if err := r.AppendListing(ctx, v); err == nil {
		t.Fatal("wrong digest accepted")
	}
}
