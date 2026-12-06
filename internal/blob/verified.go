package blob

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// ReadVerified reads immutable content from a trusted private data root.
// Only the returned bytes, not a subsequent read of the path, are verified.
func ReadVerified(root, namespace, digest string) ([]byte, error) {
	if namespace != "originals" && namespace != "evidence" {
		return nil, errors.New("invalid content namespace")
	}
	raw, err := hex.DecodeString(digest)
	if err != nil || len(raw) != 32 || hex.EncodeToString(raw) != digest {
		return nil, errors.New("invalid digest")
	}
	path := filepath.Join(root, namespace, digest[:2], digest)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxBytes {
		return nil, errors.New("invalid content file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, errors.New("content file changed")
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if len(data) == 0 || len(data) > MaxBytes || hex.EncodeToString(sum[:]) != digest {
		return nil, errors.New("content integrity check failed")
	}
	return data, nil
}
