package server

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/blob"
)

func registerThumbnails(mux *http.ServeMux, reader AssetReader, root string) {
	slot := make(chan struct{}, 1)
	mux.HandleFunc("GET /api/v1/assets/{id}/versions/{version}/thumbnail", func(w http.ResponseWriter, r *http.Request) {
		m, err := reader.Get(r.Context(), r.PathValue("id"))
		if errors.Is(err, sql.ErrNoRows) {
			apiError(w, 404, "asset not found")
			return
		}
		if err != nil {
			apiError(w, 500, "asset lookup failed")
			return
		}
		for _, v := range m.Versions {
			if v.ID != r.PathValue("version") {
				continue
			}
			select {
			case slot <- struct{}{}:
				defer func() { <-slot }()
			default:
				apiError(w, 503, "preview busy")
				return
			}
			data, err := blob.Thumbnail(root, v.SHA256)
			if err != nil {
				apiError(w, 500, "preview unavailable")
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Cache-Control", "private, no-store")
			_, _ = w.Write(data)
			return
		}
		apiError(w, 404, "version not found")
	})
}
