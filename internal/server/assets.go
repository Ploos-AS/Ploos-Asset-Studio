package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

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
	if manager, ok := reader.(ChannelReviewStore); ok {
		registerChannelReviews(mux, manager)
	}
	if listings, ok := reader.(ListingReader); ok {
		registerListings(mux, listings)
		if writer, ok := reader.(ListingWriter); ok {
			registerListingWrites(mux, writer)
		}
	}
	if len(roots) == 1 && roots[0] != "" {
		registerThumbnails(mux, reader, roots[0])
		if manager, ok := reader.(RightsStore); ok {
			registerRights(mux, manager, roots[0])
		}
		if exporter, ok := reader.(ExportStore); ok {
			registerExports(mux, exporter, roots[0])
		}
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
		q := r.URL.Query()
		f := asset.Search{Query: strings.TrimSpace(q.Get("q")), Brand: strings.TrimSpace(q.Get("brand")), Collection: strings.TrimSpace(q.Get("collection")), Tag: strings.TrimSpace(q.Get("tag")), Source: strings.TrimSpace(q.Get("source")), Tool: strings.TrimSpace(q.Get("tool"))}
		for _, value := range []string{f.Query, f.Brand, f.Collection, f.Tag, f.Source, f.Tool} {
			if len(value) > 512 {
				apiError(w, 400, "filter too long")
				return
			}
		}
		var items []asset.Manifest
		var err error
		if f == (asset.Search{}) {
			items, err = reader.List(r.Context(), q.Get("after"), limit)
		} else if searcher, ok := reader.(interface {
			Search(context.Context, asset.Search, string, int) ([]asset.Manifest, error)
		}); ok {
			items, err = searcher.Search(r.Context(), f, q.Get("after"), limit)
		} else {
			apiError(w, 501, "search unavailable")
			return
		}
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
