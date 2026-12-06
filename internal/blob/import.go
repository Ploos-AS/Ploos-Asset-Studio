package blob

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
)

const MaxBytes = 32 << 20
const MaxPixels = 40_000_000

type Original struct {
	SHA256 string
	Format string
	Width  int
	Height int
	Size   int64
}

// Import stores validated image bytes under their digest.
// root must be a trusted private directory, not writable by other users.
func Import(root string, src io.Reader) (Original, error) {
	data, err := io.ReadAll(io.LimitReader(src, MaxBytes+1))
	if err != nil {
		return Original{}, err
	}
	if len(data) > MaxBytes {
		return Original{}, errors.New("image exceeds byte limit")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Original{}, err
	}
	if (format != "png" && format != "jpeg") || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width) > MaxPixels/int64(cfg.Height) {
		return Original{}, errors.New("unsupported image or dimensions")
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return Original{}, err
	}
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	dir := filepath.Join(root, "originals", digest[:2])
	if err := os.MkdirAll(dir, 0700); err != nil {
		return Original{}, err
	}
	dest := filepath.Join(dir, digest)
	tmp, err := os.CreateTemp(dir, ".import-*")
	if err != nil {
		return Original{}, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err := tmp.Write(data); err != nil {
		return Original{}, err
	}
	if err := tmp.Sync(); err != nil {
		return Original{}, err
	}
	if err := tmp.Close(); err != nil {
		return Original{}, err
	}
	if err := os.Link(tmp.Name(), dest); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return Original{}, err
		}
		existing, err := os.Open(dest)
		if err != nil {
			return Original{}, err
		}
		defer existing.Close()
		h := sha256.New()
		n, err := io.Copy(h, io.LimitReader(existing, MaxBytes+1))
		if err != nil || n != int64(len(data)) || !bytes.Equal(h.Sum(nil), sum[:]) {
			return Original{}, errors.New("existing original does not match digest")
		}
	}
	return Original{SHA256: digest, Format: format, Width: cfg.Width, Height: cfg.Height, Size: int64(len(data))}, nil
}
