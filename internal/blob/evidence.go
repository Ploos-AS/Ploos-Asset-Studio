package blob

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// ImportEvidence stores opaque evidence bytes without rendering or executing them.
func ImportEvidence(root string, src io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(src, MaxBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) == 0 || len(data) > MaxBytes {
		return "", errors.New("invalid evidence size")
	}
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	dir := filepath.Join(root, "evidence", digest[:2])
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, ".evidence-")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return "", err
	}
	if err := f.Sync(); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := os.Link(f.Name(), filepath.Join(dir, digest)); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	if _, err := ReadVerified(root, "evidence", digest); err != nil {
		return "", err
	}
	return digest, nil
}
