package server

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

type ListingReader interface {
	ListListings(context.Context, string, int) ([]listing.Revision, error)
	GetListing(context.Context, string, int) (listing.Revision, error)
}

func registerListings(mux *http.ServeMux, reader ListingReader) {
	mux.HandleFunc("GET /api/v1/listings", func(w http.ResponseWriter, r *http.Request) {
		limit := 25
		if raw := r.URL.Query().Get("limit"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 || n > 100 {
				apiError(w, 400, "invalid limit")
				return
			}
			limit = n
		}
		items, err := reader.ListListings(r.Context(), r.URL.Query().Get("after"), limit)
		if err != nil {
			apiError(w, 500, "listing lookup failed")
			return
		}
		if items == nil {
			items = []listing.Revision{}
		}
		next := ""
		if len(items) == limit {
			next = items[len(items)-1].ID
		}
		writeJSON(w, 200, struct {
			Items []listing.Revision `json:"items"`
			Next  string             `json:"next,omitempty"`
		}{items, next})
	})
	mux.HandleFunc("GET /api/v1/listings/{id}/revisions/{revision}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("revision"))
		if err != nil || n < 1 {
			apiError(w, 400, "invalid revision")
			return
		}
		v, err := reader.GetListing(r.Context(), r.PathValue("id"), n)
		if errors.Is(err, sql.ErrNoRows) {
			apiError(w, 404, "listing not found")
			return
		}
		if err != nil {
			apiError(w, 500, "listing lookup failed")
			return
		}
		writeJSON(w, 200, v)
	})
}
