package storage

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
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
	if p.ID != v.Destination {
		return v, errors.New("canonical channel profile required")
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

// PrepareExport verifies the exact bytes intended for export.
// It is not an atomic publication operation.
func (r *Repository) PrepareExport(ctx context.Context, root, id, channelID, territory string) (listing.Revision, []byte, error) {
	v, err := r.AuthorizeExport(ctx, id, channelID, territory)
	if err != nil {
		return v, nil, err
	}
	scope := rights.Scope{AssetID: v.AssetID, VersionID: v.VersionID, SHA256: v.SHA256, Use: "commercial", Destination: v.Destination, Territory: territory}
	review, err := r.CurrentReview(ctx, scope)
	if err != nil || !review.Allows(scope, time.Now().UTC()) {
		return v, nil, errors.New("current rights approval required")
	}
	evidence, err := r.GetEvidence(ctx, review.EvidenceRef)
	if err != nil {
		return v, nil, err
	}
	if _, err := blob.ReadVerified(root, "evidence", evidence.SHA256); err != nil {
		return v, nil, err
	}
	data, err := blob.ReadVerified(root, "originals", v.SHA256)
	if err != nil {
		return v, nil, err
	}
	current, err := r.AuthorizeExport(ctx, id, channelID, territory)
	if err != nil || current.Revision != v.Revision {
		return v, nil, errors.New("authorization changed during preparation")
	}
	latest, err := r.CurrentReview(ctx, scope)
	if err != nil || latest.ID != review.ID {
		return v, nil, errors.New("rights review changed during preparation")
	}
	return v, data, nil
}
