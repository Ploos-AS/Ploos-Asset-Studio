package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/server"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/storage"
)

func TestRuntimeDatabase(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := openRuntimeDatabase(root); err == nil {
		t.Fatal("missing database accepted")
	}
	path := filepath.Join(root, "assets.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	db, err := openRuntimeDatabase(root)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := storage.NewRepository(db)
	m := asset.Manifest{SchemaVersion: 1, ID: "a1", Title: "Synthetic", Versions: []asset.Version{{ID: "v1", SHA256: strings.Repeat("a", 64), ImportedAt: time.Now().UTC(), Provenance: asset.Provenance{Source: "unknown"}}}}
	if err := repo.Create(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	server.AssetHandler(repo).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/assets/a1", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Synthetic") {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if other, err := openRuntimeDatabase(root); err == nil {
		other.Close()
		t.Fatal("non-private database accepted")
	}
}
