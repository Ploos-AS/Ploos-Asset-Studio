package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
)

type AssetReader interface {
	Get(context.Context, string) (asset.Manifest, error)
	List(context.Context, string, int) ([]asset.Manifest, error)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func apiError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// AssetHandler is intended for trusted local callers only.
// Remote access requires authentication and authorization.
func AssetHandler(reader AssetReader, roots ...string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", Handler())
	registerUI(mux)
	if len(roots) == 1 && roots[0] != "" {
		registerThumbnails(mux, reader, roots[0])
	}
	mux.HandleFunc("GET /api/v1/assets", func(w http.ResponseWriter, r *http.Request) {
		limit := 25
		if raw := r.URL.Query().Get("limit"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 || n > 100 {
				apiError(w, http.StatusBadRequest, "invalid limit")
				return
			}
			limit = n
		}
		items, err := reader.List(r.Context(), r.URL.Query().Get("after"), limit)
		if err != nil {
			apiError(w, http.StatusInternalServerError, "asset lookup failed")
			return
		}
		if items == nil {
			items = []asset.Manifest{}
		}
		next := ""
		if len(items) == limit {
			next = items[len(items)-1].ID
		}
		writeJSON(w, http.StatusOK, struct {
			Items []asset.Manifest `json:"items"`
			Next  string           `json:"next,omitempty"`
		}{items, next})
	})
	mux.HandleFunc("GET /api/v1/assets/{id}", func(w http.ResponseWriter, r *http.Request) {
		m, err := reader.Get(r.Context(), r.PathValue("id"))
		if errors.Is(err, sql.ErrNoRows) {
			apiError(w, http.StatusNotFound, "asset not found")
			return
		}
		if err != nil {
			apiError(w, http.StatusInternalServerError, "asset lookup failed")
			return
		}
		writeJSON(w, http.StatusOK, m)
	})
	return mux
}
