package storage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/rights"
)

// AppendReview records a new decision without replacing historical records.
func (r *Repository) AppendReview(ctx context.Context, review rights.Review) error {
	if err := review.Validate(); err != nil {
		return err
	}
	m, err := r.Get(ctx, review.AssetID)
	if err != nil {
		return err
	}
	found := false
	for _, v := range m.Versions {
		if v.ID == review.VersionID && v.SHA256 == review.SHA256 {
			found = true
			break
		}
	}
	if !found {
		return errors.New("review does not match an existing asset version")
	}
	data, err := json.Marshal(review)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "INSERT INTO rights_reviews (id, asset_id, version_id, sha256, use_case, destination, territory, review) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", review.ID, review.AssetID, review.VersionID, review.SHA256, review.Use, review.Destination, review.Territory, string(data))
	return err
}

// CurrentReview resolves the latest recorded decision for the exact scope.
// Insertion order, not caller-supplied timestamps, determines precedence.
func (r *Repository) CurrentReview(ctx context.Context, scope rights.Scope) (rights.Review, error) {
	var id, data string
	err := r.db.QueryRowContext(ctx, "SELECT id, review FROM rights_reviews WHERE asset_id = ? AND version_id = ? AND sha256 = ? AND use_case = ? AND destination = ? AND territory = ? ORDER BY sequence DESC LIMIT 1", scope.AssetID, scope.VersionID, scope.SHA256, scope.Use, scope.Destination, scope.Territory).Scan(&id, &data)
	if err != nil {
		return rights.Review{}, err
	}
	var review rights.Review
	if err := json.Unmarshal([]byte(data), &review); err != nil {
		return rights.Review{}, err
	}
	if review.ID != id || review.AssetID != scope.AssetID || review.VersionID != scope.VersionID || review.SHA256 != scope.SHA256 || review.Use != scope.Use || review.Destination != scope.Destination || review.Territory != scope.Territory {
		return rights.Review{}, errors.New("review scope mismatch")
	}
	return review, review.Validate()
}
