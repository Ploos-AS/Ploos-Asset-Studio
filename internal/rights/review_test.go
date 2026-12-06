package rights

import (
	"strings"
	"testing"
	"time"
)

func TestAllows(t *testing.T) {
	now := time.Now().UTC()
	s := Scope{AssetID: "a1", VersionID: "v1", SHA256: strings.Repeat("a", 64), Use: "merchandise", Destination: "synthetic-shop", Territory: "NO"}
	r := Review{ID: "r1", AssetID: s.AssetID, VersionID: s.VersionID, SHA256: s.SHA256, Use: s.Use, Destination: s.Destination, Territory: s.Territory, Assessment: "permitted", Decision: "approved", EvidenceRef: "e1", Reviewer: "synthetic-reviewer", ReviewedAt: now}
	if !r.Allows(s, now) {
		t.Fatal("valid review denied")
	}
	other := s
	other.VersionID = "v2"
	if r.Allows(other, now) {
		t.Fatal("approval inherited by derivative")
	}
	other = s
	other.Destination = "other-shop"
	if r.Allows(other, now) {
		t.Fatal("approval inherited by other destination")
	}
	if r.Allows(s, now.Add(-time.Second)) {
		t.Fatal("future review accepted")
	}
	expiry := now.Add(time.Hour)
	r.ExpiresAt = &expiry
	if r.Allows(s, expiry) {
		t.Fatal("expired review accepted")
	}
	r.Decision = "revoked"
	if r.Allows(s, now) {
		t.Fatal("revoked review accepted")
	}
	r.Decision = "approved"
	r.EvidenceRef = ""
	if r.Allows(s, now) {
		t.Fatal("approval without evidence accepted")
	}
}
