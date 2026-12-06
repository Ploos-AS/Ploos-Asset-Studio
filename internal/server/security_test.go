package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalSecurity(t *testing.T) {
	const addr = "127.0.0.1:8080"
	h := LocalSecurity(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), addr, "synthetic-password")
	for _, tc := range []struct {
		host, origin, method, password string
		want                           int
	}{
		{addr, "", "GET", "synthetic-password", 200},
		{"example.invalid", "", "GET", "synthetic-password", 403},
		{addr, "https://example.invalid", "GET", "synthetic-password", 403},
		{addr, "", "POST", "synthetic-password", 405},
		{addr, "", "GET", "", 401},
		{addr, "", "GET", "wrong", 401},
	} {
		r := httptest.NewRequest(tc.method, "http://"+addr+"/", nil)
		r.Host = tc.host
		r.Header.Set("Origin", tc.origin)
		if tc.password != "" {
			r.SetBasicAuth("local", tc.password)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%+v: got %d", tc, w.Code)
		}
	}
}
