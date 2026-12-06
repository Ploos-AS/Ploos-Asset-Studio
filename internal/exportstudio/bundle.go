package exportstudio

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

// Bundle encodes prepared content. It does not authorize commercial release.
func Bundle(v listing.Revision, original []byte) ([]byte, error) {
	if err := v.Validate(); err != nil {
		return nil, err
	}
	if len(original) == 0 || len(original) > blob.MaxBytes {
		return nil, errors.New("invalid original size")
	}
	sum := sha256.Sum256(original)
	if hex.EncodeToString(sum[:]) != v.SHA256 {
		return nil, errors.New("original digest mismatch")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(original))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width) > blob.MaxPixels/int64(cfg.Height) {
		return nil, errors.New("invalid image")
	}
	if format != "png" && format != "jpeg" {
		return nil, errors.New("unsupported image format")
	}
	if _, _, err := image.Decode(bytes.NewReader(original)); err != nil {
		return nil, err
	}
	metadata, err := json.MarshalIndent(map[string]any{
		"title": v.Title, "description": v.Description, "tags": v.Tags,
		"destination": v.Destination, "locale": v.Locale,
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	ext := format
	if ext == "jpeg" {
		ext = "jpg"
	}
	names := []string{"original." + ext, "listing.json", "listing.txt"}
	files := [][]byte{original, metadata, []byte(v.Title + "\n\n" + v.Description + "\n\n" + strings.Join(v.Tags, ", ") + "\n")}
	checksums := make(map[string]string)
	for i, name := range names {
		hash := sha256.Sum256(files[i])
		checksums[name] = hex.EncodeToString(hash[:])
	}
	manifest, err := json.MarshalIndent(map[string]any{
		"schema_version": 1, "listing_id": v.ID, "listing_revision": v.Revision,
		"asset_id": v.AssetID, "version_id": v.VersionID, "sha256": checksums,
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	names = append(names, "manifest.json")
	files = append(files, manifest)
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for i, name := range names {
		w, err := z.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(files[i]); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
