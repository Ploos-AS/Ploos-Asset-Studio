package listing

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

type Revision struct {
	ID          string    `json:"id"`
	Revision    int       `json:"revision"`
	AssetID     string    `json:"asset_id"`
	VersionID   string    `json:"version_id"`
	SHA256      string    `json:"sha256"`
	BrandID     string    `json:"brand_id"`
	Destination string    `json:"destination"`
	Locale      string    `json:"locale"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Tags        []string  `json:"tags,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

var digest = regexp.MustCompile("^[a-f0-9]{64}$")

func (v Revision) Validate() error {
	for _, s := range []string{v.ID, v.AssetID, v.VersionID, v.BrandID, v.Destination, v.Locale, v.Title} {
		if strings.TrimSpace(s) == "" || len(s) > 512 {
			return errors.New("invalid listing field")
		}
	}
	if v.Revision < 1 || !digest.MatchString(v.SHA256) || v.CreatedAt.IsZero() || len(v.Description) > 32768 || len(v.Tags) > 100 {
		return errors.New("invalid listing revision")
	}
	for _, tag := range v.Tags {
		if strings.TrimSpace(tag) == "" || len(tag) > 256 {
			return errors.New("invalid listing tag")
		}
	}
	return nil
}

// SameScope prevents revisions from silently switching asset or channel.
func (v Revision) SameScope(other Revision) bool {
	return v.ID == other.ID && v.AssetID == other.AssetID && v.VersionID == other.VersionID && v.SHA256 == other.SHA256 && v.BrandID == other.BrandID && v.Destination == other.Destination && v.Locale == other.Locale
}
