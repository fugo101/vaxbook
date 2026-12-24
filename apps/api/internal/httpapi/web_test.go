package httpapi_test

import (
	"bytes"
	"context"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/fugo101/vaxbook/apps/api/internal/httpapi"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/middleware"
	"github.com/fugo101/vaxbook/apps/api/internal/rulesource"
)

// The tests in this file pin how the app host serves the web build (issue
// #134).

const csp = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; " +
	"connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

const indexPage = `<!doctype html><script type="module" src="/assets/index-abc123.js"></script>`

// webBuild is a small web build. Its dot files are never served.
func webBuild() fstest.MapFS {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	return fstest.MapFS{
		".gitkeep":                 file(""),
		".vite/manifest.json":      file("{}"),
		"index.html":               file(indexPage),
		"favicon.svg":              file(`<svg xmlns="http://www.w3.org/2000/svg"/>`),
		"assets/index-abc123.js":   file("export {}"),
		"assets/index-abc123.css":  file("body{}"),
		"assets/font-abc123.woff2": file("wOF2\x00\x01\x00\x00font"),
		"assets/.secret":           file("secret"),
		"assets/sub/a-abc123.js":   file("export {}"),
	}
}

// newWebHarness is the root handler without a database, for the requests that
// need none.
func newWebHarness(t *testing.T, files fs.FS) *harness {
	t.Helper()
	logs := &bytes.Buffer{}
	rs, err := rulesource.Embedded(config.EnvDev)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := httpapi.NewHandler(httpapi.Options{
		AppHost: appHost,
		Ping:    func(context.Context) error { return nil },
		Logger:  slog.New(slog.NewJSONHandler(logs, nil)),
		RuleSet: func() *rulesource.Current { return rs },
		Web:     files,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, h: handler, logs: logs, ruleSet: rs}
}

func requireWebHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	h := rec.Result().Header
	for name, want := range map[string]string{
		"Content-Security-Policy": csp,
		"Referrer-Policy":         "no-referrer",
		"X-Content-Type-Options":  "nosniff",
	} {
		if got := h.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if got := h.Get(httpapi.RuleSetVersionHeader); got != "" {
		t.Errorf("X-RuleSet-Version = %q, want none outside /api/v1", got)
	}
}

// requireFile checks a 200 that serves body with contentType and caching.
func requireFile(t *testing.T, rec *httptest.ResponseRecorder, method, body, contentType, caching string) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200; body %s", rec.Code, rec.Body)
	}
	h := rec.Result().Header
	if got := h.Get("Content-Type"); got != contentType {
		t.Errorf("Content-Type = %q, want %q", got, contentType)
	}
	if got := h.Get("Cache-Control"); got != caching {
		t.Errorf("Cache-Control = %q, want %q", got, caching)
	}
	if method == http.MethodHead {
		body = ""
	}
	if got := rec.Body.String(); got != body {
		t.Errorf("body = %q, want %q", got, body)
	}
	requireWebHeaders(t, rec)
}

const (
	htmlType = "text/html; charset=utf-8"
	jsType   = "text/javascript; charset=utf-8"
)

func TestWebServesTheBuild(t *testing.T) {
	t.Parallel()
	files := webBuild()
	h := newWebHarness(t, files)
	cases := []struct{ path, file, contentType, caching string }{
		{"/", "index.html", htmlType, "no-cache"},
		{"/index.html", "index.html", htmlType, "no-cache"},
		{"/favicon.svg", "favicon.svg", "image/svg+xml", "no-cache"},
		{"/assets/index-abc123.js", "assets/index-abc123.js", jsType, immutable},
		{"/assets/index-abc123.css", "assets/index-abc123.css", "text/css; charset=utf-8", immutable},
		{"/assets/font-abc123.woff2", "assets/font-abc123.woff2", "font/woff2", immutable},
		{"/assets/sub/a-abc123.js?v=1", "assets/sub/a-abc123.js", jsType, immutable},
	}
	for _, c := range cases {
		for _, m := range []string{http.MethodGet, http.MethodHead} {
			t.Run(m+" "+c.path, func(t *testing.T) {
				requireFile(t, h.do(req{method: m, path: c.path}), m, string(files[c.file].Data), c.contentType, c.caching)
			})
		}
	}
}

// TestWebOtherPathsGetTheIndexPage: a client route survives a reload, and a
// path that names no served file, dot files included, is a client route.
func TestWebOtherPathsGetTheIndexPage(t *testing.T) {
	t.Parallel()
	h := newWebHarness(t, webBuild())
	for _, p := range []string{
		"/profiles", "/profiles/123/", "/nope.js", "/assets", "/apiary", "/rulesx", "/healthz-x",
		"/.gitkeep", "/.vite/manifest.json", "/.env", "/index.html/", "/%2e%2e/index.html", "/a%00b",
	} {
		for _, m := range []string{http.MethodGet, http.MethodHead} {
			t.Run(m+" "+p, func(t *testing.T) {
				requireFile(t, h.do(req{method: m, path: p}), m, indexPage, htmlType, "no-cache")
			})
		}
	}
}

// TestWebMissingAssetIs404: an asset of another build is never the index page,
// and the miss is never cached.
func TestWebMissingAssetIs404(t *testing.T) {
	t.Parallel()
	h := newWebHarness(t, webBuild())
	for _, p := range []string{
		"/assets/", "/assets/index-old.js", "/assets/sub", "/assets/sub/", "/assets/.secret",
		"/assets/index-abc123.js/", "/assets/%2e%2e/index.html",
	} {
		for _, m := range []string{http.MethodGet, http.MethodHead} {
			t.Run(m+" "+p, func(t *testing.T) {
				rec := h.do(req{method: m, path: p})
				requireProblem(t, rec, http.StatusNotFound)
				if got := rec.Result().Header.Get("Cache-Control"); got != "no-store" {
					t.Errorf("Cache-Control = %q, want no-store", got)
				}
				requireWebHeaders(t, rec)
			})
		}
	}
}

func TestWebOtherMethodsGet405(t *testing.T) {
	t.Parallel()
	h := newWebHarness(t, webBuild())
	for _, p := range []string{"/", "/profiles", "/assets/index-abc123.js", "/assets/index-old.js"} {
		for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions} {
			// A web path takes no write, so the CSRF header does not matter.
			for _, noCSRF := range []bool{false, true} {
				t.Run(m+" "+p, func(t *testing.T) {
					rec := h.do(req{method: m, path: p, noCSRF: noCSRF})
					requireProblem(t, rec, http.StatusMethodNotAllowed)
					if got := rec.Result().Header.Get("Allow"); got != "GET, HEAD" {
						t.Errorf("Allow = %q, want GET, HEAD", got)
					}
					requireWebHeaders(t, rec)
				})
			}
		}
	}
}

// TestWebRevalidation: a file whose name carries no hash has a strong ETag of
// its content, so a reload gets 304 until a release changes it.
func TestWebRevalidation(t *testing.T) {
	t.Parallel()
	h := newWebHarness(t, webBuild())
	etag := func(h *harness, path string) string {
		return h.do(req{method: http.MethodGet, path: path}).Result().Header.Get("ETag")
	}
	tag := etag(h, "/")
	if len(tag) < 3 || !strings.HasPrefix(tag, `"`) || !strings.HasSuffix(tag, `"`) {
		t.Fatalf("ETag = %q, want a strong one", tag)
	}
	if other := etag(h, "/favicon.svg"); other == tag || other == "" {
		t.Errorf("favicon.svg: ETag = %q, index.html: %q", other, tag)
	}
	for _, p := range []string{"/", "/profiles"} {
		for _, m := range []string{http.MethodGet, http.MethodHead} {
			rec := h.do(req{method: m, path: p, header: http.Header{"If-None-Match": {tag}}})
			if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
				t.Errorf("%s %s: status %d, %d bytes; want an empty 304", m, p, rec.Code, rec.Body.Len())
			}
			if got := rec.Result().Header.Get("Cache-Control"); got != "no-cache" {
				t.Errorf("%s %s: Cache-Control = %q, want no-cache", m, p, got)
			}
			requireWebHeaders(t, rec)
		}
	}
	// The next release changes the page: the old tag gets the new one.
	next := webBuild()
	next["index.html"] = &fstest.MapFile{Data: []byte("<!doctype html>next")}
	rec := newWebHarness(t, next).do(req{method: http.MethodGet, path: "/", header: http.Header{"If-None-Match": {tag}}})
	requireFile(t, rec, http.MethodGet, "<!doctype html>next", htmlType, "no-cache")
}

// TestWebLeavesTheRestAsItWas: with a web build, paths at or under /api, /rules
// and /healthz, other hosts and non-canonical paths get exactly the response
// they get without one.
func TestWebLeavesTheRestAsItWas(t *testing.T) {
	t.Parallel()
	with, without := newWebHarness(t, webBuild()), newWebHarness(t, nil)
	rules := "/rules/" + with.ruleSet.Version + ".json"
	paths := []string{
		"/api", "/api/", "/api/v1", "/api/v1/", "/api/v1/nope", "/api/v2/me", "/api/v1/me/", "/api%2Fv1%2Fme",
		"/rules", "/rules/", "/rules/nope.json", "/rules/a/b", rules,
		"/healthz", "/healthz/", "/healthz/x",
		"//", "//assets/index-abc123.js", "/assets//x", "/a/../index.html", "/./",
	}
	var cases []req
	for _, p := range paths {
		for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodOptions} {
			cases = append(cases, req{method: m, path: p}, req{method: m, path: p, noCSRF: true})
		}
	}
	for _, p := range []string{"/api/v1/me", "/api/v1/ruleset/current", "/api/v1/auth/otp"} {
		cases = append(cases, req{method: http.MethodDelete, path: p, noCSRF: true}, req{method: http.MethodPatch, path: p})
	}
	cases = append(cases, req{method: http.MethodGet, path: "/api/v1/ruleset/current"})
	for _, p := range []string{"/", "/index.html", "/assets/index-abc123.js", "/healthz", "/api/v1/nope"} {
		for _, m := range []string{http.MethodGet, http.MethodPost} {
			cases = append(cases, req{method: m, path: p, host: "other.test"})
		}
	}
	for _, c := range cases {
		a, b := with.do(c), without.do(c)
		ah, bh := a.Result().Header, b.Result().Header
		ah.Del(middleware.RequestIDHeader)
		bh.Del(middleware.RequestIDHeader)
		if a.Code != b.Code || a.Body.String() != b.Body.String() || !maps.EqualFunc(ah, bh, slices.Equal) {
			t.Errorf("%s %s%s (noCSRF %v):\nwith a web build    %d %v %q\nwithout a web build %d %v %q",
				c.method, c.host, c.path, c.noCSRF, a.Code, ah, a.Body, b.Code, bh, b.Body)
		}
	}
}

// TestNoWebBuild: a checkout with no web build answers web paths as before and
// says so once, when the server starts.
func TestNoWebBuild(t *testing.T) {
	t.Parallel()
	const warning = `"level":"WARN","msg":"no web build`
	for name, files := range map[string]fs.FS{
		"nil":           nil,
		"only .gitkeep": fstest.MapFS{".gitkeep": {}},
		"no index.html": fstest.MapFS{"assets/index-abc123.js": {}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newWebHarness(t, files)
			for _, p := range []string{"/", "/.gitkeep", "/assets/index-abc123.js"} {
				rec := h.do(req{method: http.MethodGet, path: p})
				requireProblem(t, rec, http.StatusNotFound)
				if got := rec.Result().Header.Get("Content-Security-Policy"); got != "" {
					t.Errorf("GET %s: Content-Security-Policy = %q, want none", p, got)
				}
			}
			requireProblem(t, h.do(req{method: http.MethodPost, path: "/", noCSRF: true}), http.StatusForbidden)
			if n := strings.Count(h.logs.String(), warning); n != 1 {
				t.Errorf("%d warnings, want 1; logs:\n%s", n, h.logs)
			}
		})
	}
	if logs := newWebHarness(t, webBuild()).logs.String(); strings.Contains(logs, warning) {
		t.Errorf("warned with a web build:\n%s", logs)
	}
}

// TestWebRequestsLogTheRouteOnly: the access log names the route, never the
// path or the app host (SAD §9).
func TestWebRequestsLogTheRouteOnly(t *testing.T) {
	t.Parallel()
	h := newWebHarness(t, webBuild())
	h.do(req{method: http.MethodGet, path: "/profiles/secret-nickname"})
	logs := h.logs.String()
	if !strings.Contains(logs, `"route":"/"`) || strings.Contains(logs, "secret-nickname") || strings.Contains(logs, appHost) {
		t.Errorf("logs:\n%s", logs)
	}
}
