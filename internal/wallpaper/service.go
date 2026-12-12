package wallpaper

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
)

type Options struct {
	Source, Data, Approve string
	verify                func(metadata, []checksum) error
	Dry, ImportOnly       bool
}

type build struct {
	dir  string
	sums []checksum
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (b *build) add(name string, data []byte) error {
	if len(data) > 64<<20 {
		return errors.New("output too large")
	}
	b.sums = append(b.sums, checksum{Name: name, SHA256: digest(data)})
	if b.dir == "" {
		return nil
	}
	path := filepath.Join(b.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func Run(o Options, out io.Writer) error { return run(o, out, policy{}) }
func run(o Options, out io.Writer, p policy) error {
	if o.Data == "" || o.ImportOnly && o.Approve != "" {
		return errors.New("invalid build options")
	}
	root, err := os.OpenRoot(o.Source)
	if err != nil {
		return errors.New("cannot open collection")
	}
	defer root.Close()
	m, err := load(root)
	if err != nil {
		return err
	}
	if !o.ImportOnly && !m.ready {
		return errors.New("planned collection or assets, use --import-only")
	}
	var b build
	if !o.Dry {
		o.Data, err = m.directory(o.Data, true)
		if err != nil {
			return err
		}
		if o.Approve == "" {
			b.dir, err = os.MkdirTemp(o.Data, ".wallpaper-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(b.dir)
		}
	}
	for _, name := range files {
		if err = b.add("metadata/"+name, m.raw[name]); err != nil {
			return err
		}
	}
	kind := "import"
	if !o.ImportOnly {
		kind = "review"
		seen := map[string]bool{}
		for i, item := range m.assets {
			if err = b.render(root, o, p, item, m, i, seen, out); err != nil {
				return fmt.Errorf("%s: %w", item.ID, err)
			}
		}
	}
	report, err := json.MarshalIndent(b.sums, "", "  ")
	if err != nil {
		return err
	}
	key := digest(report)
	fmt.Fprintln(out, kind, key)
	if o.Approve != "" && o.Approve != key {
		return errors.New("visual approval does not match build")
	}
	if o.verify != nil {
		return o.verify(m, append(b.sums, checksum{Name: "checksums.json", SHA256: key}))
	}
	if o.Dry {
		return nil
	}
	dest := filepath.Join(o.Data, kind+"-"+key)
	if err = b.add("checksums.json", report); err != nil {
		return err
	}
	if o.Approve == "" {
		if _, err = os.Lstat(dest); os.IsNotExist(err) {
			if err = os.Rename(b.dir, dest); err != nil {
				return err
			}
		}
	}
	st, err := os.Lstat(dest)
	if err != nil || !st.IsDir() {
		return errors.New("review directory required")
	}
	reviewed, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer reviewed.Close()
	for _, s := range b.sums {
		if _, err = verified(reviewed, s); err != nil {
			return err
		}
	}
	if o.Approve != "" {
		return m.identity.Release(o.Data, key, out, func(dst io.Writer) ([]checksum, error) { return writeZIP(m, reviewed, b.sums, dst) })
	}
	return nil
}

func verified(root *os.Root, s checksum) ([]byte, error) {
	data, err := read(root, s.Name, 64<<20)
	if err != nil || digest(data) != s.SHA256 {
		return nil, errors.New("review file missing or changed")
	}
	return data, nil
}

func (b *build) render(root *os.Root, o Options, p policy, a entry, m metadata, i int, seen map[string]bool, out io.Writer) error {
	if a.Source == "" {
		a.Source = a.Filename
	}
	data, err := read(root, a.Source, blob.MaxBytes)
	if err != nil {
		return err
	}
	sum := digest(data)
	if seen[sum] {
		return errors.New("duplicate master")
	}
	seen[sum] = true
	im, err := decode(data)
	if err != nil {
		return err
	}
	r := im.Bounds()
	if a.SHA256 != "" && a.SHA256 != sum || a.Width != 0 && a.Width != r.Dx() || a.Height != 0 && a.Height != r.Dy() {
		return errors.New("master metadata mismatch")
	}
	profile, x, y := m.geometry()
	if p.target == 0 {
		p = profile
	}
	crop, n, err := p.fit(r, a, x, y)
	if err != nil {
		return err
	}
	if !o.Dry {
		// Check existing path components before using the private blob store.
		for _, part := range []string{"originals", filepath.Join("originals", sum[:2]), filepath.Join("originals", sum[:2], sum)} {
			info, e := os.Lstat(filepath.Join(o.Data, part))
			if os.IsNotExist(e) {
				break
			}
			if e != nil || info.Mode()&os.ModeSymlink != 0 || (!info.IsDir() && !info.Mode().IsRegular()) {
				return errors.New("unsafe original path")
			}
		}
		if _, err = blob.Import(o.Data, bytes.NewReader(data)); err != nil {
			return err
		}
	}
	record := fmt.Sprintf("%s %s %s native=%dx%d crop=%v output=%dx%d scale=%.6f\n", a.ID, a.Source, sum, r.Dx(), r.Dy(), crop, x*n, y*n, float64(x*n)/float64(crop.Dx()))
	fmt.Fprint(out, record)
	if err = b.add("provenance/"+a.ID+".txt", []byte(record)); err != nil {
		return err
	}
	paid := scale(im, crop, x*n, y*n)
	jpg, err := encode(paid)
	if err != nil {
		return err
	}
	hash := digest(jpg)
	if slices.ContainsFunc(b.sums, func(s checksum) bool { return s.SHA256 == hash }) {
		return errors.New("duplicate delivery")
	}
	if err = b.add("Wallpapers/"+a.Filename, jpg); err != nil {
		return err
	}
	if i == 0 {
		for _, name := range []string{"cover", "thumbnail", "pinterest"} {
			data, err := preview(paid, m.sizes[name], m.profile.Mark)
			if err != nil {
				return err
			}
			if err = b.add(name+".jpg", data); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m metadata) directory(base string, create bool) (string, error) {
	if string(m.profile.Version) == "1" {
		return collection.Private(base, create)
	}
	return collection.Private(base, create, "collections", m.identity.Namespace())
}
