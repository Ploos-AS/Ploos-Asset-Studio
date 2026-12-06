package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/rights"
	_ "modernc.org/sqlite"
)

func TestRightsRegistry(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "assets.db"))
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
	s := rights.Scope{AssetID: "a1", VersionID: "v1", SHA256: hash, Use: "merchandise", Destination: "synthetic", Territory: "NO"}
	review := rights.Review{ID: "r1", AssetID: s.AssetID, VersionID: s.VersionID, SHA256: hash, Use: s.Use, Destination: s.Destination, Territory: s.Territory, Assessment: "permitted", Decision: "approved", EvidenceRef: "e1", Reviewer: "synthetic", ReviewedAt: now}
	if err := r.AppendReview(ctx, review); err != nil {
		t.Fatal(err)
	}
	if err := r.AppendReview(ctx, review); err == nil {
		t.Fatal("duplicate review accepted")
	}
	got, err := r.CurrentReview(ctx, s)
	if err != nil || !got.Allows(s, now) {
		t.Fatalf("approval missing: %v", err)
	}
	review.ID = "r2"
	review.Decision = "revoked"
	if err := r.AppendReview(ctx, review); err != nil {
		t.Fatal(err)
	}
	got, err = r.CurrentReview(ctx, s)
	if err != nil || got.ID != "r2" || got.Allows(s, now) {
		t.Fatalf("revocation not resolved: %v", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM rights_reviews").Scan(&count); err != nil || count != 2 {
		t.Fatalf("history missing: %d %v", count, err)
	}
	review.ID = "r3"
	review.SHA256 = strings.Repeat("b", 64)
	if err := r.AppendReview(ctx, review); err == nil {
		t.Fatal("mismatched digest accepted")
	}
}
