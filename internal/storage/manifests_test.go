package storage

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
	_ "modernc.org/sqlite"
)

func TestRepository(t *testing.T) {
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
	m := asset.Manifest{SchemaVersion: 1, ID: "a1", Title: "Synthetic", Versions: []asset.Version{{ID: "v1", SHA256: strings.Repeat("a", 64), ImportedAt: time.Now().UTC(), Provenance: asset.Provenance{Source: "unknown"}}}}
	if err := r.Create(ctx, m); err != nil {
		t.Fatal(err)
	}
	if r.Create(ctx, m) == nil {
		t.Fatal("duplicate accepted")
	}
	got, err := r.Get(ctx, m.ID)
	if err != nil || got.Title != m.Title {
		t.Fatalf("get: %v, %v", got, err)
	}
	if _, err := r.Get(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing: %v", err)
	}
	m.ID = "a2"
	if err := r.Create(ctx, m); err != nil {
		t.Fatal(err)
	}
	page, err := r.List(ctx, "a1", 1)
	if err != nil || len(page) != 1 || page[0].ID != "a2" {
		t.Fatalf("page: %v, %v", page, err)
	}
	m.ID = ""
	if r.Create(ctx, m) == nil {
		t.Fatal("invalid manifest accepted")
	}
	if _, err := r.List(ctx, "", 101); err == nil {
		t.Fatal("invalid limit accepted")
	}
}
