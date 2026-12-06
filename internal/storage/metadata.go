package storage

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
)

type Metadata struct {
	Title       string
	Collections []string
	Tags        []string
}

func normalizeLabels(values []string) ([]string, error) {
	if len(values) > 100 {
		return nil, errors.New("too many labels")
	}
	seen := make(map[string]bool)
	var result []string
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || len(value) > 256 {
			return nil, errors.New("invalid label")
		}
		key := strings.ToLower(value)
		if !seen[key] {
			seen[key] = true
			result = append(result, value)
		}
	}
	return result, nil
}

// UpdateMetadata replaces descriptive metadata without modifying versions or brand.
func (r *Repository) UpdateMetadata(ctx context.Context, id string, metadata Metadata) (asset.Manifest, error) {
	var previous string
	if err := r.db.QueryRowContext(ctx, "SELECT manifest FROM asset_manifests WHERE id = ?", id).Scan(&previous); err != nil {
		return asset.Manifest{}, err
	}
	m, err := decode(id, previous)
	if err != nil {
		return asset.Manifest{}, err
	}
	m.Title = strings.TrimSpace(metadata.Title)
	if len(m.Title) > 512 {
		return asset.Manifest{}, errors.New("title too long")
	}
	m.Collections, err = normalizeLabels(metadata.Collections)
	if err != nil {
		return asset.Manifest{}, err
	}
	m.Tags, err = normalizeLabels(metadata.Tags)
	if err != nil {
		return asset.Manifest{}, err
	}
	if err := m.Validate(); err != nil {
		return asset.Manifest{}, err
	}
	data, err := json.Marshal(m)
	if err != nil {
		return asset.Manifest{}, err
	}
	result, err := r.db.ExecContext(ctx, "UPDATE asset_manifests SET manifest = ? WHERE id = ? AND manifest = ?", string(data), id, previous)
	if err != nil {
		return asset.Manifest{}, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return asset.Manifest{}, err
	}
	if n != 1 {
		return asset.Manifest{}, errors.New("manifest changed concurrently; reload before retrying")
	}
	return m, nil
}
