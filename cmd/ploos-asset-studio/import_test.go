package main

import (
	"context"
	"database/sql"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/storage"
)

func TestImportImage(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "data")
	path := filepath.Join(dir, "image.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 4, 3))); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := importImage([]string{"--data", root, path}); err == nil {
		t.Fatal("invalid metadata accepted")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("invalid metadata created data directory: %v", err)
	}
	args := []string{"--data", root, "--id", "a1", "--title", "Synthetic", path}
	if err := importImage(args); err != nil {
		t.Fatal(err)
	}
	if err := importImage(args); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "assets.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	m, err := storage.NewRepository(db).Get(context.Background(), "a1")
	if err != nil {
		t.Fatal(err)
	}
	if m.Title != "Synthetic" || len(m.Versions) != 1 {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	digest := m.Versions[0].SHA256
	if _, err := os.Stat(filepath.Join(root, "originals", digest[:2], digest)); err != nil {
		t.Fatal(err)
	}
}
