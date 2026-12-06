package listing

import (
	"strings"
	"testing"
	"time"
)

func TestReviewAllows(t *testing.T) {
	now := time.Now().UTC()
	v := Revision{ID: "l1", Revision: 1, AssetID: "a1", VersionID: "v1", SHA256: strings.Repeat("a", 64), BrandID: "b1", Destination: "synthetic", Locale: "nb-NO", Title: "Test", CreatedAt: now}
	p := ChannelProfile{ID: "c1", Revision: 1, Destination: "synthetic", Locales: []string{"nb-NO"}, MaxTitle: 50, MaxDescription: 200, MaxTags: 25, MaxTagLength: 30, SourceURL: "https://example.invalid/rules", VerifiedAt: now, ReviewBy: now.Add(time.Hour)}
	r := Review{ID: "r1", ListingID: v.ID, ListingRevision: 1, ChannelID: p.ID, ChannelRevision: 1, Decision: "approved", Reviewer: "local", ReviewedAt: now}
	if !r.Allows(v, p, now) {
		t.Fatal("valid approval denied")
	}
	if r.Allows(v, p, p.ReviewBy) {
		t.Fatal("stale profile accepted")
	}
	v.Revision++
	if r.Allows(v, p, now) {
		t.Fatal("new listing revision accepted")
	}
	v.Revision--
	p.Revision++
	if r.Allows(v, p, now) {
		t.Fatal("new channel revision accepted")
	}
	p.Revision--
	r.Decision = "revoked"
	if r.Allows(v, p, now) {
		t.Fatal("revoked approval accepted")
	}
}
