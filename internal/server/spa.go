package server

import (
	"io/fs"
	"net/http"
)

func SpaFallback(h http.Handler, assets fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			h.ServeHTTP(w, r)
			return
		}
		if _, err := fs.Stat(assets, path[1:]); err == nil {
			h.ServeHTTP(w, r)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		h.ServeHTTP(w, r2)
	})
}
