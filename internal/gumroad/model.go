// Package gumroad coordinates explicit distribution actions on one approved release.
package gumroad

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/wallpaper"
)

const pilot = "CAC-PW-001"
const pilotID = "ZYWL05RqeKFZfaKjb7WBhw=="
const pilotURL = "https://ploos.gumroad.com/l/seezkc"

type Listing struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Summary     string   `json:"summary"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	Price       int64    `json:"price_minor"`
	Currency    string   `json:"currency"`
}

type Reference struct {
	Name string `json:"name"`
	SHA  string `json:"sha256"`
}
type Release struct {
	Digest string    `json:"digest"`
	ZIP    Reference `json:"zip"`
	Cover  Reference `json:"cover"`
}
type Config struct {
	Version    int    `json:"schema_version"`
	Brand      string `json:"brand"`
	Collection string `json:"collection_id"`
	Account    string `json:"account_id"`
	Product    string `json:"product_id"`
	Listing
	Release Release `json:"release"`
}

func (c Config) identity() collection.Identity {
	return collection.Identity{Brand: c.Brand, ID: c.Collection}
}

var identifier = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,120}={0,2}$`)
var hash = regexp.MustCompile(`^[0-9a-f]{64}$`)
var currency = regexp.MustCompile(`^[A-Z]{3}$`)
var secret = regexp.MustCompile(`(?i)(bearer\s|ya29\.|gh[pousr]_|github_pat_|access[_ -]?token|api[_ -]?key|password|client[_ -]?secret|private key|://|[?&](sig|token|key)=)`)
var invalid = errors.New("invalid or sensitive Gumroad distribution profile")
var mismatch = errors.New("Gumroad identity mismatch")
var remoteError = errors.New("Gumroad operation failed, inspect remote state before retrying")

func fingerprint(v any) string { b, _ := json.Marshal(v); return fmt.Sprintf("%x", sha256.Sum256(b)) }

func Parse(b []byte) (Config, error) {
	var c Config
	if len(b) > 65536 || !utf8.Valid(b) || !unique(json.NewDecoder(bytes.NewReader(b)), 0) {
		return c, invalid
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || c.validate() != nil {
		return Config{}, invalid
	}
	return c, nil
}
func (c Config) validate() error {
	if c.Version != 1 || !c.identity().Valid() || !identifier.MatchString(c.Account) || c.Product != "" && !identifier.MatchString(c.Product) || c.Price < 1 || c.Price > 999999999 || !currency.MatchString(c.Currency) || len(c.Tags) < 1 || len(c.Tags) > 30 {
		return invalid
	}
	r := c.Release
	if r.Digest != "" && !hash.MatchString(r.Digest) || r.ZIP != (Reference{}) && (r.ZIP.Name != c.Collection+"-"+r.Digest+".zip" || !hash.MatchString(r.ZIP.SHA)) || r.Cover != (Reference{}) && (r.Cover.Name != c.Collection+"-cover.jpg" || !hash.MatchString(r.Cover.SHA)) {
		return invalid
	}
	if c.Collection == pilot {
		if c.Product != pilotID || c.Title != "Dark Tomorrow" || c.Price != 599 || c.Currency != "USD" {
			return invalid
		}
	} else if c.Product == pilotID || strings.EqualFold(strings.TrimSpace(c.Title), "Dark Tomorrow") {
		return invalid
	}
	seen := map[string]bool{}
	for _, s := range c.Tags {
		k := strings.ToLower(strings.TrimSpace(s))
		if seen[k] || len(s) > 80 {
			return invalid
		}
		seen[k] = true
	}
	for _, v := range append([]string{c.Title, c.Description, c.Summary, c.Category, c.Account}, c.Tags...) {
		if strings.TrimSpace(v) == "" || len(v) > 16000 || secret.MatchString(v) || strings.ContainsAny(v, "\x00\r\x1b") {
			return invalid
		}
	}
	return nil
}

type Capabilities struct{ Create, Update, Delivery, Cover, Integrity, Readiness, Publish bool }
type Account struct {
	ID    string
	Ready bool
}
type Snapshot struct {
	FileSize int64
	ID, URL  string
	Listing
	Published, Variable bool
	Files, Covers       int
	ZIP, Cover          Reference
	Revision            string
}

// Provider implementations must use account-scoped product reads. File names
// or manual attestations alone never constitute Integrity support.
type Provider interface {
	Capabilities() Capabilities
	Account(context.Context) (Account, error)
	Products(context.Context) ([]Snapshot, error)
	Get(context.Context, string) (Snapshot, error)
	Create(context.Context, Listing) (string, error)
	Update(context.Context, string, Listing) error
	Upload(context.Context, string, string, Reference, io.Reader, int64) error
	Publish(context.Context, string) error
}

type assets struct {
	release    Release
	zip, cover wallpaper.Output
}

func resolve(base, source string, c Config) (assets, error) {
	var a assets
	outputs, err := wallpaper.Approved(base, source, c.Release.Digest, c.identity())
	if err != nil {
		return a, errors.New("approved review and matching ZIP required")
	}
	a.release.Digest = c.Release.Digest
	for _, o := range outputs {
		switch o.Group {
		case "Distribution":
			a.zip = o
			a.release.ZIP = Reference{o.Name, o.SHA256}
		case "Previews":
			a.cover = o
			a.release.Cover = Reference{o.Name, o.SHA256}
		}
	}
	if a.zip.Path == "" || a.cover.Path == "" {
		return a, errors.New("missing delivery or promotional cover")
	}
	return a, nil
}

func transfer(ctx context.Context, p Provider, id, kind string, o wallpaper.Output) error {
	st, err := os.Lstat(o.Path)
	if err != nil || !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > 2<<30 {
		return invalid
	}
	f, err := os.Open(o.Path)
	if err != nil {
		return invalid
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil || fmt.Sprintf("%x", h.Sum(nil)) != o.SHA256 {
		return invalid
	}
	if _, err = f.Seek(0, 0); err != nil {
		return invalid
	}
	return p.Upload(ctx, id, kind, Reference{o.Name, o.SHA256}, io.LimitReader(f, st.Size()), st.Size())
}

// Reject duplicate keys before Go's case-insensitive field matching can
// silently replace a product ID, amount or release reference.
func unique(d *json.Decoder, depth int) bool {
	if depth > 8 {
		return false
	}
	t, err := d.Token()
	if err != nil {
		return false
	}
	if t != json.Delim('{') && t != json.Delim('[') {
		return true
	}
	seen := map[string]bool{}
	for d.More() {
		if t == json.Delim('{') {
			token, e := d.Token()
			name, ok := token.(string)
			name = strings.ToLower(name)
			if e != nil || !ok || seen[name] {
				return false
			}
			seen[name] = true
		}
		if !unique(d, depth+1) {
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}
