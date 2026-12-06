package asset

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

type Manifest struct {
	SchemaVersion int       `json:"schema_version"`
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Brand         string    `json:"brand,omitempty"`
	Collections   []string  `json:"collections,omitempty"`
	Tags          []string  `json:"tags,omitempty"`
	Versions      []Version `json:"versions"`
}

type Version struct {
	ID         string     `json:"id"`
	ParentID   string     `json:"parent_id,omitempty"`
	SHA256     string     `json:"sha256"`
	ImportedAt time.Time  `json:"imported_at"`
	Provenance Provenance `json:"provenance"`
}

type Provenance struct {
	Operation string     `json:"operation,omitempty"`
	Source    string     `json:"source"`
	Tool      string     `json:"tool,omitempty"`
	Model     string     `json:"model,omitempty"`
	Creator   string     `json:"creator,omitempty"`
	PromptRef string     `json:"prompt_ref,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

var digest = regexp.MustCompile("^[a-f0-9]{64}$")

func (m Manifest) Validate() error {
	if m.SchemaVersion != 1 || strings.TrimSpace(m.ID) == "" || strings.TrimSpace(m.Title) == "" || len(m.Versions) == 0 {
		return errors.New("invalid manifest identity or version")
	}
	seen := make(map[string]bool)
	for i, v := range m.Versions {
		if strings.TrimSpace(v.ID) == "" || seen[v.ID] || !digest.MatchString(v.SHA256) || v.ImportedAt.IsZero() {
			return errors.New("invalid asset version")
		}
		if (i == 0 && v.ParentID != "") || (i > 0 && !seen[v.ParentID]) {
			return errors.New("invalid version lineage")
		}
		switch v.Provenance.Source {
		case "ai-generated", "human-created", "imported", "mixed", "unknown":
		default:
			return errors.New("invalid source type")
		}
		seen[v.ID] = true
	}
	return nil
}
