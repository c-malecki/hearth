package api

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

func init() {
	// Not in every system's MIME table; browsers want the right type for the PWA manifest.
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

const notBuilt = `<!doctype html><meta charset="utf-8"><title>Hearth</title>
<body style="font:16px system-ui;margin:3rem">
<h1>The web app hasn't been built</h1>
<p>The server is running and its API answers under <code>/api/v1</code>. Run <code>make build</code>
(or <code>make dev</code> while developing) to build the web app. See docs/developer/development.md.</p>`

// webApp serves the built web app. Its hashed files under assets/ are cached for good; every other
// path that isn't a file gets index.html, so the app's own routes (/console, /virtual, …) work
// when opened directly or reloaded.
func (s *Server) webApp() http.Handler {
	if s.web == nil {
		return notBuiltHandler()
	}
	if _, err := fs.Stat(s.web, "index.html"); err != nil {
		return notBuiltHandler()
	}
	files := http.FileServerFS(s.web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" || p == "index.html" {
			serveIndex(w, r, s.web)
			return
		}
		if info, err := fs.Stat(s.web, p); err == nil && !info.IsDir() {
			switch {
			case strings.HasPrefix(p, "assets/"):
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			case p == "sw.js" || p == "manifest.webmanifest":
				w.Header().Set("Cache-Control", "no-cache")
			}
			files.ServeHTTP(w, r)
			return
		}
		if path.Ext(p) != "" { // a missing file, not an app route
			http.NotFound(w, r)
			return
		}
		serveIndex(w, r, s.web)
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request, web fs.FS) {
	b, err := fs.ReadFile(web, "index.html")
	if err != nil {
		http.Error(w, "index.html is missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(b)
}

func notBuiltHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(notBuilt))
	})
}
