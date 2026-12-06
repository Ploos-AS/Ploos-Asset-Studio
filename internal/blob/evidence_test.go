package blob

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportEvidence(t *testing.T) {
	root := t.TempDir()
	digest, err := ImportEvidence(root, strings.NewReader("synthetic license"))
	if err != nil {
		t.Fatal(err)
	}
	again, err := ImportEvidence(root, strings.NewReader("synthetic license"))
	if err != nil || again != digest {
		t.Fatal("deduplication failed", err)
	}
	if err := os.WriteFile(filepath.Join(root, "evidence", digest[:2], digest), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportEvidence(root, strings.NewReader("synthetic license")); err == nil {
		t.Fatal("corrupt evidence accepted")
	}
	if _, err := ImportEvidence(root, strings.NewReader("")); err == nil {
		t.Fatal("empty evidence accepted")
	}
}
