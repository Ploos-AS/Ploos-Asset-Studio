package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

type ListingWriter interface {
	AppendListing(context.Context, listing.Revision) error
}

func registerListingWrites(mux *http.ServeMux, writer ListingWriter) {
	mux.HandleFunc("POST /api/v1/listings", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var v listing.Revision
		if err := decoder.Decode(&v); err != nil {
			apiError(w, 400, "invalid listing body")
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			apiError(w, 400, "unexpected trailing data")
			return
		}
		v.CreatedAt = time.Now().UTC()
		if err := v.Validate(); err != nil {
			apiError(w, 400, "invalid listing")
			return
		}
		if err := writer.AppendListing(r.Context(), v); err != nil {
			apiError(w, 409, "listing could not be appended")
			return
		}
		writeJSON(w, 201, v)
	})
}
