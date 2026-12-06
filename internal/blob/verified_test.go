package blob

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestReadVerified(t *testing.T) {
	root := t.TempDir()
	data := []byte("synthetic evidence")
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	dir := filepath.Join(root, "evidence", digest[:2])
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, digest)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadVerified(root, "evidence", digest)
	if err != nil || string(got) != string(data) {
		t.Fatalf("verified read: %q %v", got, err)
	}
	if err := os.WriteFile(path, []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadVerified(root, "evidence", digest); err == nil {
		t.Fatal("tampered content accepted")
	}
	if _, err := ReadVerified(root, "../escape", digest); err == nil {
		t.Fatal("invalid namespace accepted")
	}
}
