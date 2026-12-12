package collection

import (
	"archive/zip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

var releaseKey = regexp.MustCompile(`^[a-f0-9]{64}$`)

type Checksum struct{ Name, SHA256 string }

// Release validates a staged archive before installing it without replacement.
func (id Identity) Release(dir, key string, out io.Writer, write func(io.Writer) ([]Checksum, error)) error {
	if !id.Valid() || !releaseKey.MatchString(key) {
		return errors.New("invalid release identity")
	}
	f, err := os.CreateTemp(dir, ".zip-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	expected, err := write(f)
	if err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	sum, err := VerifyZIP(f.Name(), expected)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, id.ID+"-"+key+".zip")
	if err = os.Link(f.Name(), path); err != nil {
		if !os.IsExist(err) {
			return err
		}
		existing, err := VerifyZIP(path, expected)
		if err != nil || existing != sum {
			return errors.New("existing archive mismatch")
		}
	}
	fmt.Fprintln(out, filepath.Base(path), sum)
	return nil
}

func VerifyZIP(path string, expected []Checksum) (string, error) {
	bad := errors.New("archive verification failed")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 2<<30 {
		return "", bad
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	z, err := zip.NewReader(f, info.Size())
	if err != nil || len(z.File) != len(expected) {
		return "", bad
	}
	for i, item := range z.File {
		if item.Name != expected[i].Name || item.Method != zip.Store || item.UncompressedSize64 > 64<<20 {
			return "", bad
		}
		r, err := item.Open()
		if err != nil {
			return "", bad
		}
		h := sha256.New()
		_, err = io.Copy(h, r)
		r.Close()
		if err != nil || fmt.Sprintf("%x", h.Sum(nil)) != expected[i].SHA256 {
			return "", bad
		}
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), err
}
