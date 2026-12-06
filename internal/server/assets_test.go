package server

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/asset"
)

type fakeAssets struct{}

func (fakeAssets) Get(_ context.Context, id string) (asset.Manifest, error) {
	if id != "a1" {
		return asset.Manifest{}, sql.ErrNoRows
	}
	return asset.Manifest{ID: id, Title: "Synthetic"}, nil
}

func (fakeAssets) List(_ context.Context, after string, _ int) ([]asset.Manifest, error) {
	if after != "" {
		return nil, nil
	}
	return []asset.Manifest{{ID: "a1", Title: "Synthetic"}}, nil
}

func TestAssetHandler(t *testing.T) {
	h := AssetHandler(fakeAssets{})
	for _, tc := range []struct {
		path string
		code int
		body string
	}{
		{"/api/v1/assets?limit=1", 200, `"next":"a1"`},
		{"/api/v1/assets?after=a1", 200, `"items":[]`},
		{"/api/v1/assets/a1", 200, "Synthetic"},
		{"/api/v1/assets/missing", 404, "asset not found"},
		{"/api/v1/assets?limit=101", 400, "invalid limit"},
		{"/healthz", 200, "ok"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.body) {
			t.Fatalf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
	}
}
