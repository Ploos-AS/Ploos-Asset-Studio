package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUI(t *testing.T) {
	h := AssetHandler(fakeAssets{})
	for _, path := range []string{"/", "/ui/style.css", "/ui/app.js"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}
