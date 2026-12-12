// Package wallpaper builds private, reviewable wallpaper releases.
package wallpaper

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

const collectionID = "CAC-PW-001"
const mark = "www.cacotopia.no"

var files = []string{"collection.json", "manifest.json", "production-plan.json", "gumroad.json", "README.txt", "LICENSE.txt"}

type entry struct {
	ID, Filename, Status, Title, Source, SHA256 string
	Width, Height                               int
	CropApproved                                bool `json:"crop_approved"`
	UpscaleApproved                             bool `json:"upscale_approved"`
}
type document struct {
	Version                   json.RawMessage `json:"schema_version"`
	Collection                string          `json:"collection_id"`
	ID, Title, Status, Format string
	Count                     int
	Target                    []int  `json:"target_pixels"`
	Minimum                   []int  `json:"minimum_pixels"`
	Space                     string `json:"color_space"`
	Mark                      string `json:"watermark_preview"`
	Paid                      *bool  `json:"watermark_delivery"`
	Assets                    []entry
	Published                 *bool
	Price                     int `json:"price_cents"`
	Currency                  string
	Previews                  map[string][]int
}
type metadata struct {
	raw    map[string][]byte
	assets []entry
	sizes  map[string][]int
	ready  bool
}

func read(root *os.Root, name string, max int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > max {
		return nil, errors.New("missing, unsafe or oversized input")
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, errors.New("cannot open input")
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(b)) > max {
		return nil, errors.New("input read failed")
	}
	return b, nil
}

var validHash = regexp.MustCompile(`^[0-9a-f]{64}$`)
var secret = regexp.MustCompile(`(?i)(password|passwd|secret|token|api[ _-]?key|authorization|credential|private[ _-]?key|bearer\s|://[^/\s]+@|gh[pousr]_|github_pat_|AKIA[A-Z0-9]{16})`)

// Scan decoded strings including unknown fields and reject ambiguous duplicate keys.
func safeJSON(d *json.Decoder, depth int) bool {
	if depth > 32 {
		return false
	}
	t, err := d.Token()
	if err != nil {
		return false
	}
	switch t {
	case json.Delim('{'), json.Delim('['):
		seen := map[string]bool{}
		for d.More() {
			if t == json.Delim('{') {
				k, err := d.Token()
				key, ok := k.(string)
				key = strings.ToLower(key)
				if err != nil || !ok || seen[key] || secret.MatchString(key) {
					return false
				}
				seen[key] = true
			}
			if !safeJSON(d, depth+1) {
				return false
			}
		}
		_, err = d.Token()
		return err == nil
	}
	s, ok := t.(string)
	return !ok || !secret.MatchString(s)
}
func load(root *os.Root) (metadata, error) {
	m := metadata{raw: map[string][]byte{}, sizes: map[string][]int{"cover": {1920, 1080}, "thumbnail": {1080, 1080}, "pinterest": {1000, 1500}}}
	var docs [4]document
	for i, name := range files {
		b, err := read(root, name, 1<<20)
		if err != nil || !utf8.Valid(b) || len(bytes.TrimSpace(b)) == 0 || secret.Match(b) {
			return m, fmt.Errorf("invalid or sensitive %s", name)
		}
		m.raw[name] = b
		if i >= 4 {
			continue
		}
		d := &docs[i]
		if !safeJSON(json.NewDecoder(bytes.NewReader(b)), 0) || json.Unmarshal(b, d) != nil || d.Version != nil && string(d.Version) != "1" || i > 0 && d.Collection != collectionID {
			return m, fmt.Errorf("invalid v1 document %s", name)
		}
	}
	c, a, p, g := docs[0], docs[1], docs[2], docs[3]
	if c.Version == nil || c.ID != collectionID || strings.TrimSpace(c.Title) == "" || c.Count != 20 ||
		c.Format != "JPEG" || c.Space != "sRGB" || c.Mark != mark || c.Paid == nil || *c.Paid ||
		!size(c.Target, 2160, 4800) || !size(c.Minimum, 1440, 3200) {
		return m, errors.New("invalid pilot collection")
	}
	if g.Published == nil || *g.Published || g.Price <= 0 || !strings.EqualFold(g.Currency, "usd") {
		return m, errors.New("expected unpublished USD draft")
	}
	if len(a.Assets) != c.Count || len(p.Assets) != c.Count {
		return m, errors.New("expected twenty manifest and plan entries")
	}
	for key, s := range c.Previews {
		if m.sizes[key] == nil || len(s) != 2 || s[0] < 360 || s[1] < 360 || s[0] > 4096 || s[1] > 4096 {
			return m, errors.New("invalid preview dimensions")
		}
		m.sizes[key] = s
	}
	m.assets = a.Assets
	m.ready = c.Status == "produced"
	if !m.ready && c.Status != "planned" {
		return m, errors.New("invalid collection status")
	}
	for i, item := range a.Assets {
		id := fmt.Sprintf("%s-%03d", collectionID, i+1)
		plan := p.Assets[i]
		if item.ID != id || item.Filename != id+".jpg" || plan.ID != id || strings.TrimSpace(plan.Title) == "" ||
			!status(item.Status) || !status(plan.Status) ||
			item.Source != "" && item.Source != id+".jpg" && item.Source != id+".png" {
			return m, fmt.Errorf("invalid slot %d", i+1)
		}
		if item.Width < 0 || item.Height < 0 || item.SHA256 != "" && !validHash.MatchString(item.SHA256) {
			return m, fmt.Errorf("invalid master metadata for %s", id)
		}
		if item.Status != "produced" || plan.Status != "produced" {
			m.ready = false
		}
	}
	return m, nil
}
func size(s []int, w, h int) bool { return len(s) == 2 && s[0] == w && s[1] == h }
func status(s string) bool        { return s == "planned" || s == "produced" }
