package httpapi

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

func frontendHandler(assets fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeMethodNotAllowed(w, http.MethodGet, http.MethodHead)
			return
		}
		if assets == nil {
			assetsMissing.write(w)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		} else if !fs.ValidPath(strings.TrimSuffix(name, "/")) || strings.Contains(name, "\\") {
			notFound.write(w)
			return
		}
		fallback := path.Ext(strings.TrimSuffix(name, "/")) == "" &&
			!inNamespace(r.URL.Path, "/assets") && !inNamespace(r.URL.Path, "/demo") &&
			!inNamespace(r.URL.Path, "/licenses")
		if serveAsset(w, r, assets, name) {
			return
		}
		if fallback && serveAsset(w, r, assets, "index.html") {
			return
		}
		notFound.write(w)
	})
}

func serveAsset(w http.ResponseWriter, r *http.Request, assets fs.FS, name string) bool {
	file, err := assets.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	reader, ok := file.(io.ReadSeeker)
	if !ok {
		internalError.write(w)
		return true
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else if info.Name() != "index.html" {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, info.Name(), time.Time{}, reader)
	return true
}
