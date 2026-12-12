// Package drivesync plans collection-scoped, create-only transfers.
package drivesync

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/drive"
)

type Mapping struct {
	collection.Identity
	Metadata, Masters, Wallpapers, Previews, Marketing, Distribution string
}

func Parse(b []byte) (Mapping, error) {
	var m Mapping
	if len(b) > 8192 {
		return m, errors.New("oversized mapping")
	}
	// Exactly eight scalar fields. Reject duplicate keys, including case variants.
	keys := json.NewDecoder(bytes.NewReader(b))
	if tok, err := keys.Token(); err != nil || tok != json.Delim('{') {
		return m, errors.New("mapping object required")
	}
	fields := map[string]bool{}
	for keys.More() {
		k, err := keys.Token()
		name, ok := k.(string)
		name = strings.ToLower(name)
		var value string
		if err != nil || !ok || fields[name] || keys.Decode(&value) != nil {
			return m, errors.New("ambiguous mapping")
		}
		fields[name] = true
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&m) != nil || d.Decode(new(any)) != io.EOF || !m.Identity.Valid() {
		return m, errors.New("invalid Drive mapping")
	}
	seen := map[string]bool{}
	for _, id := range []string{m.Metadata, m.Masters, m.Wallpapers, m.Previews, m.Marketing, m.Distribution} {
		if !drive.ValidID(id) || seen[id] {
			return m, errors.New("six distinct Drive folder IDs required")
		}
		seen[id] = true
	}
	return m, nil
}

type Sync struct {
	API  drive.API
	Map  Mapping
	Data string
	Dry  bool
	Out  io.Writer
}

func sum(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (s Sync) workspace() (string, error) {
	b, _ := json.Marshal(s.Map)
	if _, err := Parse(b); err != nil {
		return "", err
	}
	dir, err := collection.Private(s.Data, false, "drive")
	if os.IsNotExist(err) {
		return filepath.Join(s.Data, "drive"), nil
	}
	return dir, err
}

// Local claims prevent a folder being reused for another role or identity.
func (s Sync) claims(dir string, commit bool) error {
	for role, id := range map[string]string{"Metadata": s.Map.Metadata, "Masters": s.Map.Masters, "Wallpapers": s.Map.Wallpapers, "Previews": s.Map.Previews, "Marketing": s.Map.Marketing, "Distribution": s.Map.Distribution} {
		path := filepath.Join(dir, "folder-"+sum([]byte(id)))
		value := []byte(s.Map.Namespace() + " " + role)
		if err := record(path, value, commit); err != nil {
			return fmt.Errorf("%s folder conflict: %w", role, err)
		}
	}
	return nil
}

func record(path string, value []byte, commit bool) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		if !commit {
			return nil
		}
		f, err := os.CreateTemp(filepath.Dir(path), ".state-")
		if err != nil {
			return err
		}
		defer os.Remove(f.Name())
		_, err = f.Write(value)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		return os.Link(f.Name(), path)
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(value)) {
		return errors.New("sync state conflict")
	}
	b, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(value, b) {
		return errors.New("sync state conflict")
	}
	return nil
}

func (s Sync) list(ctx context.Context, parent string) (map[string]drive.File, error) {
	files, err := s.API.List(ctx, parent)
	if err != nil {
		return nil, err
	}
	result := map[string]drive.File{}
	seen := map[string]bool{}
	for _, f := range files {
		key := strings.ToLower(f.Name)
		if seen[key] || f.Name == "" || !drive.ValidID(f.ID) || !filepath.IsLocal(f.Name) || filepath.Base(f.Name) != f.Name || strings.ContainsAny(f.Name, "\\\r\n") {
			return nil, errors.New("duplicate or unsafe Drive entry")
		}
		seen[key] = true
		result[f.Name] = f
	}
	return result, nil
}

func (s Sync) begin(dir string) error {
	if _, err := collection.Private(s.Data, true, "drive"); err != nil {
		return err
	}
	return s.claims(dir, true)
}
