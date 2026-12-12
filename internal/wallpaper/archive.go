package wallpaper

import (
	"archive/zip"
	"fmt"
	"io"
	"os"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
)

type checksum = collection.Checksum

func writeZIP(m metadata, root *os.Root, sums []checksum, dst io.Writer) ([]checksum, error) {
	hashes := map[string]string{}
	for _, s := range sums {
		hashes[s.Name] = s.SHA256
	}
	z := zip.NewWriter(dst)
	type member struct{ source, name string }
	var members []member
	for i := 1; i <= m.profile.Count; i++ {
		name := fmt.Sprintf("Wallpapers/%s-%03d.jpg", m.identity.ID, i)
		members = append(members, member{name, name})
	}
	members = append(members, member{"metadata/README.txt", "README.txt"}, member{"metadata/LICENSE.txt", "LICENSE.txt"}, member{"cover.jpg", "Collection-Preview.jpg"})
	var expected []checksum
	for _, m := range members {
		data, err := verified(root, checksum{Name: m.source, SHA256: hashes[m.source]})
		if err != nil {
			return nil, err
		}
		name := m.name
		expected = append(expected, checksum{Name: name, SHA256: hashes[m.source]})
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return nil, err
		}
		if _, err = w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}

	return expected, nil
}
