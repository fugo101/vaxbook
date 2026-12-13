package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/httpapi"
)

// The tests in this file pin the API surface outside the operations themselves
// (issue #9): wrong methods, non-canonical paths, validation details and
// caching.

func TestWrongMethodGets405WithAllow(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	cases := []struct {
		r     req
		allow string
	}{
		{req{method: http.MethodPost, path: "/api/v1/me"}, "GET, HEAD"},
		{req{method: http.MethodDelete, path: "/api/v1/me"}, "GET, HEAD"},
		{req{method: http.MethodOptions, path: "/api/v1/me"}, "GET, HEAD"},
		{req{method: http.MethodGet, path: "/api/v1/auth/logout"}, "POST"},
		{req{method: http.MethodPut, path: "/api/v1/auth/otp"}, "POST"},
		{req{method: http.MethodPost, path: "/healthz"}, "GET, HEAD"},
		{req{method: http.MethodPost, path: "/healthz", host: "other.test"}, "GET, HEAD"},
	}
	for _, c := range cases {
		t.Run(c.r.method+" "+c.r.host+c.r.path, func(t *testing.T) {
			rec := h.do(c.r)
			p := requireProblem(t, rec, http.StatusMethodNotAllowed)
			if got := rec.Header().Get("Allow"); got != c.allow {
				t.Errorf("Allow = %q, want %q", got, c.allow)
			}
			if p.Title != "Method Not Allowed" || p.Detail != "" {
				t.Errorf("problem = %+v", p)
			}
		})
	}

	// A path no route has, whatever the method, is still 404 without Allow.
	for _, m := range []string{http.MethodGet, http.MethodPost} {
		rec := h.do(req{method: m, path: "/api/v1/nope"})
		requireProblem(t, rec, http.StatusNotFound)
		if got := rec.Header().Get("Allow"); got != "" {
			t.Errorf("%s /api/v1/nope: Allow = %q, want none", m, got)
		}
	}
}

func TestNonCanonicalPathsGet404NotARedirect(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	cases := []req{
		{method: http.MethodGet, path: "/api/v1//me", cookie: token},
		{method: http.MethodGet, path: "/api/v1/./me", cookie: token},
		{method: http.MethodGet, path: "/api/v1/x/../me", cookie: token},
		{method: http.MethodGet, path: "/api/v1/me/.", cookie: token},
		{method: http.MethodPost, path: "/api/v1//auth/otp", body: `{"email":"b@example.com"}`},
		{method: http.MethodGet, path: "//healthz"},
		{method: http.MethodGet, path: "/api/v1//me", host: "other.test"},
	}
	for _, r := range cases {
		t.Run(r.method+" "+r.host+r.path, func(t *testing.T) {
			rec := h.do(r)
			requireProblem(t, rec, http.StatusNotFound)
			if loc := rec.Header().Get("Location"); loc != "" {
				t.Errorf("Location = %q, want none", loc)
			}
		})
	}
	if h.mailer.sent != 1 {
		t.Fatalf("sent %d codes, want only the sign-in's", h.mailer.sent)
	}
}

func TestValidationDetailNamesTheFieldOnly(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	cases := []struct {
		name   string
		r      req
		detail string
	}{
		{"pattern", req{method: http.MethodPost, path: "/api/v1/auth/otp/verify", body: `{"email":"a@example.com","code":"12ab56"}`}, "invalid field /code"},
		{"type", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":42}`}, "invalid field /email"},
		{"maxLength", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"` + strings.Repeat("a", 250) + `@example.com"}`}, "invalid field /email"},
		{"required", req{method: http.MethodPost, path: "/api/v1/auth/otp/verify", body: `{"email":"a@example.com"}`}, "missing field /code"},
		{"additionalProperties", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com","admin":true}`}, "unknown field in request body"},
		{"additionalProperties, key not echoed", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com","secret.person@example.com":1}`}, "unknown field in request body"},
		{"not an object", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `["a@example.com"]`}, "invalid request body"},
		{"malformed", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":`}, "malformed request body"},
		{"no body", req{method: http.MethodPost, path: "/api/v1/auth/otp"}, "missing request body"},
		{"two CSRF headers", req{method: http.MethodPost, path: "/api/v1/auth/logout", cookie: token, header: http.Header{"X-Vaxbook-Csrf": {"1"}}}, "invalid parameter X-VaxBook-CSRF"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := requireProblem(t, h.do(c.r), http.StatusBadRequest)
			if p.Detail != c.detail {
				t.Errorf("detail = %q, want %q", p.Detail, c.detail)
			}
		})
	}
	if h.mailer.sent != 1 {
		t.Fatalf("invalid requests sent %d codes", h.mailer.sent-1)
	}
	// The rejected logout kept the session.
	if rec := h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: token}); rec.Code != http.StatusOK {
		t.Fatalf("/me after the rejected logout: %d", rec.Code)
	}
}

func TestEveryAPIResponseIsNoStore(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	do := func(name string, r req, want int) *httptest.ResponseRecorder {
		t.Helper()
		rec := h.do(r)
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d; body %s", name, rec.Code, want, rec.Body)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s (%d): Cache-Control = %q, want no-store", name, rec.Code, got)
		}
		return rec
	}
	verify := func(code string) req {
		return req{method: http.MethodPost, path: "/api/v1/auth/otp/verify", body: jsonBody(map[string]string{"email": "a@example.com", "code": code})}
	}

	do("request code", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com"}`}, http.StatusAccepted)
	do("resend too soon", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com"}`}, http.StatusTooManyRequests)
	do("invalid email", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"not-an-email"}`}, http.StatusBadRequest)
	code := h.mailer.code(t, "a@example.com")
	do("wrong code", verify(wrongCode(code)), http.StatusBadRequest)
	token := sessionCookie(t, do("verify", verify(code), http.StatusOK)).Value
	do("me", req{method: http.MethodGet, path: "/api/v1/me", cookie: token}, http.StatusOK)
	do("invalid body", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{}`}, http.StatusBadRequest)
	do("no session", req{method: http.MethodGet, path: "/api/v1/me"}, http.StatusUnauthorized)
	do("no CSRF header", req{method: http.MethodPost, path: "/api/v1/auth/logout", cookie: token, noCSRF: true}, http.StatusForbidden)
	do("unknown path", req{method: http.MethodGet, path: "/api/v1/nope"}, http.StatusNotFound)
	do("wrong method", req{method: http.MethodPost, path: "/api/v1/me"}, http.StatusMethodNotAllowed)
	do("body too large", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"` + strings.Repeat("a", httpapi.MaxBodyBytes) + `@example.com"}`}, http.StatusRequestEntityTooLarge)
	do("logout", req{method: http.MethodPost, path: "/api/v1/auth/logout", cookie: token}, http.StatusNoContent)
	h.mailer.fail = true
	do("server error", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"b@example.com"}`}, http.StatusInternalServerError)
}
