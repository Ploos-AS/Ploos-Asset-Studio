package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/rights"
)

func (r *Repository) ImportEvidence(ctx context.Context, root string, e rights.Evidence, src io.Reader) (rights.Evidence, error) {
	e.SHA256 = strings.Repeat("0", 64)
	if err := e.Validate(); err != nil {
		return e, err
	}
	if e.CapturedAt.After(time.Now().UTC()) {
		return e, errors.New("future evidence capture")
	}
	digest, err := blob.ImportEvidence(root, src)
	if err != nil {
		return e, err
	}
	e.SHA256 = digest
	return e, r.CreateEvidence(ctx, e)
}

// RecordRightsReview is the verified management entry point.
func (r *Repository) RecordRightsReview(ctx context.Context, root string, review rights.Review) error {
	if err := review.Validate(); err != nil {
		return err
	}
	if review.ReviewedAt.After(time.Now().UTC()) {
		return errors.New("future review")
	}
	if review.Decision == "approved" {
		e, err := r.GetEvidence(ctx, review.EvidenceRef)
		if err != nil {
			return err
		}
		if e.CapturedAt.After(review.ReviewedAt) {
			return errors.New("evidence captured after review")
		}
		if _, err := blob.ReadVerified(root, "evidence", e.SHA256); err != nil {
			return err
		}
	}
	return r.AppendReview(ctx, review)
}
