//go:build sqliteintegration

package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSQLiteMigration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "assets.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i := 0; i < 2; i++ {
		if err := Initialize(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO asset_manifests VALUES (?, ?)", "a1", "{}"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO asset_manifests VALUES (?, ?)", "a1", "{}"); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO asset_manifests VALUES (?, ?)", "a2", "invalid"); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var manifest string
	if err := reopened.QueryRowContext(ctx, "SELECT manifest FROM asset_manifests WHERE id = ?", "a1").Scan(&manifest); err != nil || manifest != "{}" {
		t.Fatalf("persisted manifest: %q, %v", manifest, err)
	}
	if _, err := reopened.ExecContext(ctx, "PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	if Initialize(ctx, reopened) == nil {
		t.Fatal("unsupported schema accepted")
	}
}
