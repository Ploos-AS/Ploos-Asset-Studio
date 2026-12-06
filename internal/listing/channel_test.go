package listing

import (
	"strings"
	"testing"
	"time"
)

func TestChannelCheck(t *testing.T) {
	now := time.Now().UTC()
	p := ChannelProfile{ID: "synthetic", Revision: 1, Destination: "synthetic", Locales: []string{"nb-NO"}, MaxTitle: 3, MaxDescription: 20, MaxTags: 1, MaxTagLength: 5, RequireDescription: true, SourceURL: "https://example.invalid/rules", VerifiedAt: now, ReviewBy: now.Add(time.Hour)}
	v := Revision{ID: "l1", Revision: 1, AssetID: "a1", VersionID: "v1", SHA256: strings.Repeat("a", 64), BrandID: "b1", Destination: "synthetic", Locale: "nb-NO", Title: "ÆØÅ", Description: "Test", CreatedAt: now}
	if issues := p.Check(v, now); len(issues) != 0 {
		t.Fatal(issues)
	}
	if issues := p.Check(v, p.ReviewBy); len(issues) == 0 {
		t.Fatal("stale rules accepted")
	}
	v.Title = "ÆØÅx"
	v.Locale = "en-US"
	v.Tags = []string{"longer", "extra"}
	if issues := p.Check(v, now); len(issues) != 4 {
		t.Fatal(issues)
	}
}
