package httpapi_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/httpapi"
	"github.com/fugo101/vaxbook/apps/api/internal/rulesource"
	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// The tests in this file pin the delivery of the rule set to clients (issue
// #104, SAD §5.8). They read headers from rec.Result(), the headers as
// written: rec.Header() would also show a header set after the body, which a
// client never receives.

const immutable = "public, max-age=31536000, immutable"

// TestRuleSetCurrent: GET /api/v1/ruleset/current names the current rule
// set, where its file is, the file's checksum and the suspensions in force,
// and its X-RuleSet-Version header names the same version.
func TestRuleSetCurrent(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.do(req{method: http.MethodGet, path: "/api/v1/ruleset/current"})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200; body %s", rec.Code, rec.Body)
	}
	if ct := rec.Result().Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	members := decode[map[string]json.RawMessage](t, rec)
	if got := slices.Sorted(maps.Keys(members)); !slices.Equal(got, []string{"checksum", "suspensions", "url", "version"}) {
		t.Fatalf("members %v, want checksum, suspensions, url and version", got)
	}
	if s := string(members["suspensions"]); s != "[]" {
		t.Errorf("suspensions = %s, want []", s)
	}
	cur := decode[struct {
		Version  string `json:"version"`
		Checksum string `json:"checksum"`
		URL      string `json:"url"`
	}](t, rec)
	if cur.Version != h.ruleSet.Version {
		t.Errorf("version = %q, want %q", cur.Version, h.ruleSet.Version)
	}
	if got := rec.Result().Header.Get(httpapi.RuleSetVersionHeader); got != cur.Version {
		t.Errorf("X-RuleSet-Version = %q, want the body's version %q", got, cur.Version)
	}
	if want := "/rules/" + cur.Version + ".json"; cur.URL != want {
		t.Errorf("url = %q, want %q", cur.URL, want)
	}
	file := h.do(req{method: http.MethodGet, path: cur.URL})
	if file.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, want 200", cur.URL, file.Code)
	}
	if sum := sha256.Sum256(file.Body.Bytes()); cur.Checksum != hex.EncodeToString(sum[:]) {
		t.Errorf("checksum = %q, want the SHA-256 of GET url, %x", cur.Checksum, sum)
	}

	t.Run("one rule set per request", func(t *testing.T) {
		// A source that answers another rule set on each call: the header and
		// the body must still name the same one, with its suspensions.
		other := &rulesource.Current{Version: "other-v1", Checksum: strings.Repeat("0", 64), Suspensions: []engine.Suspension{
			{Kind: engine.SuspendSeries, ID: "s1"}, {Kind: engine.SuspendRule, ID: "r1"},
		}}
		calls := 0
		handler, err := httpapi.NewHandler(httpapi.Options{
			AppHost: appHost,
			Logger:  slog.New(slog.NewJSONHandler(io.Discard, nil)),
			RuleSet: func() *rulesource.Current {
				calls++
				if calls%2 == 1 {
					return other
				}
				return h.ruleSet
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		rec := (&harness{t: t, h: handler}).do(req{method: http.MethodGet, path: "/api/v1/ruleset/current"})
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d, want 200; body %s", rec.Code, rec.Body)
		}
		want := `{"checksum":"` + other.Checksum + `","suspensions":[{"id":"s1","kind":"series"},{"id":"r1","kind":"rule"}],"url":"/rules/other-v1.json","version":"other-v1"}`
		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Errorf("body\n%s\nwant\n%s", got, want)
		}
		if got := rec.Result().Header.Get(httpapi.RuleSetVersionHeader); got != other.Version {
			t.Errorf("X-RuleSet-Version = %q, want %q", got, other.Version)
		}
	})
}

// TestRuleSnapshotServed: the app host serves the current snapshot at
// /rules/{version}.json, outside /api/v1, as an immutable file; any other file
// is a 404 that is never cached.
func TestRuleSnapshotServed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	url := "/rules/" + h.ruleSet.Version + ".json"
	for _, m := range []string{http.MethodGet, http.MethodHead} {
		rec := h.do(req{method: m, path: url})
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s: status %d, want 200", m, url, rec.Code)
		}
		if ct := rec.Result().Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("%s: Content-Type = %q, want application/json", m, ct)
		}
		if cc := rec.Result().Header.Values("Cache-Control"); !slices.Equal(cc, []string{immutable}) {
			t.Errorf("%s: Cache-Control = %q, want only %q", m, cc, immutable)
		}
		if v := rec.Result().Header.Get(httpapi.RuleSetVersionHeader); v != "" {
			t.Errorf("%s: X-RuleSet-Version = %q, want none outside /api/v1", m, v)
		}
		if m == http.MethodGet {
			if !bytes.Equal(rec.Body.Bytes(), h.ruleSet.Bytes) {
				t.Errorf("GET: body is not the loaded snapshot file")
			}
			if _, err := ruleset.Decode(rec.Body.Bytes()); err != nil {
				t.Errorf("GET: %v", err)
			}
		}
	}

	for _, r := range []req{
		{method: http.MethodGet, path: "/rules/unknown-v1.json"},
		{method: http.MethodGet, path: "/rules/" + h.ruleSet.Version},
		{method: http.MethodHead, path: "/rules/unknown-v1.json"},
		{method: http.MethodGet, path: url, host: "other.test"},
	} {
		rec := h.do(r)
		requireProblem(t, rec, http.StatusNotFound)
		if cc := rec.Result().Header.Get("Cache-Control"); cc != "no-store" {
			t.Errorf("%s %s%s: Cache-Control = %q, want no-store", r.method, r.host, r.path, cc)
		}
	}

	rec := h.do(req{method: http.MethodPost, path: url})
	requireProblem(t, rec, http.StatusMethodNotAllowed)
	if got := rec.Result().Header.Get("Allow"); got != "GET, HEAD" {
		t.Errorf("POST: Allow = %q, want GET, HEAD", got)
	}
}
