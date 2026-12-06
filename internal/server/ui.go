package server

import (
	"embed"
	"net/http"
)

//go:embed web/index.html web/style.css web/app.js
var webFiles embed.FS

func registerUI(mux *http.ServeMux) {
	for route, file := range map[string]string{"/{$}": "index.html", "/ui/style.css": "style.css", "/ui/app.js": "app.js"} {
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Cache-Control", "no-store")
			http.ServeFileFS(w, r, webFiles, "web/"+file)
		})
	}
}
