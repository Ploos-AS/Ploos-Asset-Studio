package listing

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

type ChannelProfile struct {
	ID                  string    `json:"id"`
	Revision            int       `json:"revision"`
	Destination         string    `json:"destination"`
	Locales             []string  `json:"locales"`
	MaxTitle            int       `json:"max_title"`
	MaxDescription      int       `json:"max_description"`
	MaxTags             int       `json:"max_tags"`
	MaxTagLength        int       `json:"max_tag_length"`
	RequireDescription  bool      `json:"require_description"`
	RequireTags         bool      `json:"require_tags"`
	SourceURL           string    `json:"source_url"`
	VerifiedAt          time.Time `json:"verified_at"`
	ReviewBy            time.Time `json:"review_by"`
}

func (p ChannelProfile) Validate() error {
	if strings.TrimSpace(p.ID) == "" || len(p.ID) > 512 || strings.TrimSpace(p.Destination) == "" || len(p.Destination) > 512 || p.Revision < 1 || len(p.Locales) < 1 || len(p.Locales) > 100 {
		return errors.New("invalid channel identity or locales")
	}
	for _, locale := range p.Locales {
		if strings.TrimSpace(locale) == "" || len(locale) > 128 {
			return errors.New("invalid locale")
		}
	}
	if p.MaxTitle < 1 || p.MaxDescription < 1 || p.MaxTags < 0 || p.MaxTagLength < 1 || (p.RequireTags && p.MaxTags == 0) {
		return errors.New("invalid channel limits")
	}
	u, err := url.Parse(p.SourceURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(p.SourceURL) > 4096 || p.VerifiedAt.IsZero() || !p.ReviewBy.After(p.VerifiedAt) {
		return errors.New("invalid verification metadata")
	}
	return nil
}

// Check returns validation issues, not publication or rights approval.
// Lengths count Unicode code points; channel-specific counting may differ.
func (p ChannelProfile) Check(v Revision, now time.Time) []string {
	var issues []string
	if p.Validate() != nil || v.Validate() != nil {
		return []string{"invalid profile or listing"}
	}
	if now.Before(p.VerifiedAt) || !now.Before(p.ReviewBy) {
		issues = append(issues, "channel rules require verification")
	}
	if p.Destination != v.Destination {
		issues = append(issues, "destination mismatch")
	}
	allowed := false
	for _, locale := range p.Locales {
		if locale == v.Locale {
			allowed = true
		}
	}
	if !allowed {
		issues = append(issues, "unsupported locale")
	}
	if utf8.RuneCountInString(v.Title) > p.MaxTitle {
		issues = append(issues, "title too long")
	}
	if utf8.RuneCountInString(v.Description) > p.MaxDescription || (p.RequireDescription && strings.TrimSpace(v.Description) == "") {
		issues = append(issues, "invalid description")
	}
	if len(v.Tags) > p.MaxTags || (p.RequireTags && len(v.Tags) == 0) {
		issues = append(issues, "invalid tag count")
	}
	for _, tag := range v.Tags {
		if utf8.RuneCountInString(tag) > p.MaxTagLength {
			issues = append(issues, "tag too long")
			break
		}
	}
	return issues
}
