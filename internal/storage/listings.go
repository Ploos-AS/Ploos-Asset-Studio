package storage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

func (r *Repository) AppendListing(ctx context.Context, v listing.Revision) error {
	if err := v.Validate(); err != nil {
		return err
	}
	m, err := r.Get(ctx, v.AssetID)
	if err != nil {
		return err
	}
	found := false
	for _, version := range m.Versions {
		if version.ID == v.VersionID && version.SHA256 == v.SHA256 {
			found = true
		}
	}
	if !found {
		return errors.New("listing asset version mismatch")
	}
	if v.Revision > 1 {
		previous, err := r.GetListing(ctx, v.ID, v.Revision-1)
		if err != nil {
			return err
		}
		if !v.SameScope(previous) {
			return errors.New("listing scope cannot change")
		}
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, "INSERT INTO listing_revisions (id, revision, record) SELECT ?, ?, ? WHERE ? = (SELECT COALESCE(MAX(revision), 0) + 1 FROM listing_revisions WHERE id = ?)", v.ID, v.Revision, string(data), v.Revision, v.ID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("listing revision must follow latest revision")
	}
	return nil
}

func (r *Repository) GetListing(ctx context.Context, id string, revision int) (listing.Revision, error) {
	var v listing.Revision
	var data string
	if err := r.db.QueryRowContext(ctx, "SELECT record FROM listing_revisions WHERE id = ? AND revision = ?", id, revision).Scan(&data); err != nil {
		return v, err
	}
	if err := json.Unmarshal([]byte(data), &v); err != nil {
		return v, err
	}
	if v.ID != id || v.Revision != revision {
		return v, errors.New("listing identity mismatch")
	}
	return v, v.Validate()
}
