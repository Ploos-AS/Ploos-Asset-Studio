package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/listing"
)

type ChannelReviewStore interface {
	AppendChannel(context.Context, listing.ChannelProfile) error
	GetChannel(context.Context, string, int) (listing.ChannelProfile, error)
	GetListing(context.Context, string, int) (listing.Revision, error)
	AppendListingReview(context.Context, listing.Review) error
	CurrentListingReview(context.Context, string) (listing.Review, error)
}

func decodeManagement(w http.ResponseWriter, r *http.Request, target any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
	d.DisallowUnknownFields()
	if d.Decode(target) != nil || d.Decode(new(any)) != io.EOF {
		apiError(w, 400, "invalid JSON body")
		return false
	}
	return true
}

func registerChannelReviews(mux *http.ServeMux, store ChannelReviewStore) {
	mux.HandleFunc("POST /api/v1/channels", func(w http.ResponseWriter, r *http.Request) {
		var p listing.ChannelProfile
		if !decodeManagement(w, r, &p) {
			return
		}
		if p.Validate() != nil || p.VerifiedAt.After(time.Now()) {
			apiError(w, 400, "invalid channel profile")
			return
		}
		if store.AppendChannel(r.Context(), p) != nil {
			apiError(w, 409, "channel revision could not be appended")
			return
		}
		writeJSON(w, 201, p)
	})
	mux.HandleFunc("GET /api/v1/channels/{id}/revisions/{revision}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("revision"))
		if err != nil || n < 1 {
			apiError(w, 400, "invalid revision")
			return
		}
		p, err := store.GetChannel(r.Context(), r.PathValue("id"), n)
		if err != nil {
			managementLookupError(w, err)
			return
		}
		writeJSON(w, 200, p)
	})
	mux.HandleFunc("GET /api/v1/listing-validation", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		lr, e1 := strconv.Atoi(q.Get("listing_revision"))
		cr, e2 := strconv.Atoi(q.Get("channel_revision"))
		if e1 != nil || e2 != nil || lr < 1 || cr < 1 {
			apiError(w, 400, "invalid revision")
			return
		}
		v, err := store.GetListing(r.Context(), q.Get("listing_id"), lr)
		if err != nil {
			managementLookupError(w, err)
			return
		}
		p, err := store.GetChannel(r.Context(), q.Get("channel_id"), cr)
		if err != nil {
			managementLookupError(w, err)
			return
		}
		issues := p.Check(v, time.Now().UTC())
		writeJSON(w, 200, map[string]any{"valid": len(issues) == 0, "issues": issues})
	})
	mux.HandleFunc("POST /api/v1/listing-reviews", func(w http.ResponseWriter, r *http.Request) {
		var review listing.Review
		if !decodeManagement(w, r, &review) {
			return
		}
		review.Reviewer = "local"
		review.ReviewedAt = time.Now().UTC()
		if review.Validate() != nil {
			apiError(w, 400, "invalid review")
			return
		}
		if store.AppendListingReview(r.Context(), review) != nil {
			apiError(w, 409, "review could not be appended")
			return
		}
		writeJSON(w, 201, review)
	})
	mux.HandleFunc("GET /api/v1/listings/{id}/review", func(w http.ResponseWriter, r *http.Request) {
		review, err := store.CurrentListingReview(r.Context(), r.PathValue("id"))
		if err != nil {
			managementLookupError(w, err)
			return
		}
		writeJSON(w, 200, review)
	})
}

func managementLookupError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		apiError(w, 404, "record not found")
		return
	}
	apiError(w, 500, "record lookup failed")
}
