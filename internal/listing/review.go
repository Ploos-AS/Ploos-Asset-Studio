package listing

import (
	"errors"
	"strings"
	"time"
)

type Review struct {
	ID              string    `json:"id"`
	ListingID       string    `json:"listing_id"`
	ListingRevision int       `json:"listing_revision"`
	ChannelID       string    `json:"channel_id"`
	ChannelRevision int       `json:"channel_revision"`
	Decision        string    `json:"decision"`
	Reviewer        string    `json:"reviewer"`
	ReviewedAt      time.Time `json:"reviewed_at"`
}

func (r Review) Validate() error {
	for _, s := range []string{r.ID, r.ListingID, r.ChannelID, r.Reviewer} {
		if strings.TrimSpace(s) == "" || len(s) > 512 {
			return errors.New("invalid review identity")
		}
	}
	if r.ListingRevision < 1 || r.ChannelRevision < 1 || r.ReviewedAt.IsZero() {
		return errors.New("invalid review revision or time")
	}
	switch r.Decision {
	case "pending", "approved", "rejected", "revoked":
		return nil
	default:
		return errors.New("invalid review decision")
	}
}

// Allows requires the caller to supply the authoritative latest review and revisions.
// It does not grant commercial image rights.
func (r Review) Allows(v Revision, p ChannelProfile, now time.Time) bool {
	return r.Validate() == nil && r.Decision == "approved" && r.ListingID == v.ID && r.ListingRevision == v.Revision && r.ChannelID == p.ID && r.ChannelRevision == p.Revision && !r.ReviewedAt.Before(v.CreatedAt) && !r.ReviewedAt.Before(p.VerifiedAt) && !now.Before(r.ReviewedAt) && len(p.Check(v, now)) == 0
}
