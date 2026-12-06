package storage

import (
	"context"
	"fmt"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
)

func (r *Repository) Search(ctx context.Context, f asset.Search, after string, limit int) ([]asset.Manifest, error) {
	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf("invalid limit")
	}
	query := "SELECT id, manifest FROM asset_manifests WHERE id > ?"
	args := []any{after}
	if f.Query != "" {
		query += " AND (instr(lower(id), lower(?)) > 0 OR instr(lower(json_extract(manifest, '$.title')), lower(?)) > 0)"
		args = append(args, f.Query, f.Query)
	}
	if f.Brand != "" {
		query += " AND lower(json_extract(manifest, '$.brand')) = lower(?)"
		args = append(args, f.Brand)
	}
	if f.Collection != "" {
		query += " AND EXISTS (SELECT 1 FROM json_each(manifest, '$.collections') WHERE lower(value) = lower(?))"
		args = append(args, f.Collection)
	}
	if f.Tag != "" {
		query += " AND EXISTS (SELECT 1 FROM json_each(manifest, '$.tags') WHERE lower(value) = lower(?))"
		args = append(args, f.Tag)
	}
	if f.Source != "" || f.Tool != "" {
		query += " AND EXISTS (SELECT 1 FROM json_each(manifest, '$.versions') AS v WHERE 1=1"
		if f.Source != "" {
			query += " AND json_extract(v.value, '$.provenance.source') = ?"
			args = append(args, f.Source)
		}
		if f.Tool != "" {
			query += " AND lower(json_extract(v.value, '$.provenance.tool')) = lower(?)"
			args = append(args, f.Tool)
		}
		query += ")"
	}
	query += " ORDER BY id LIMIT ?"
	args = append(args, limit)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]asset.Manifest, 0)
	for rows.Next() {
		var id, data string
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		m, err := decode(id, data)
		if err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}
