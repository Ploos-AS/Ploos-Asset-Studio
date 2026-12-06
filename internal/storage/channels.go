package storage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

func (r *Repository) AppendChannel(ctx context.Context, p listing.ChannelProfile) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if p.Revision > 1 {
		previous, err := r.GetChannel(ctx, p.ID, p.Revision-1)
		if err != nil {
			return err
		}
		if previous.Destination != p.Destination {
			return errors.New("channel destination cannot change")
		}
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, "INSERT INTO channel_profiles (id, revision, record) SELECT ?, ?, ? WHERE ? = (SELECT COALESCE(MAX(revision), 0) + 1 FROM channel_profiles WHERE id = ?)", p.ID, p.Revision, string(data), p.Revision, p.ID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("channel revision must follow latest revision")
	}
	return nil
}

func (r *Repository) GetChannel(ctx context.Context, id string, revision int) (listing.ChannelProfile, error) {
	var p listing.ChannelProfile
	var data string
	if err := r.db.QueryRowContext(ctx, "SELECT record FROM channel_profiles WHERE id = ? AND revision = ?", id, revision).Scan(&data); err != nil {
		return p, err
	}
	if err := json.Unmarshal([]byte(data), &p); err != nil {
		return p, err
	}
	if p.ID != id || p.Revision != revision {
		return p, errors.New("channel identity mismatch")
	}
	return p, p.Validate()
}
