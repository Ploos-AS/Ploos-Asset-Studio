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

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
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
	Brand                     string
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
	identity collection.Identity
	profile  document
	raw      map[string][]byte
	assets   []entry
	sizes    map[string][]int
	ready    bool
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
var secret = regexp.MustCompile(`(?i)(ya29\.|1//[A-Za-z0-9_-]{12,}|GOCSPX-|password|passwd|secret|token|api[ _-]?key|authorization|credential|private[ _-]?key|bearer\s|://[^/\s]+@|gh[pousr]_|github_pat_|AKIA[A-Z0-9]{16})`)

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
	return parse(func(name string) ([]byte, error) { return read(root, name, 1<<20) })
}

type Input struct {
	Name          string
	Required      bool
	SHA           string
	Width, Height int
}

// Inputs validates the exact metadata bytes before Drive can select masters.
func Inputs(raw map[string][]byte) (collection.Identity, []Input, error) {
	m, err := parse(func(name string) ([]byte, error) { return raw[name], nil })
	if err != nil {
		return collection.Identity{}, nil, err
	}
	var names []Input
	for _, a := range m.assets {
		if a.Source == "" {
			a.Source = a.Filename
		}
		names = append(names, Input{a.Source, a.Status == "produced", a.SHA256, a.Width, a.Height})
	}
	return m.identity, names, nil
}
func MetadataFiles() []string { return append([]string(nil), files...) }
func parse(get func(string) ([]byte, error)) (metadata, error) {
	m := metadata{raw: map[string][]byte{}, sizes: map[string][]int{"cover": {1920, 1080}, "thumbnail": {1080, 1080}, "pinterest": {1000, 1500}}}
	var docs [4]document
	for i, name := range files {
		b, err := get(name)
		if err != nil || len(b) > 1<<20 || !utf8.Valid(b) || len(bytes.TrimSpace(b)) == 0 || secret.Match(b) {
			return m, fmt.Errorf("invalid or sensitive %s", name)
		}
		m.raw[name] = b
		if i >= 4 {
			continue
		}
		d := &docs[i]
		if !safeJSON(json.NewDecoder(bytes.NewReader(b)), 0) || json.Unmarshal(b, d) != nil || i > 0 && (d.Version != nil && !bytes.Equal(d.Version, docs[0].Version) || d.Collection != docs[0].ID) {
			return m, fmt.Errorf("invalid collection document %s", name)
		}
	}
	c, a, p, g := docs[0], docs[1], docs[2], docs[3]
	if strings.TrimSpace(c.Title) == "" || c.Format != "JPEG" || c.Space != "sRGB" || c.Paid == nil || *c.Paid {
		return m, errors.New("invalid delivery profile")
	}
	switch string(c.Version) {
	case "1":
		if c.Brand != "" && c.Brand != "CAC" && c.Brand != "Cacotopia" || c.ID != collectionID || c.Count != 20 || c.Mark != mark || !size(c.Target, 2160, 4800) || !size(c.Minimum, 1440, 3200) {
			return m, errors.New("invalid pilot collection")
		}
		c.Brand = "CAC"
	case "2":
		if c.ID == collectionID || c.Count < 1 || c.Count > 100 || !watermark.MatchString(c.Mark) || !portrait(c.Target) || !portrait(c.Minimum) ||
			c.Minimum[0] > c.Target[0] || c.Minimum[0]*c.Target[1] != c.Target[0]*c.Minimum[1] {
			return m, errors.New("invalid v2 production profile")
		}
	default:
		return m, errors.New("unsupported collection version")
	}
	m.identity = collection.Identity{Brand: c.Brand, ID: c.ID}
	if !m.identity.Valid() {
		return m, errors.New("invalid collection identity")
	}
	m.profile = c
	if g.Published == nil || *g.Published || g.Price <= 0 || !strings.EqualFold(g.Currency, "usd") {
		return m, errors.New("expected unpublished USD draft")
	}
	if len(a.Assets) != c.Count || len(p.Assets) != c.Count {
		return m, errors.New("manifest and plan counts must match collection")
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
		id := fmt.Sprintf("%s-%03d", c.ID, i+1)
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

var watermark = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9. -]{0,38}[A-Za-z0-9]$`)

func portrait(s []int) bool {
	return len(s) == 2 && s[0] >= 144 && s[1] > s[0] && s[1] <= 16384 && s[0]*s[1] <= 40000000
}

// Validate checks pulled masters before exposing a workspace.
func (a Input) Validate(data []byte) error {
	im, err := decode(data)
	if err != nil {
		return err
	}
	if a.Width != 0 && a.Width != im.Bounds().Dx() || a.Height != 0 && a.Height != im.Bounds().Dy() {
		return errors.New("unexpected master dimensions")
	}
	return nil
}

// DistributionIdentity validates the legacy draft reference before any
// distribution action, including binding a still-planned collection.
func DistributionIdentity(source string) (collection.Identity, string, error) {
	root, err := os.OpenRoot(source)
	if err != nil {
		return collection.Identity{}, "", errors.New("cannot open collection")
	}
	defer root.Close()
	m, err := load(root)
	if err != nil {
		return collection.Identity{}, "", err
	}
	var draft struct {
		Product string `json:"product_id"`
	}
	if json.Unmarshal(m.raw["gumroad.json"], &draft) != nil {
		return collection.Identity{}, "", errors.New("invalid draft reference")
	}
	return m.identity, draft.Product, nil
}
