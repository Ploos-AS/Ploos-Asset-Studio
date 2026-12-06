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

func TestAppendVersion(t *testing.T) {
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
	v := asset.Version{ID: "v1", SHA256: strings.Repeat("a", 64), ImportedAt: time.Now().UTC(), Provenance: asset.Provenance{Source: "unknown"}}
	m := asset.Manifest{SchemaVersion: 1, ID: "a1", Title: "Synthetic", Versions: []asset.Version{v}}
	if err := r.Create(ctx, m); err != nil {
		t.Fatal(err)
	}
	next := v
	next.ID = "v2"
	next.ParentID = "missing"
	if err := r.AppendVersion(ctx, m.ID, next); err == nil {
		t.Fatal("unknown parent accepted")
	}
	next.ParentID = "v1"
	next.SHA256 = strings.Repeat("b", 64)
	if err := r.AppendVersion(ctx, m.ID, next); err != nil {
		t.Fatal(err)
	}
	if err := r.AppendVersion(ctx, m.ID, next); err == nil {
		t.Fatal("duplicate version accepted")
	}
	got, err := r.Get(ctx, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Versions, []asset.Version{v, next}) {
		t.Fatalf("unexpected lineage: %+v", got.Versions)
	}
}
