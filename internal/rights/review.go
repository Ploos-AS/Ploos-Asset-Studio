package rights

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

type Review struct {
	ID          string     `json:"id"`
	AssetID     string     `json:"asset_id"`
	VersionID   string     `json:"version_id"`
	SHA256      string     `json:"sha256"`
	Use         string     `json:"use"`
	Destination string     `json:"destination"`
	Territory   string     `json:"territory"`
	Assessment  string     `json:"assessment"`
	Decision    string     `json:"decision"`
	EvidenceRef string     `json:"evidence_ref,omitempty"`
	Reviewer    string     `json:"reviewer"`
	ReviewedAt  time.Time  `json:"reviewed_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type Scope struct {
	AssetID, VersionID, SHA256, Use, Destination, Territory string
}

var digest = regexp.MustCompile("^[a-f0-9]{64}$")

func (r Review) Validate() error {
	for _, value := range []string{r.ID, r.AssetID, r.VersionID, r.Use, r.Destination, r.Territory, r.Reviewer} {
		if strings.TrimSpace(value) == "" || len(value) > 512 {
			return errors.New("invalid review identity or scope")
		}
	}
	if !digest.MatchString(r.SHA256) || r.ReviewedAt.IsZero() {
		return errors.New("invalid review digest or time")
	}
	switch r.Assessment {
	case "unknown", "pending", "permitted", "restricted", "prohibited":
	default:
		return errors.New("invalid assessment")
	}
	switch r.Decision {
	case "pending", "approved", "rejected", "revoked":
	default:
		return errors.New("invalid decision")
	}
	if r.Decision == "approved" && (r.Assessment != "permitted" || strings.TrimSpace(r.EvidenceRef) == "") {
		return errors.New("approval requires permitted assessment and evidence")
	}
	if r.ExpiresAt != nil && !r.ExpiresAt.After(r.ReviewedAt) {
		return errors.New("invalid expiry")
	}
	return nil
}

// Allows evaluates one authoritative current review, not an arbitrary historical approval.
// Callers must resolve revocations and evidence validity before using this predicate.
func (r Review) Allows(s Scope, now time.Time) bool {
	return r.Validate() == nil &&
		r.Decision == "approved" && r.Assessment == "permitted" &&
		r.AssetID == s.AssetID && r.VersionID == s.VersionID && r.SHA256 == s.SHA256 &&
		r.Use == s.Use && r.Destination == s.Destination && r.Territory == s.Territory &&
		!now.Before(r.ReviewedAt) && (r.ExpiresAt == nil || now.Before(*r.ExpiresAt))
}
