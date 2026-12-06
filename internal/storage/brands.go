package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/brand"
)

func (r *Repository) CreateBrand(ctx context.Context, p brand.Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "INSERT INTO brand_profiles (id, profile) VALUES (?, ?)", p.ID, string(data))
	return err
}

func decodeBrand(id, data string) (brand.Profile, error) {
	var p brand.Profile
	if err := json.Unmarshal([]byte(data), &p); err != nil {
		return p, err
	}
	if p.ID != id {
		return p, errors.New("brand identity mismatch")
	}
	return p, p.Validate()
}

func (r *Repository) GetBrand(ctx context.Context, id string) (brand.Profile, error) {
	var data string
	if err := r.db.QueryRowContext(ctx, "SELECT profile FROM brand_profiles WHERE id = ?", id).Scan(&data); err != nil {
		return brand.Profile{}, err
	}
	return decodeBrand(id, data)
}

// UpdateBrand replaces a profile under its existing stable ID.
func (r *Repository) UpdateBrand(ctx context.Context, p brand.Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, "UPDATE brand_profiles SET profile = ? WHERE id = ?", string(data), p.ID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *Repository) ListBrands(ctx context.Context, after string, limit int) ([]brand.Profile, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("invalid page size")
	}
	rows, err := r.db.QueryContext(ctx, "SELECT id, profile FROM brand_profiles WHERE id > ? ORDER BY id LIMIT ?", after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var profiles []brand.Profile
	for rows.Next() {
		var id, data string
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		p, err := decodeBrand(id, data)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return profiles, rows.Err()
}
