package storage

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestSQLiteMigration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "assets.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Initialize(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO asset_manifests VALUES (?, ?)", "a1", "{}"); err != nil {
		t.Fatal(err)
	}
	if err := Initialize(ctx, db); err != nil {
		t.Fatalf("repeat migration: %v", err)
	}
	for _, tc := range []struct {
		name, id, manifest string
		code               int
	}{
		{"duplicate ID", "a1", "{}", sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY},
		{"invalid JSON", "a2", "invalid", sqlite3.SQLITE_CONSTRAINT_CHECK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.ExecContext(ctx, "INSERT INTO asset_manifests VALUES (?, ?)", tc.id, tc.manifest)
			var sqliteErr *sqlite.Error
			if !errors.As(err, &sqliteErr) || sqliteErr.Code() != tc.code {
				t.Fatalf("insert error = %v, want SQLite error code %d", err, tc.code)
			}
		})
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	checkSchemaVersion(t, reopened, 1)
	if err := Initialize(ctx, reopened); err != nil {
		t.Fatalf("migration after reopening: %v", err)
	}
	var manifest string
	if err := reopened.QueryRowContext(ctx, "SELECT manifest FROM asset_manifests WHERE id = ?", "a1").Scan(&manifest); err != nil || manifest != "{}" {
		t.Fatalf("persisted manifest: %q, %v", manifest, err)
	}
	if _, err := reopened.ExecContext(ctx, "PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	if err := Initialize(ctx, reopened); err == nil || err.Error() != "unsupported database schema version 99" {
		t.Fatalf("migration error = %v, want unsupported schema version 99", err)
	}
	checkSchemaVersion(t, reopened, 99)
}

func checkSchemaVersion(t *testing.T, db *sql.DB, want int) {
	t.Helper()
	var version int
	if err := db.QueryRowContext(context.Background(), "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("read schema version: %v", err)
	}
	if version != want {
		t.Fatalf("schema version = %d, want %d", version, want)
	}
}
