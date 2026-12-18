package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
	"github.com/fugo101/vaxbook/apps/api/internal/rulesource"
	"github.com/fugo101/vaxbook/engine"
)

func TestSetAtIsWrittenByTheServer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	p := h.createProfile(token, child("A"))
	path := "/api/v1/profiles/" + p.ID + "/pregnancy"

	requireProblem(t, h.send(token, http.MethodPut, path, obj{"status": "planning", "setAt": "2026-11-21"}), http.StatusBadRequest)
	for _, tc := range []struct {
		name, status, dueDate, want string
		advance                     time.Duration
		code                        int
	}{
		{"first PUT at 17:30 UTC", "pregnant", "2027-01-01", "2026-11-22", 8*time.Hour + 30*time.Minute, http.StatusCreated},
		{"due date edit while on", "pregnant", "2027-01-02", "2026-11-22", 24 * time.Hour, http.StatusOK},
		{"switch to planning", "planning", "", "2026-11-24", 24 * time.Hour, http.StatusOK},
		{"planning again", "planning", "", "2026-11-25", 24 * time.Hour, http.StatusOK},
		{"planning to pregnant", "pregnant", "2026-12-10", "2026-11-26", 24 * time.Hour, http.StatusOK},
		{"due date edit on due day", "pregnant", "2026-12-11", "2026-11-26", 14 * 24 * time.Hour, http.StatusOK},
		{"lapsed to pregnant", "pregnant", "2027-05-01", "2026-12-12", 2 * 24 * time.Hour, http.StatusOK},
	} {
		h.clock.Advance(tc.advance)
		body := obj{"status": tc.status}
		if tc.dueDate != "" {
			body["dueDate"] = tc.dueDate
		}
		rec := h.send(token, http.MethodPut, path, body)
		if rec.Code != tc.code {
			t.Fatalf("%s: status %d, want %d; body %s", tc.name, rec.Code, tc.code, rec.Body)
		}
		got := decode[engine.Pregnancy](t, rec)
		if got.SetAt.String() != tc.want || string(got.Status) != tc.status ||
			(tc.dueDate == "" && !got.DueDate.IsZero()) || (tc.dueDate != "" && got.DueDate.String() != tc.dueDate) {
			t.Errorf("%s: response %s, want %s, due date %q and setAt %s", tc.name, rec.Body, tc.status, tc.dueDate, tc.want)
		}
	}
}

func TestCreatedAtIsWrittenByTheServer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	p := h.createProfile(token, child("A"))
	path := "/api/v1/profiles/" + p.ID + "/declarations/pertussis"
	requireProblem(t, h.send(token, http.MethodPut, path, obj{"kind": "unknown", "createdAt": "2026-11-21"}), http.StatusBadRequest)
	for _, tc := range []struct {
		kind, want string
		code       int
	}{
		{"unknown", "2026-11-21", http.StatusCreated},
		{"unknown", "2026-11-21", http.StatusOK},
		{"declined", "2026-11-23", http.StatusOK},
	} {
		rec := h.send(token, http.MethodPut, path, obj{"kind": tc.kind})
		if rec.Code != tc.code {
			t.Fatalf("%s: status %d, want %d; body %s", tc.kind, rec.Code, tc.code, rec.Body)
		}
		got := decode[engine.Declaration](t, rec)
		if got.CreatedAt.String() != tc.want || got.Disease != "pertussis" || string(got.Kind) != tc.kind {
			t.Errorf("response %s, want pertussis, %s and createdAt %s", rec.Body, tc.kind, tc.want)
		}
		h.clock.Advance(24 * time.Hour)
	}
}

func TestDeclarationForDiseaseRemovedFromRuleSet(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	p := h.createProfile(token, child("A"))
	h.seedDeclaration(p.ID, "removed-disease")
	path := "/api/v1/profiles/" + p.ID + "/declarations/removed-disease"
	requireProblem(t, h.send(token, http.MethodPut, path, obj{"kind": "unknown"}), http.StatusNotFound)
	if rec := h.send(token, http.MethodDelete, path, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	requireProblem(t, h.send(token, http.MethodDelete, path, nil), http.StatusNotFound)
}

func TestImmuneDeclarationForBoosterDisease(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.useRuleSet("illustrative-boosters")
	token, _ := h.account("a@example.com")
	p := h.createProfile(token, child("A"))
	path := "/api/v1/profiles/" + p.ID + "/declarations/tetanus"
	got := requireProblem(t, h.send(token, http.MethodPut, path, obj{"kind": "immune"}), http.StatusBadRequest)
	if got.Detail != "INVALID_VALUE at /kind" {
		t.Errorf("detail = %q, want INVALID_VALUE at /kind", got.Detail)
	}
}

func TestConcurrentFirstProfileStatusPUTs(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		resource string
		body     obj
	}{
		{"pregnancy", obj{"status": "planning"}},
		{"declarations/pertussis", obj{"kind": "unknown"}},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			token, _ := h.account("a@example.com")
			p := h.createProfile(token, child("A"))
			path := "/api/v1/profiles/" + p.ID + "/" + tc.resource

			// Hold the profile so both PUTs reach the write before either can
			// insert. Without the profile lock both read the resource as absent
			// and reach the insert before the FK check can finish.
			tx, err := h.db.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()
			if _, err := tx.ExecContext(t.Context(), "SELECT id FROM profiles WHERE id = $1 FOR UPDATE", p.ID); err != nil {
				t.Fatal(err)
			}
			var recs [2]*httptest.ResponseRecorder
			var wg sync.WaitGroup
			for i := range recs {
				wg.Go(func() { recs[i] = h.send(token, http.MethodPut, path, tc.body) })
			}
			h.waitForLockWaits(len(recs))
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			wg.Wait()
			codes := []int{recs[0].Code, recs[1].Code}
			slices.Sort(codes)
			if !slices.Equal(codes, []int{http.StatusOK, http.StatusCreated}) {
				t.Errorf("statuses %v, want 200 and 201; bodies %s %s", codes, recs[0].Body, recs[1].Body)
			}
		})
	}
}

func TestReplacingProfileStatusPUTRacesWithDELETE(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		resource string
		body     obj
		lockRow  string
	}{
		{"pregnancy", obj{"status": "planning"},
			`SELECT profile_id FROM pregnancy_statuses WHERE profile_id = $1 FOR UPDATE`},
		{"declarations/pertussis", obj{"kind": "unknown"},
			`SELECT id FROM disease_declarations WHERE profile_id = $1 AND disease_id = 'pertussis' FOR UPDATE`},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			token, _ := h.account("a@example.com")
			p := h.createProfile(token, child("A"))
			path := "/api/v1/profiles/" + p.ID + "/" + tc.resource
			if rec := h.send(token, http.MethodPut, path, tc.body); rec.Code != http.StatusCreated {
				t.Fatalf("seed PUT: status %d, want 201; body %s", rec.Code, rec.Body)
			}

			tx, err := h.db.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()
			if _, err := tx.ExecContext(t.Context(), tc.lockRow, p.ID); err != nil {
				t.Fatal(err)
			}

			// Queue DELETE first. Without the row lock in PUT, it reads the old
			// row and waits at UPDATE, which finds the row gone after DELETE.
			var deleted, put *httptest.ResponseRecorder
			var wg sync.WaitGroup
			t.Cleanup(wg.Wait)
			wg.Go(func() { deleted = h.send(token, http.MethodDelete, path, nil) })
			h.waitForLockWait()
			wg.Go(func() { put = h.send(token, http.MethodPut, path, tc.body) })
			h.waitForLockWaits(2)
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			wg.Wait()
			if deleted.Code != http.StatusNoContent || put.Code != http.StatusCreated {
				t.Errorf("DELETE status %d, PUT status %d, want 204 and 201; bodies %s %s", deleted.Code, put.Code, deleted.Body, put.Body)
			}
		})
	}
}

func (h *harness) seedDeclaration(profileID, disease string) {
	h.t.Helper()
	if _, err := h.db.ExecContext(h.t.Context(), `INSERT INTO disease_declarations
		(id, profile_id, disease_id, kind, created_at) VALUES ($1, $2, $3, 'unknown', $4)`,
		newV7(h.t), profileID, disease, h.clock.Now()); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) seedPlanning(profileID string) {
	h.t.Helper()
	if _, err := h.db.ExecContext(h.t.Context(), `INSERT INTO pregnancy_statuses
		(profile_id, status, set_at) VALUES ($1, 'planning', $2)`, profileID, h.clock.Now()); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) useRuleSet(fixture string) {
	h.t.Helper()
	b, err := os.ReadFile("../../../../engine/testdata/rulesets/" + fixture + ".json")
	if err != nil {
		h.t.Fatal(err)
	}
	rs, err := rulesource.Load(b, config.EnvDev)
	if err != nil {
		h.t.Fatal(err)
	}
	h.ruleSet = rs
}
