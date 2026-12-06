package prompt

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

type Revision struct {
	ID        string    `json:"id"`
	Revision  int       `json:"revision"`
	Title     string    `json:"title"`
	BrandID   string    `json:"brand_id,omitempty"`
	Text      string    `json:"text"`
	Negative  string    `json:"negative,omitempty"`
	Style     string    `json:"style,omitempty"`
	Tool      string    `json:"tool,omitempty"`
	Model     string    `json:"model,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

var identifier = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,63}$")

func (p Revision) Validate() error {
	if !identifier.MatchString(p.ID) || p.Revision < 1 || p.CreatedAt.IsZero() || strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Text) == "" {
		return errors.New("invalid prompt revision")
	}
	if p.BrandID != "" && !identifier.MatchString(p.BrandID) {
		return errors.New("invalid brand ID")
	}
	if len(p.Title) > 512 || len(p.Text) > 65536 || len(p.Negative) > 65536 || len(p.Style) > 4096 || len(p.Tool) > 256 || len(p.Model) > 256 {
		return errors.New("prompt field too long")
	}
	return nil
}
