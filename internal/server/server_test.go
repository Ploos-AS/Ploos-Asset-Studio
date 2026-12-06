package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	for _, path := range []string{"/healthz", "/readyz"} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s: unexpected response %d", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/healthz", nil))
	if w.Code != 405 {
		t.Fatalf("unexpected status %d", w.Code)
	}
}

func TestValidateAddress(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8080", "[::1]:8080"} {
		if err := ValidateAddress(addr); err != nil {
			t.Fatal(err)
		}
	}
	for _, addr := range []string{"0.0.0.0:8080", ":8080", "127.0.0.1:0", "localhost:8080"} {
		if ValidateAddress(addr) == nil {
			t.Fatalf("accepted %s", addr)
		}
	}
}
