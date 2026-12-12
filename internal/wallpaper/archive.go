package wallpaper

import (
	"archive/zip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func archive(root *os.Root, sums []checksum, dir, key string, out io.Writer) error {
	hashes := map[string]string{}
	for _, s := range sums {
		hashes[s.Name] = s.SHA256
	}
	f, err := os.CreateTemp(dir, ".zip-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	z := zip.NewWriter(f)
	type member struct{ source, name string }
	var members []member
	for i := 1; i <= 20; i++ {
		name := fmt.Sprintf("Wallpapers/%s-%03d.jpg", collectionID, i)
		members = append(members, member{name, name})
	}
	members = append(members, member{"metadata/README.txt", "README.txt"}, member{"metadata/LICENSE.txt", "LICENSE.txt"}, member{"cover.jpg", "Collection-Preview.jpg"})
	var expected []checksum
	for _, m := range members {
		data, err := verified(root, checksum{m.source, hashes[m.source]})
		if err != nil {
			return err
		}
		name := m.name
		expected = append(expected, checksum{name, hashes[m.source]})
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return err
		}
		if _, err = w.Write(data); err != nil {
			return err
		}
	}
	if err = z.Close(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	sum, err := verifyZIP(f.Name(), expected)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, collectionID+"-"+key+".zip")
	if err = os.Link(f.Name(), path); err != nil {
		if !os.IsExist(err) {
			return err
		}
		existing, err := verifyZIP(path, expected)
		if err != nil || existing != sum {
			return errors.New("existing archive mismatch")
		}
	}
	fmt.Fprintln(out, filepath.Base(path), sum)
	return nil
}

func verifyZIP(path string, expected []checksum) (string, error) {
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
