package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/rights"
	_ "modernc.org/sqlite"
)

func TestEvidenceRegistry(t *testing.T) {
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
	e := rights.Evidence{ID: "e1", Kind: "license", Title: "Synthetic license", SHA256: strings.Repeat("a", 64), CapturedAt: time.Now().UTC()}
	if err := r.CreateEvidence(ctx, e); err != nil {
		t.Fatal(err)
	}
	if err := r.CreateEvidence(ctx, e); err == nil {
		t.Fatal("duplicate evidence accepted")
	}
	got, err := r.GetEvidence(ctx, e.ID)
	if err != nil || got.SHA256 != e.SHA256 {
		t.Fatalf("unexpected evidence: %+v %v", got, err)
	}
	e.ID = "e2"
	e.SHA256 = "invalid"
	if err := r.CreateEvidence(ctx, e); err == nil {
		t.Fatal("invalid digest accepted")
	}
}
