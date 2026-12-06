package storage

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/rights"
)

// AuthorizeExport is a metadata preflight, not a durable export permit.
// The exporter must recheck authorization and verify original bytes before release.
func (r *Repository) AuthorizeExport(ctx context.Context, id, channelID, territory string) (listing.Revision, error) {
	var v listing.Revision
	if strings.TrimSpace(territory) == "" || len(territory) > 512 {
		return v, errors.New("invalid territory")
	}
	var lr, cr int
	if err := r.db.QueryRowContext(ctx, "SELECT revision FROM listing_revisions WHERE id = ? ORDER BY revision DESC LIMIT 1", id).Scan(&lr); err != nil {
		return v, err
	}
	if err := r.db.QueryRowContext(ctx, "SELECT revision FROM channel_profiles WHERE id = ? ORDER BY revision DESC LIMIT 1", channelID).Scan(&cr); err != nil {
		return v, err
	}
	v, err := r.GetListing(ctx, id, lr)
	if err != nil {
		return v, err
	}
	p, err := r.GetChannel(ctx, channelID, cr)
	if err != nil {
		return v, err
	}
	now := time.Now().UTC()
	review, err := r.CurrentListingReview(ctx, id)
	if err != nil || !review.Allows(v, p, now) {
		return v, errors.New("current listing approval required")
	}
	m, err := r.Get(ctx, v.AssetID)
	if err != nil {
		return v, err
	}
	found := false
	for _, version := range m.Versions {
		if version.ID == v.VersionID && version.SHA256 == v.SHA256 {
			found = true
		}
	}
	if !found {
		return v, errors.New("asset version mismatch")
	}
	scope := rights.Scope{AssetID: v.AssetID, VersionID: v.VersionID, SHA256: v.SHA256, Use: "commercial", Destination: v.Destination, Territory: territory}
	rr, err := r.CurrentReview(ctx, scope)
	if err != nil || !rr.Allows(scope, now) {
		return v, errors.New("current commercial rights approval required")
	}
	e, err := r.GetEvidence(ctx, rr.EvidenceRef)
	if err != nil || e.CapturedAt.After(rr.ReviewedAt) {
		return v, errors.New("valid rights evidence record required")
	}
	return v, nil
}
