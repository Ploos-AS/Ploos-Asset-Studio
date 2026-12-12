// Package collection owns collection identities and private filesystem boundaries.
package collection

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Identity struct{ Brand, ID string }

var brand = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,15}$`)
var id = regexp.MustCompile(`^[A-Z][A-Z0-9]*(-[A-Z0-9]+)+$`)

func (c Identity) Valid() bool {
	return brand.MatchString(c.Brand) && len(c.ID) <= 64 && id.MatchString(c.ID) && strings.HasPrefix(c.ID, c.Brand+"-")
}

func (c Identity) Namespace() string { return c.Brand + "_" + c.ID }

// Private checks each managed component before descending. The parent of
// base must be trusted and stable for the duration of the operation.
func Private(base string, create bool, parts ...string) (string, error) {
	if base == "" {
		return "", errors.New("private workspace required")
	}
	path := base
	for i := 0; i <= len(parts); i++ {
		if i > 0 {
			part := parts[i-1]
			if !filepath.IsLocal(part) || filepath.Base(part) != part || part == "." {
				return "", errors.New("unsafe workspace component")
			}
			path = filepath.Join(path, part)
		}
		if create {
			if err := os.MkdirAll(path, 0700); err != nil {
				return "", err
			}
		}
		st, err := os.Lstat(path)
		if err != nil {
			return "", err
		}
		if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
			return "", errors.New("private directory required")
		}
	}
	return path, nil
}
