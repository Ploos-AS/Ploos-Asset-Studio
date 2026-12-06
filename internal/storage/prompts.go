package storage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/prompt"
)

// AppendPrompt requires consecutive revisions and preserves earlier text.
func (r *Repository) AppendPrompt(ctx context.Context, p prompt.Revision) error {
	if err := p.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, "INSERT INTO prompt_revisions (id, revision, record) SELECT ?, ?, ? WHERE ? = (SELECT COALESCE(MAX(revision), 0) + 1 FROM prompt_revisions WHERE id = ?)", p.ID, p.Revision, string(data), p.Revision, p.ID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("prompt revision must follow latest revision")
	}
	return nil
}

func (r *Repository) GetPrompt(ctx context.Context, id string, revision int) (prompt.Revision, error) {
	var p prompt.Revision
	var data string
	if err := r.db.QueryRowContext(ctx, "SELECT record FROM prompt_revisions WHERE id = ? AND revision = ?", id, revision).Scan(&data); err != nil {
		return p, err
	}
	if err := json.Unmarshal([]byte(data), &p); err != nil {
		return p, err
	}
	if p.ID != id || p.Revision != revision {
		return p, errors.New("prompt identity mismatch")
	}
	return p, p.Validate()
}
