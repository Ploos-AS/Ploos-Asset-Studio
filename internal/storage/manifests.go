package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
)

type Repository struct {
	db *sql.DB
	tx *sql.Tx
}

func (r *Repository) queryRow(ctx context.Context, query string, args ...any) *sql.Row {
	if r.tx != nil {
		return r.tx.QueryRowContext(ctx, query, args...)
	}
	return r.db.QueryRowContext(ctx, query, args...)
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, m asset.Manifest) error {
	if err := m.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "INSERT INTO asset_manifests (id, manifest) VALUES (?, ?)", m.ID, string(data))
	return err
}

func decode(id, data string) (asset.Manifest, error) {
	var m asset.Manifest
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		return asset.Manifest{}, err
	}
	if m.ID != id {
		return asset.Manifest{}, fmt.Errorf("manifest identity mismatch")
	}
	if err := m.Validate(); err != nil {
		return asset.Manifest{}, err
	}
	return m, nil
}

func (r *Repository) Get(ctx context.Context, id string) (asset.Manifest, error) {
	var data string
	if err := r.queryRow(ctx, "SELECT manifest FROM asset_manifests WHERE id = ?", id).Scan(&data); err != nil {
		return asset.Manifest{}, err
	}
	return decode(id, data)
}

// List returns at most limit manifests, ordered by ID, after the exclusive cursor.
func (r *Repository) List(ctx context.Context, after string, limit int) ([]asset.Manifest, error) {
	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf("limit must be between 1 and 100")
	}
	rows, err := r.db.QueryContext(ctx, "SELECT id, manifest FROM asset_manifests WHERE id > ? ORDER BY id LIMIT ?", after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]asset.Manifest, 0)
	for rows.Next() {
		var id, data string
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		m, err := decode(id, data)
		if err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}
