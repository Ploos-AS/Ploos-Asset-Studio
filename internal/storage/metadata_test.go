package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
	_ "modernc.org/sqlite"
)

func TestUpdateMetadata(t *testing.T) {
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
	m := asset.Manifest{SchemaVersion: 1, ID: "a1", Title: "Original", Brand: "Synthetic", Versions: []asset.Version{{ID: "v1", SHA256: strings.Repeat("a", 64), ImportedAt: time.Now().UTC(), Provenance: asset.Provenance{Source: "unknown"}}}}
	if err := r.Create(ctx, m); err != nil {
		t.Fatal(err)
	}
	_, err = r.UpdateMetadata(ctx, m.ID, Metadata{Title: " Updated ", Collections: []string{"Golf", "Mascots"}, Tags: []string{" Golf ", "golf"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Updated" || got.Brand != m.Brand || !reflect.DeepEqual(got.Versions, m.Versions) || !reflect.DeepEqual(got.Collections, []string{"Golf", "Mascots"}) || !reflect.DeepEqual(got.Tags, []string{"Golf"}) {
		t.Fatalf("unexpected metadata: %+v", got)
	}
	if _, err := r.UpdateMetadata(ctx, m.ID, Metadata{Title: " "}); err == nil {
		t.Fatal("blank title accepted")
	}
	if _, err := r.UpdateMetadata(ctx, m.ID, Metadata{Title: "Valid", Tags: []string{" "}}); err == nil {
		t.Fatal("blank tag accepted")
	}
}
