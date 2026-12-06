package storage

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

func (r *Repository) AppendListingReview(ctx context.Context, review listing.Review) error {
	if err := review.Validate(); err != nil {
		return err
	}
	v, err := r.GetListing(ctx, review.ListingID, review.ListingRevision)
	if err != nil {
		return err
	}
	p, err := r.GetChannel(ctx, review.ChannelID, review.ChannelRevision)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if p.Destination != v.Destination || review.ReviewedAt.After(now) || review.ReviewedAt.Before(v.CreatedAt) {
		return errors.New("invalid review scope or time")
	}
	if review.Decision == "approved" && !review.Allows(v, p, now) {
		return errors.New("listing approval validation failed")
	}
	data, err := json.Marshal(review)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "INSERT INTO listing_reviews (id, listing_id, review) VALUES (?, ?, ?)", review.ID, review.ListingID, string(data))
	return err
}

// CurrentListingReview returns the last inserted decision for the listing.
func (r *Repository) CurrentListingReview(ctx context.Context, id string) (listing.Review, error) {
	var review listing.Review
	var data, reviewID string
	if err := r.db.QueryRowContext(ctx, "SELECT id, review FROM listing_reviews WHERE listing_id = ? ORDER BY sequence DESC LIMIT 1", id).Scan(&reviewID, &data); err != nil {
		return review, err
	}
	if err := json.Unmarshal([]byte(data), &review); err != nil {
		return review, err
	}
	if review.ID != reviewID || review.ListingID != id {
		return review, errors.New("listing review identity mismatch")
	}
	return review, review.Validate()
}
