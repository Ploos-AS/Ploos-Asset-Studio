package drivesync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/drive"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/wallpaper"
)

func (s Sync) Pull(ctx context.Context) error {
	dir, err := s.workspace()
	if err != nil {
		return err
	}
	if err = s.claims(dir, false); err != nil {
		return err
	}
	dest := filepath.Join(dir, s.Map.Namespace())
	metadata, err := s.list(ctx, s.Map.Metadata)
	if err != nil {
		return err
	}
	raw := map[string][]byte{}
	var files []drive.File
	for _, name := range wallpaper.MetadataFiles() {
		f, ok := metadata[name]
		if !ok {
			return fmt.Errorf("missing %s", name)
		}
		b, err := s.API.Download(ctx, f, 1<<20)
		if err != nil {
			return err
		}
		raw[name] = b
		files = append(files, f)
	}
	identity, names, err := wallpaper.Inputs(raw)
	if err != nil {
		return err
	}
	if identity != s.Map.Identity {
		return errors.New("mapped collection mismatch")
	}
	masters, err := s.list(ctx, s.Map.Masters)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	inputs := map[string]wallpaper.Input{}
	for _, input := range names {
		name := input.Name
		inputs[name] = input
		f, ok := masters[name]
		if !ok {
			if input.Required {
				return fmt.Errorf("missing master %s", name)
			}
			continue
		}
		if input.SHA != "" && input.SHA != f.SHA || seen[f.SHA] || f.Size <= 0 || f.Size > blob.MaxBytes {
			return errors.New("duplicate or invalid master")
		}
		seen[f.SHA] = true
		files = append(files, f)
	}
	if len(masters) != len(seen) {
		return errors.New("unexpected files in Masters")
	}
	state, _ := json.Marshal(struct {
		Mapping Mapping
		Files   []drive.File
	}{s.Map, files})
	existing := false
	if _, err = collection.Private(dir, false, s.Map.Namespace()); err == nil {
		existing = true
		if _, err = os.Lstat(filepath.Join(dest, ".sync.json")); err != nil {
			return errors.New("unmanaged pull destination")
		}
		if err = record(filepath.Join(dest, ".sync.json"), state, false); err != nil {
			return errors.New("remote inputs changed, use a fresh workspace")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	var stage string
	if !existing && !s.Dry {
		if err = s.begin(dir); err != nil {
			return err
		}
		stage, err = os.MkdirTemp(dir, ".pull-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(stage)
	}
	for _, f := range files {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		b, meta := raw[f.Name]
		if !meta {
			b, err = s.API.Download(ctx, f, blob.MaxBytes)
			if err != nil {
				return err
			}
		}
		if sum(b) != f.SHA || int64(len(b)) != f.Size {
			return errors.New("pull integrity mismatch")
		}
		if !meta {
			if err = inputs[f.Name].Validate(b); err != nil {
				return err
			}
		}
		if existing {
			if _, err = os.Lstat(filepath.Join(dest, f.Name)); err != nil {
				return errors.New("missing local input")
			}
			if err = record(filepath.Join(dest, f.Name), b, false); err != nil {
				return fmt.Errorf("local conflict %s", f.Name)
			}
		} else if !s.Dry {
			if err = os.WriteFile(filepath.Join(stage, f.Name), b, 0600); err != nil {
				return err
			}
		}
		fmt.Fprintln(s.Out, "verified", f.Name)
	}
	if !existing && !s.Dry {
		if err = os.WriteFile(filepath.Join(stage, ".sync.json"), state, 0600); err != nil {
			return err
		}
		if err = os.Rename(stage, dest); err != nil {
			return err
		}
	}
	fmt.Fprintln(s.Out, "workspace", dest)
	return nil
}
