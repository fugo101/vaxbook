package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/problem"
)

// webIndex is the page of every client route.
const webIndex = "index.html"

// webAssets is the directory of the build whose file names carry a hash of
// their content.
const webAssets = "assets/"

// webCSP allows the app's own origin only, with no inline script or style. A
// slice that needs more adds it (SAD §5.8 "Delivery to the browser").
const webCSP = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; " +
	"connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// HasWeb reports whether files hold a web build.
func HasWeb(files fs.FS) bool {
	if files == nil {
		return false
	}
	info, err := fs.Stat(files, webIndex)
	return err == nil && info.Mode().IsRegular()
}

// webFile is one served file. A file outside webAssets keeps its name from one
// release to the next, so it has an ETag to revalidate with: embedded files
// have no modification time.
type webFile struct {
	content []byte
	etag    string
}

// webSite serves the files of a web build by their path in it.
type webSite map[string]webFile

// loadWeb reads the whole build, so a request never touches the file system
// and only a file listed here can be served. Dot files and dot directories are
// build tooling, not part of the app.
func loadWeb(files fs.FS) (webSite, error) {
	site := webSite{}
	err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case name != "." && strings.HasPrefix(d.Name(), "."):
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		case d.IsDir():
			return nil
		}
		content, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		f := webFile{content: content}
		if !strings.HasPrefix(name, webAssets) {
			sum := sha256.Sum256(content)
			f.etag = `"` + hex.EncodeToString(sum[:]) + `"`
		}
		site[name] = f
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("httpapi: read the web build: %w", err)
	}
	return site, nil
}

// ServeHTTP answers a file of the build. Any other path is a client route and
// gets the index page, except under webAssets: a page loaded before a release
// must not get HTML where it asks for a script.
func (s webSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", webCSP)
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		problem.Write(w, http.StatusMethodNotAllowed, "")
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	f, ok := s[name]
	if !ok {
		if strings.HasPrefix(name, webAssets) {
			problem.Write(w, http.StatusNotFound, "")
			return
		}
		name, f = webIndex, s[webIndex]
	}
	if f.etag == "" {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "no-cache")
		h.Set("ETag", f.etag)
	}
	// ServeContent sets the Content-Type from the name and answers HEAD,
	// If-None-Match and Range.
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(f.content))
}

// backendPath reports whether p is at or under a path that is never part of
// the web app. A route added to the app host outside these needs its path here.
func backendPath(p string) bool {
	for _, root := range []string{"/api", strings.TrimSuffix(rulesPath, "/"), "/healthz"} {
		if p == root || strings.HasPrefix(p, root+"/") {
			return true
		}
	}
	return false
}

// withWeb gives web every path of the app host that is not a backend path. web
// takes no writes, so it needs no CSRF check.
func withWeb(web, backend http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if backendPath(r.URL.Path) {
			backend.ServeHTTP(w, r)
			return
		}
		r.Pattern = "/" // the route the access log names (SAD §9)
		web.ServeHTTP(w, r)
	})
}
