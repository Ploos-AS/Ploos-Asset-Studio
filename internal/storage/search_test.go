package storage

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
	_ "modernc.org/sqlite"
)

func TestAssetSearch(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := Initialize(ctx, db); err != nil {
		t.Fatal(err)
	}
	r := NewRepository(db)
	for _, id := range []string{"a1", "a2"} {
		m := asset.Manifest{SchemaVersion: 1, ID: id, Title: "Golf 100%", Brand: id, Tags: []string{"sport"}, Collections: []string{"summer"}, Versions: []asset.Version{{ID: "v1", SHA256: strings.Repeat("a", 64), ImportedAt: time.Now().UTC(), Provenance: asset.Provenance{Source: "ai-generated", Tool: "Synthetic"}}}}
		if err := r.Create(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	f := asset.Search{Query: "100%", Brand: "A2", Tag: "sport", Collection: "summer", Source: "ai-generated", Tool: "synthetic"}
	items, err := r.Search(ctx, f, "", 10)
	if err != nil || len(items) != 1 || items[0].ID != "a2" {
		t.Fatalf("unexpected search result: %+v %v", items, err)
	}
	items, err = r.Search(ctx, f, "a2", 10)
	if err != nil || len(items) != 0 {
		t.Fatalf("cursor failed: %+v %v", items, err)
	}
}
