package asset

import (
	"strings"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	m := Manifest{SchemaVersion: 1, ID: "asset-1", Title: "Synthetic", Versions: []Version{{ID: "v1", SHA256: strings.Repeat("a", 64), ImportedAt: time.Now(), Provenance: Provenance{Source: "unknown"}}}}
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	m.Versions[0].ParentID = "v1"
	if m.Validate() == nil {
		t.Fatal("accepted invalid lineage")
	}
	m.Versions[0].ParentID = ""
	m.Versions[0].SHA256 = "invalid"
	if m.Validate() == nil {
		t.Fatal("accepted invalid digest")
	}
}
