package storage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
)

// AppendVersion preserves existing versions and rejects concurrent changes.
func (r *Repository) AppendVersion(ctx context.Context, id string, v asset.Version) error {
	var previous string
	if err := r.db.QueryRowContext(ctx, "SELECT manifest FROM asset_manifests WHERE id = ?", id).Scan(&previous); err != nil {
		return err
	}
	m, err := decode(id, previous)
	if err != nil {
		return err
	}
	m.Versions = append(m.Versions, v)
	if err := m.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, "UPDATE asset_manifests SET manifest = ? WHERE id = ? AND manifest = ?", string(data), id, previous)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("manifest changed concurrently; reload before retrying")
	}
	return nil
}
