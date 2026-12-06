package server

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ExportStore interface {
	ExportSnapshot(context.Context, string, string, string, string) ([]byte, error)
}

func registerExports(mux *http.ServeMux, store ExportStore, root string) {
	slot := make(chan struct{}, 1)
	mux.HandleFunc("POST /api/v1/exports", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			ListingID string `json:"listing_id"`
			ChannelID string `json:"channel_id"`
			Territory string `json:"territory"`
		}
		if !decodeManagement(w, r, &request) {
			return
		}
		for _, value := range []string{request.ListingID, request.ChannelID, request.Territory} {
			if strings.TrimSpace(value) == "" || len(value) > 512 {
				apiError(w, 400, "invalid export scope")
				return
			}
		}
		select {
		case slot <- struct{}{}:
			defer func() { <-slot }()
		default:
			apiError(w, 503, "export busy")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		data, err := store.ExportSnapshot(ctx, root, request.ListingID, request.ChannelID, request.Territory)
		if err != nil || ctx.Err() != nil || len(data) == 0 {
			apiError(w, 409, "export unavailable or not authorized")
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename=product-export.zip")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.WriteHeader(200)
		_, _ = w.Write(data)
	})
}
