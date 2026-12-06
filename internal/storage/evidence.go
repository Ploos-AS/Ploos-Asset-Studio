package storage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/rights"
)

func (r *Repository) CreateEvidence(ctx context.Context, e rights.Evidence) error {
	if err := e.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "INSERT INTO rights_evidence (id, record) VALUES (?, ?)", e.ID, string(data))
	return err
}

func (r *Repository) GetEvidence(ctx context.Context, id string) (rights.Evidence, error) {
	var data string
	var e rights.Evidence
	if err := r.db.QueryRowContext(ctx, "SELECT record FROM rights_evidence WHERE id = ?", id).Scan(&data); err != nil {
		return e, err
	}
	if err := json.Unmarshal([]byte(data), &e); err != nil {
		return e, err
	}
	if e.ID != id {
		return e, errors.New("evidence identity mismatch")
	}
	return e, e.Validate()
}

type ReviewEntry struct {
	Sequence int64
	Review   rights.Review
}

func (r *Repository) ReviewHistory(ctx context.Context, scope rights.Scope, after int64, limit int) ([]ReviewEntry, error) {
	if after < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid history page")
	}
	rows, err := r.db.QueryContext(ctx, "SELECT sequence, id, review FROM rights_reviews WHERE asset_id = ? AND version_id = ? AND sha256 = ? AND use_case = ? AND destination = ? AND territory = ? AND sequence > ? ORDER BY sequence LIMIT ?", scope.AssetID, scope.VersionID, scope.SHA256, scope.Use, scope.Destination, scope.Territory, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []ReviewEntry
	for rows.Next() {
		var entry ReviewEntry
		var id, data string
		if err := rows.Scan(&entry.Sequence, &id, &data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(data), &entry.Review); err != nil {
			return nil, err
		}
		v := entry.Review
		if v.ID != id || v.AssetID != scope.AssetID || v.VersionID != scope.VersionID || v.SHA256 != scope.SHA256 || v.Use != scope.Use || v.Destination != scope.Destination || v.Territory != scope.Territory {
			return nil, errors.New("review scope mismatch")
		}
		if err := v.Validate(); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
