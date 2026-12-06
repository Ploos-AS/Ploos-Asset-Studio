package storage

import (
	"context"
	"database/sql"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/exportstudio"
)

// ExportSnapshot builds a bundle authorized against a single database snapshot.
// It does not publish or return a durable authorization permit.
func (r *Repository) ExportSnapshot(ctx context.Context, root, id, channelID, territory string) ([]byte, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	snapshot := &Repository{db: r.db, tx: tx}
	v, original, err := snapshot.PrepareExport(ctx, root, id, channelID, territory)
	if err != nil {
		return nil, err
	}
	data, err := exportstudio.Bundle(v, original)
	if err != nil {
		return nil, err
	}
	if _, err := snapshot.AuthorizeExport(ctx, id, channelID, territory); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return data, nil
}
