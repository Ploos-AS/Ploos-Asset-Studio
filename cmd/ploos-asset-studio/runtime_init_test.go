package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFreshRuntimeDatabase(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	db, err := openRuntimeDatabase(root)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 8 {
		t.Fatalf("schema version %d: %v", version, err)
	}
	info, err := os.Stat(filepath.Join(root, "assets.db"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatal("database is not private")
	}
}
