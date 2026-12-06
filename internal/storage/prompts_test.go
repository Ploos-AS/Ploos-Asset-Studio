package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/prompt"
	_ "modernc.org/sqlite"
)

func TestPromptLibrary(t *testing.T) {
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
	p := prompt.Revision{ID: "synthetic", Revision: 1, Title: "Synthetic", Text: "Draw a circle", CreatedAt: time.Now().UTC()}
	if err := r.AppendPrompt(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := r.AppendPrompt(ctx, p); err == nil {
		t.Fatal("duplicate revision accepted")
	}
	p.Revision = 3
	if err := r.AppendPrompt(ctx, p); err == nil {
		t.Fatal("revision gap accepted")
	}
	p.Revision = 2
	p.Text = "Draw a square"
	if err := r.AppendPrompt(ctx, p); err != nil {
		t.Fatal(err)
	}
	got, err := r.GetPrompt(ctx, p.ID, 1)
	if err != nil || got.Text != "Draw a circle" {
		t.Fatalf("original revision lost: %+v %v", got, err)
	}
	got, err = r.GetPrompt(ctx, p.ID, 2)
	if err != nil || got.Text != p.Text {
		t.Fatalf("new revision missing: %+v %v", got, err)
	}
}
