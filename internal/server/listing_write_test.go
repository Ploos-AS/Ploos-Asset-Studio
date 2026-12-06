package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListingWriteGuard(t *testing.T) {
	const addr = "127.0.0.1:8080"
	for _, tc := range []struct {
		password, origin, marker string
		want                     int
	}{
		{"", "http://" + addr, "1", 405},
		{"secret", "", "1", 403},
		{"secret", "http://" + addr, "", 403},
		{"secret", "http://" + addr, "1", 204},
	} {
		h := LocalSecurity(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(204)
		}), addr, tc.password)
		r := httptest.NewRequest("POST", "http://"+addr+"/api/v1/listings", nil)
		r.SetBasicAuth("local", tc.password)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-Asset-Studio-Write", tc.marker)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("got %d, want %d", w.Code, tc.want)
		}
	}
}
