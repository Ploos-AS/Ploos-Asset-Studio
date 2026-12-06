package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
)

// LocalSecurity restricts browser access to the configured numeric loopback address.
// Password authentication is optional for trusted local read-only operation.
func LocalSecurity(next http.Handler, addr, password string) http.Handler {
	expected := sha256.Sum256([]byte(password))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+addr {
			http.Error(w, "invalid origin", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !(r.Method == http.MethodPost && (r.URL.Path == "/api/v1/listings" || r.URL.Path == "/api/v1/channels" || r.URL.Path == "/api/v1/listing-reviews" || r.URL.Path == "/api/v1/exports" || r.URL.Path == "/api/v1/evidence" || r.URL.Path == "/api/v1/rights-reviews") && password != "") {
			http.Error(w, "read-only runtime", http.StatusMethodNotAllowed)
			return
		}
		if r.Method == http.MethodPost {
			if r.Header.Get("Origin") != "http://"+addr || r.Header.Get("X-Asset-Studio-Write") != "1" || r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, "invalid write request", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
		}
		if password != "" {
			user, supplied, ok := r.BasicAuth()
			actual := sha256.Sum256([]byte(supplied))
			if !ok || user != "local" || subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="Ploos Asset Studio", charset="UTF-8"`)
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
