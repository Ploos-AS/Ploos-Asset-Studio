package rights

import (
	"errors"
	"net/url"
	"strings"
	"time"
)

type Evidence struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Title      string    `json:"title"`
	SourceURL  string    `json:"source_url,omitempty"`
	SHA256     string    `json:"sha256"`
	CapturedAt time.Time `json:"captured_at"`
	Notes      string    `json:"notes,omitempty"`
}

func (e Evidence) Validate() error {
	if strings.TrimSpace(e.ID) == "" || len(e.ID) > 512 || strings.TrimSpace(e.Title) == "" || len(e.Title) > 512 || !digest.MatchString(e.SHA256) || e.CapturedAt.IsZero() || len(e.Notes) > 16384 {
		return errors.New("invalid evidence metadata")
	}
	switch e.Kind {
	case "license", "terms", "permission", "other":
	default:
		return errors.New("invalid evidence kind")
	}
	if e.SourceURL != "" {
		u, err := url.Parse(e.SourceURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(e.SourceURL) > 4096 {
			return errors.New("invalid evidence source URL")
		}
	}
	return nil
}
