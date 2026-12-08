package web

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

//go:embed all:dist
var distFS embed.FS

//go:embed fallback.html
var fallbackHTML []byte

const (
	indexFile       = "index.html"
	assetsPrefix    = "assets/"
	immutableCache  = "public, max-age=31536000, immutable"
	revalidateCache = "no-cache"
)

func Handler() http.Handler {
	dist, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	index, err := fs.ReadFile(dist, indexFile)
	if err != nil {
		index = fallbackHTML
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w.Header())

		path := strings.TrimPrefix(r.URL.Path, "/")
		switch {
		case isFile(dist, path):
			serveFile(w, r, dist, path)
		case strings.HasPrefix(path, assetsPrefix):
			http.NotFound(w, r)
		default:
			serveIndex(w, r, index)
		}
	})
}

func setSecurityHeaders(header http.Header) {
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
	header.Set("Content-Security-Policy", "frame-ancestors 'none'")
	header.Set("Referrer-Policy", "same-origin")
}

func isFile(dist fs.FS, path string) bool {
	if path == "" {
		return false
	}
	info, err := fs.Stat(dist, path)
	return err == nil && !info.IsDir()
}

func serveFile(w http.ResponseWriter, r *http.Request, dist fs.FS, path string) {
	if strings.HasPrefix(path, assetsPrefix) {
		w.Header().Set("Cache-Control", immutableCache)
	} else {
		w.Header().Set("Cache-Control", revalidateCache)
	}
	http.ServeFileFS(w, r, dist, path)
}

func serveIndex(w http.ResponseWriter, r *http.Request, index []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", revalidateCache)
	http.ServeContent(w, r, indexFile, time.Time{}, bytes.NewReader(index))
}
