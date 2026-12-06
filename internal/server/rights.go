package server

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/rights"
)

type RightsStore interface {
	ImportEvidence(context.Context, string, rights.Evidence, io.Reader) (rights.Evidence, error)
	GetEvidence(context.Context, string) (rights.Evidence, error)
	RecordRightsReview(context.Context, string, rights.Review) error
	CurrentReview(context.Context, rights.Scope) (rights.Review, error)
}

func registerRights(mux *http.ServeMux, store RightsStore, root string) {
	mux.HandleFunc("POST /api/v1/evidence", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Evidence rights.Evidence `json:"evidence"`
			Content  []byte          `json:"content"`
		}
		if !decodeManagement(w, r, &request) {
			return
		}
		if len(request.Content) == 0 || len(request.Content) > 64<<10 {
			apiError(w, 400, "invalid evidence size")
			return
		}
		e, err := store.ImportEvidence(r.Context(), root, request.Evidence, bytes.NewReader(request.Content))
		if err != nil {
			apiError(w, 409, "evidence import failed")
			return
		}
		writeJSON(w, 201, e)
	})
	mux.HandleFunc("GET /api/v1/evidence/{id}", func(w http.ResponseWriter, r *http.Request) {
		e, err := store.GetEvidence(r.Context(), r.PathValue("id"))
		if err != nil {
			managementLookupError(w, err)
			return
		}
		writeJSON(w, 200, e)
	})
	mux.HandleFunc("POST /api/v1/rights-reviews", func(w http.ResponseWriter, r *http.Request) {
		var review rights.Review
		if !decodeManagement(w, r, &review) {
			return
		}
		review.Reviewer = "local"
		review.ReviewedAt = time.Now().UTC()
		if review.Validate() != nil {
			apiError(w, 400, "invalid rights review")
			return
		}
		if err := store.RecordRightsReview(r.Context(), root, review); err != nil {
			apiError(w, 409, "rights review could not be recorded")
			return
		}
		writeJSON(w, 201, review)
	})
	mux.HandleFunc("GET /api/v1/rights-reviews/current", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		scope := rights.Scope{AssetID: q.Get("asset_id"), VersionID: q.Get("version_id"), SHA256: q.Get("sha256"), Use: q.Get("use"), Destination: q.Get("destination"), Territory: q.Get("territory")}
		for _, value := range []string{scope.AssetID, scope.VersionID, scope.SHA256, scope.Use, scope.Destination, scope.Territory} {
			if strings.TrimSpace(value) == "" || len(value) > 512 {
				apiError(w, 400, "invalid rights scope")
				return
			}
		}
		review, err := store.CurrentReview(r.Context(), scope)
		if err != nil {
			managementLookupError(w, err)
			return
		}
		writeJSON(w, 200, review)
	})
}
