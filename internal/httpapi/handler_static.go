package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
)

func staticFileServer(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			index := filepath.Join(dir, "index.html")
			if _, err := os.Stat(index); err == nil {
				http.ServeFile(w, r, index)
				return
			}
		}
		http.FileServer(http.Dir(dir)).ServeHTTP(w, r)
	})
}
