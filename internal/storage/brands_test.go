package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/brand"
	_ "modernc.org/sqlite"
)

func TestBrandRegistry(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "assets.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		"CREATE TABLE asset_manifests (id TEXT PRIMARY KEY NOT NULL, manifest TEXT NOT NULL CHECK(json_valid(manifest)))",
		"INSERT INTO asset_manifests VALUES ('legacy', '{}')",
		"PRAGMA user_version = 1",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := Initialize(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM asset_manifests WHERE id = 'legacy'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("legacy row lost: %d %v", count, err)
	}
	r := NewRepository(db)
	p := brand.Profile{ID: "synthetic", Name: "Synthetic"}
	if err := r.CreateBrand(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := r.CreateBrand(ctx, p); err == nil {
		t.Fatal("duplicate accepted")
	}
	p.Name = "Renamed"
	p.Archived = true
	if err := r.UpdateBrand(ctx, p); err != nil {
		t.Fatal(err)
	}
	got, err := r.GetBrand(ctx, p.ID)
	if err != nil || !got.Archived || got.Name != p.Name {
		t.Fatalf("unexpected profile: %+v %v", got, err)
	}
	list, err := r.ListBrands(ctx, "", 10)
	if err != nil || len(list) != 1 || list[0].ID != p.ID {
		t.Fatalf("unexpected list: %+v %v", list, err)
	}
}
