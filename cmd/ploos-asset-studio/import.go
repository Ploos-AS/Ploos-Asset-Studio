package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/storage"
	_ "modernc.org/sqlite"
)

func importImage(args []string) error {
	flags := flag.NewFlagSet("import", flag.ContinueOnError)
	root := flags.String("data", "", "private data directory")
	id := flags.String("id", "", "asset ID")
	title := flags.String("title", "", "asset title")
	brand := flags.String("brand", "", "brand")
	source := flags.String("source", "unknown", "provenance source")
	tool := flags.String("tool", "", "creation tool")
	version := flags.String("version", "", "new derivative version ID")
	parent := flags.String("parent", "", "parent version ID")
	operation := flags.String("operation", "", "external processing operation")
	model := flags.String("model", "", "tool or model version")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *root == "" || flags.NArg() != 1 {
		return errors.New("import requires --data and one image path")
	}
	m := asset.Manifest{SchemaVersion: 1, ID: *id, Title: *title, Brand: *brand, Versions: []asset.Version{{ID: "v1", ImportedAt: time.Now().UTC(), Provenance: asset.Provenance{Source: *source, Tool: *tool}}}}
	m.Versions[0].SHA256 = strings.Repeat("0", 64)
	derivative := *version != "" || *parent != ""
	if derivative {
		if *version == "" || *parent == "" || strings.TrimSpace(*operation) == "" || *title != "" || *brand != "" {
			return errors.New("derivative requires --version, --parent and --operation; omit title and brand")
		}
	} else if err := m.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(*root, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(*root)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("data directory must be private")
	}
	dbPath := filepath.Join(*root, "assets.db")
	file, err := os.OpenFile(dbPath, os.O_CREATE|os.O_RDWR|os.O_EXCL, 0600)
	if err == nil {
		if err := file.Close(); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err = os.Lstat(dbPath)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return errors.New("database must be a private regular file")
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := context.Background()
	if err := storage.Initialize(ctx, db); err != nil {
		return err
	}
	repo := storage.NewRepository(db)
	v := m.Versions[0]
	v.Provenance.Model = *model
	v.Provenance.Operation = *operation
	if derivative {
		m, err = repo.Get(ctx, *id)
		if err != nil {
			return err
		}
		v.ID = *version
		v.ParentID = *parent
		m.Versions = append(m.Versions, v)
		if err := m.Validate(); err != nil {
			return err
		}
	}
	info, err = os.Stat(flags.Arg(0))
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("image must be a regular file")
	}
	src, err := os.Open(flags.Arg(0))
	if err != nil {
		return err
	}
	defer src.Close()
	info, err = src.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("image must be a regular file")
	}
	original, err := blob.Import(*root, src)
	if err != nil {
		return err
	}
	v.SHA256 = original.SHA256
	if derivative {
		if err := repo.AppendVersion(ctx, *id, v); err != nil {
			return err
		}
		m, err = repo.Get(ctx, *id)
		if err != nil {
			return err
		}
	} else {
		m.Versions[0] = v
		if err := repo.Create(ctx, m); err != nil {
			return err
		}
	}
	return json.NewEncoder(os.Stdout).Encode(m)
}
