package wallpaper

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
)

// Output is a verified release member, never a master or internal document.
type Output struct{ Group, Name, Path, SHA256 string }

// Approved re-renders from source without writing. A review alone is insufficient:
// the operator must already have released the exact canonical archive.
func Approved(base, source, key string, want collection.Identity) ([]Output, error) {
	if !validHash.MatchString(key) {
		return nil, errors.New("release digest required")
	}
	var outputs []Output
	o := Options{Data: base, Source: source, Dry: true, Approve: key}
	o.verify = func(m metadata, sums []checksum) error {
		if m.identity != want {
			return errors.New("release identity mismatch")
		}
		dir, err := m.directory(base, false)
		if err != nil {
			return err
		}
		review, err := collection.Private(dir, false, "review-"+key)
		if err != nil {
			return err
		}
		root, err := os.OpenRoot(review)
		if err != nil {
			return err
		}
		defer root.Close()
		for _, s := range sums {
			if _, err := verified(root, s); err != nil {
				return err
			}
			group := ""
			switch s.Name {
			case "cover.jpg":
				group = "Previews"
			case "thumbnail.jpg", "pinterest.jpg":
				group = "Marketing"
			default:
				if strings.HasPrefix(s.Name, "Wallpapers/") {
					group = "Wallpapers"
				}
			}
			if group != "" {
				name := filepath.Base(s.Name)
				if group != "Wallpapers" {
					name = want.ID + "-" + name
				}
				outputs = append(outputs, Output{group, name, filepath.Join(review, s.Name), s.SHA256})
			}
		}
		h := sha256.New()
		expected, err := writeZIP(m, root, sums, h)
		if err != nil {
			return err
		}
		name := want.ID + "-" + key + ".zip"
		path := filepath.Join(dir, name)
		sum, err := collection.VerifyZIP(path, expected)
		if err != nil || sum != fmt.Sprintf("%x", h.Sum(nil)) {
			return errors.New("matching approved ZIP required")
		}
		outputs = append(outputs, Output{"Distribution", name, path, sum})
		return nil
	}
	if err := Run(o, io.Discard); err != nil {
		return nil, err
	}
	return outputs, nil
}
