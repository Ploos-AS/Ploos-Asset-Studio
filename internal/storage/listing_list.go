package storage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

func (r *Repository) ListListings(ctx context.Context, after string, limit int) ([]listing.Revision, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("invalid limit")
	}
	rows, err := r.db.QueryContext(ctx, "SELECT l.id, l.revision, l.record FROM listing_revisions l WHERE l.id > ? AND l.revision = (SELECT MAX(revision) FROM listing_revisions WHERE id = l.id) ORDER BY l.id LIMIT ?", after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]listing.Revision, 0)
	for rows.Next() {
		var id, data string
		var revision int
		var v listing.Revision
		if err := rows.Scan(&id, &revision, &data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(data), &v); err != nil {
			return nil, err
		}
		if v.ID != id || v.Revision != revision {
			return nil, errors.New("listing identity mismatch")
		}
		if err := v.Validate(); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}
