package httpapi_test

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
	"github.com/fugo101/vaxbook/apps/api/internal/store"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/consentrecord"
	"github.com/fugo101/vaxbook/apps/api/internal/store/storetest"
)

// The tests in this file pin consent and disclaimer acceptance (issue #105,
// SAD §6.1, F01.5, F02.2).

// consentState is ConsentState as sent; At is the text, so that a precision
// or zone difference shows.
type consentState struct {
	Kind               string `json:"kind"`
	Granted            bool   `json:"granted"`
	At                 string `json:"at,omitempty"`
	TextVersion        string `json:"text_version,omitempty"`
	CurrentTextVersion string `json:"current_text_version"`
}

type disclaimerState struct {
	CurrentVersion  string `json:"current_version"`
	AcceptedVersion string `json:"accepted_version,omitempty"`
}

type meState struct {
	Consents   []consentState  `json:"consents"`
	Disclaimer disclaimerState `json:"disclaimer"`
}

func (h *harness) meState(token string) meState {
	h.t.Helper()
	rec := h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: token})
	if rec.Code != http.StatusOK {
		h.t.Fatalf("/me: %d %s", rec.Code, rec.Body)
	}
	return decode[meState](h.t, rec)
}

func (h *harness) postConsent(token string, body map[string]string) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.do(req{method: http.MethodPost, path: "/api/v1/consents", cookie: token, body: jsonBody(body)})
}

func (h *harness) acceptDisclaimer(token, version string) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.do(req{method: http.MethodPost, path: "/api/v1/disclaimer-acceptances", cookie: token, body: jsonBody(map[string]string{"version": version})})
}

// rows returns the first column of every row of query, as text.
func (h *harness) rows(query string, args ...any) []string {
	h.t.Helper()
	rs, err := h.db.QueryContext(h.t.Context(), query, args...)
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = rs.Close() }()
	var out []string
	for rs.Next() {
		var row string
		if err := rs.Scan(&row); err != nil {
			h.t.Fatal(err)
		}
		out = append(out, row)
	}
	if err := rs.Err(); err != nil {
		h.t.Fatal(err)
	}
	return out
}

// consentRows lists the stored consent records as "kind action text_version",
// oldest first.
func (h *harness) consentRows() []string {
	h.t.Helper()
	return h.rows(`SELECT kind || ' ' || action || ' ' || text_version FROM consent_records ORDER BY at, id`)
}

// has is consent.Service.Has in a transaction of its own.
func (h *harness) has(accountID string, kind consent.Kind) bool {
	h.t.Helper()
	tx, err := store.NewClient(h.db).Tx(h.t.Context())
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	ok, err := h.consent.Has(h.t.Context(), tx, uuid.MustParse(accountID), kind)
	if err != nil {
		h.t.Fatal(err)
	}
	return ok
}

// at is the harness clock's time as the API sends it.
func (h *harness) at() string {
	return h.clock.Now().UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano)
}

// TestConsentGrantAndWithdraw walks each kind through a grant, a repeated
// grant, a new text version, a withdrawal, a repeated withdrawal and the
// withdrawal of a grant whose text is no longer current. After each step the
// answer, the kind's entry in /me, the stored rows and Has agree.
func TestConsentGrantAndWithdraw(t *testing.T) {
	t.Parallel()
	for _, kind := range consent.Kinds() {
		t.Run(string(kind), func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			token, acc := h.signIn("a@example.com")
			index := slices.Index(consent.Kinds(), kind)
			step := func(name string, rec *httptest.ResponseRecorder, want consentState, rows ...string) {
				t.Helper()
				if rec.Code != http.StatusOK {
					t.Fatalf("%s: status %d, want 200; body %s", name, rec.Code, rec.Body)
				}
				if got := decode[consentState](t, rec); got != want {
					t.Errorf("%s: answer %+v, want %+v", name, got, want)
				}
				if got := h.meState(token).Consents[index]; got != want {
					t.Errorf("%s: /me has %+v, want %+v", name, got, want)
				}
				if got := h.consentRows(); !slices.Equal(got, rows) {
					t.Errorf("%s: rows %q, want %q", name, got, rows)
				}
				if got := h.has(acc.ID, kind); got != want.Granted {
					t.Errorf("%s: Has = %t, want %t", name, got, want.Granted)
				}
			}
			grant := func(version string) *httptest.ResponseRecorder {
				return h.postConsent(token, map[string]string{"kind": string(kind), "action": "grant", "text_version": version})
			}
			// A withdrawal ignores the version it is sent.
			withdraw := func() *httptest.ResponseRecorder {
				return h.postConsent(token, map[string]string{"kind": string(kind), "action": "withdraw", "text_version": "ignored"})
			}
			k := string(kind)

			granted := consentState{Kind: k, Granted: true, At: h.at(), TextVersion: "1", CurrentTextVersion: "1"}
			step("grant", grant("1"), granted, k+" grant 1")

			h.clock.Advance(time.Minute)
			step("same grant again", grant("1"), granted, k+" grant 1")

			// A new text: the old grant stays in force.
			v2 := consent.Current()
			v2.StoreHealthData, v2.EmailReminders = "2", "2"
			h.useVersions(v2)
			if got, want := h.meState(token).Consents[index], (consentState{Kind: k, Granted: true, At: granted.At, TextVersion: "1", CurrentTextVersion: "2"}); got != want {
				t.Errorf("new version: /me has %+v, want %+v", got, want)
			}
			if !h.has(acc.ID, kind) {
				t.Error("new version: Has = false, want true")
			}

			regranted := consentState{Kind: k, Granted: true, At: h.at(), TextVersion: "2", CurrentTextVersion: "2"}
			step("grant of the new version", grant("2"), regranted, k+" grant 1", k+" grant 2")

			// The clock does not move: the withdrawal is stamped a microsecond
			// after the grant, so (at) alone orders it later.
			withdrawn := consentState{Kind: k, Granted: false, At: h.clock.Now().UTC().Truncate(time.Microsecond).Add(time.Microsecond).Format(time.RFC3339Nano), TextVersion: "2", CurrentTextVersion: "2"}
			step("withdraw", withdraw(), withdrawn, k+" grant 1", k+" grant 2", k+" withdraw 2")

			h.clock.Advance(time.Minute)
			step("withdraw again", withdraw(), withdrawn, k+" grant 1", k+" grant 2", k+" withdraw 2")

			// A withdrawal of a grant whose text is no longer current names
			// the grant's version, not the current one.
			regranted.At = h.at()
			step("grant again", grant("2"), regranted, k+" grant 1", k+" grant 2", k+" withdraw 2", k+" grant 2")
			v3 := consent.Current()
			v3.StoreHealthData, v3.EmailReminders = "3", "3"
			h.useVersions(v3)
			h.clock.Advance(time.Minute)
			step("withdraw a grant of an old text", withdraw(),
				consentState{Kind: k, Granted: false, At: h.at(), TextVersion: "2", CurrentTextVersion: "3"},
				k+" grant 1", k+" grant 2", k+" withdraw 2", k+" grant 2", k+" withdraw 2")

			// The other kind was never touched.
			other := h.meState(token).Consents[1-index]
			if other.Granted || other.At != "" || other.TextVersion != "" {
				t.Errorf("the other kind changed: %+v", other)
			}
		})
	}
}

// TestConsentVersionChecks: only the current version is accepted, a grant
// needs one, and no rejection writes a row or quotes the value sent.
func TestConsentVersionChecks(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	const stale = "stale-text-0"
	cases := []struct {
		name   string
		rec    func() *httptest.ResponseRecorder
		detail string
	}{
		{"grant of another version", func() *httptest.ResponseRecorder {
			return h.postConsent(token, map[string]string{"kind": "storeHealthData", "action": "grant", "text_version": stale})
		}, "text_version is not the current version"},
		{"grant without a version", func() *httptest.ResponseRecorder {
			return h.postConsent(token, map[string]string{"kind": "emailReminders", "action": "grant"})
		}, "missing field /text_version"},
		{"disclaimer of another version", func() *httptest.ResponseRecorder {
			return h.acceptDisclaimer(token, stale)
		}, "version is not the current version"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := requireProblem(t, c.rec(), http.StatusBadRequest)
			if p.Detail != c.detail {
				t.Errorf("detail = %q, want %q", p.Detail, c.detail)
			}
			if strings.Contains(p.Detail, stale) {
				t.Errorf("detail quotes the version sent: %q", p.Detail)
			}
		})
	}
	if rows := h.consentRows(); len(rows) != 0 {
		t.Errorf("consent rows %q, want none", rows)
	}
	if rows := h.rows(`SELECT version FROM disclaimer_acceptances`); len(rows) != 0 {
		t.Errorf("disclaimer rows %q, want none", rows)
	}
}

func TestConsentTextVersionDependsOnAction(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		version     any
		grantDetail string
	}{
		{"malformed", "MARK ER4", "text_version is not the current version"},
		{"too long", strings.Repeat("a", 65), "text_version is not the current version"},
		{"empty", "", "text_version is not the current version"},
		{"null", nil, "missing field /text_version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			token, _ := h.signIn("a@example.com")
			const kind = "storeHealthData"
			const current = consent.StoreHealthDataVersion
			post := func(action string) *httptest.ResponseRecorder {
				return h.do(req{method: http.MethodPost, path: "/api/v1/consents", cookie: token, body: jsonBody(map[string]any{
					"kind": kind, "action": action, "text_version": tc.version,
				})})
			}

			t.Run("grant", func(t *testing.T) {
				p := requireProblem(t, post("grant"), http.StatusBadRequest)
				if want := tc.grantDetail; p.Detail != want {
					t.Errorf("detail = %q, want %q", p.Detail, want)
				}
				if rows := h.consentRows(); len(rows) != 0 {
					t.Errorf("consent rows %q, want none", rows)
				}
			})

			t.Run("withdraw", func(t *testing.T) {
				grant := h.postConsent(token, map[string]string{"kind": kind, "action": "grant", "text_version": current})
				if grant.Code != http.StatusOK {
					t.Fatalf("grant: status = %d, want 200; body %s", grant.Code, grant.Body)
				}
				h.clock.Advance(time.Minute)
				rec := post("withdraw")
				if rec.Code != http.StatusOK {
					t.Fatalf("withdraw: status = %d, want 200; body %s", rec.Code, rec.Body)
				}
				want := consentState{Kind: kind, Granted: false, At: h.at(), TextVersion: current, CurrentTextVersion: current}
				if got := decode[consentState](t, rec); got != want {
					t.Errorf("consent state = %+v, want %+v", got, want)
				}
				if got, want := h.consentRows(), []string{kind + " grant " + current, kind + " withdraw " + current}; !slices.Equal(got, want) {
					t.Errorf("consent rows %q, want %q", got, want)
				}
			})
		})
	}
}

// TestDisclaimerAcceptance: an acceptance shows in /me, a repeated one writes
// nothing, a new disclaimer version shows next to the old acceptance, and an
// acceptance of the new version becomes the latest.
func TestDisclaimerAcceptance(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	accepted := disclaimerState{CurrentVersion: "1", AcceptedVersion: "1"}
	for _, name := range []string{"accept", "accept again"} {
		rec := h.acceptDisclaimer(token, "1")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d, want 200; body %s", name, rec.Code, rec.Body)
		}
		if got := decode[disclaimerState](t, rec); got != accepted {
			t.Errorf("%s: answer %+v, want %+v", name, got, accepted)
		}
		if got := h.meState(token).Disclaimer; got != accepted {
			t.Errorf("%s: /me has %+v, want %+v", name, got, accepted)
		}
		if rows := h.rows(`SELECT version FROM disclaimer_acceptances`); !slices.Equal(rows, []string{"1"}) {
			t.Errorf("%s: rows %q, want one with version 1", name, rows)
		}
		h.clock.Advance(time.Minute)
	}

	v2 := consent.Current()
	v2.Disclaimer = "2"
	h.useVersions(v2)
	if got, want := h.meState(token).Disclaimer, (disclaimerState{CurrentVersion: "2", AcceptedVersion: "1"}); got != want {
		t.Errorf("new version: /me has %+v, want %+v", got, want)
	}

	accepted = disclaimerState{CurrentVersion: "2", AcceptedVersion: "2"}
	for _, name := range []string{"accept the new version", "accept the new version again"} {
		rec := h.acceptDisclaimer(token, "2")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d, want 200; body %s", name, rec.Code, rec.Body)
		}
		if got := decode[disclaimerState](t, rec); got != accepted {
			t.Errorf("%s: answer %+v, want %+v", name, got, accepted)
		}
		if got := h.meState(token).Disclaimer; got != accepted {
			t.Errorf("%s: /me has %+v, want %+v", name, got, accepted)
		}
		if rows := h.rows(`SELECT version FROM disclaimer_acceptances ORDER BY at, id`); !slices.Equal(rows, []string{"1", "2"}) {
			t.Errorf("%s: rows %q, want versions 1 and 2", name, rows)
		}
		h.clock.Advance(time.Minute)
	}
}

// TestConsentIsPerAccount: one account's grant and disclaimer acceptance
// neither show for another account nor stop that account's own writes.
func TestConsentIsPerAccount(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	a, _ := h.signIn("a@example.com")
	b, accB := h.signIn("b@example.com")
	grant := map[string]string{"kind": "storeHealthData", "action": "grant", "text_version": "1"}
	if rec := h.postConsent(a, grant); rec.Code != http.StatusOK {
		t.Fatalf("a: grant: %d %s", rec.Code, rec.Body)
	}
	if rec := h.acceptDisclaimer(a, "1"); rec.Code != http.StatusOK {
		t.Fatalf("a: accept: %d %s", rec.Code, rec.Body)
	}

	st := h.meState(b)
	if want := []consentState{{Kind: "storeHealthData", CurrentTextVersion: "1"}, {Kind: "emailReminders", CurrentTextVersion: "1"}}; !slices.Equal(st.Consents, want) {
		t.Errorf("b: /me consents %+v, want %+v", st.Consents, want)
	}
	if want := (disclaimerState{CurrentVersion: "1"}); st.Disclaimer != want {
		t.Errorf("b: /me disclaimer %+v, want %+v", st.Disclaimer, want)
	}
	if h.has(accB.ID, consent.StoreHealthData) {
		t.Error("b: Has = true, want false")
	}

	if rec := h.postConsent(b, grant); rec.Code != http.StatusOK {
		t.Fatalf("b: grant: %d %s", rec.Code, rec.Body)
	}
	if rec := h.acceptDisclaimer(b, "1"); rec.Code != http.StatusOK {
		t.Fatalf("b: accept: %d %s", rec.Code, rec.Body)
	}
	if rows := h.consentRows(); !slices.Equal(rows, []string{"storeHealthData grant 1", "storeHealthData grant 1"}) {
		t.Errorf("consent rows %q, want one grant per account", rows)
	}
	if rows := h.rows(`SELECT version FROM disclaimer_acceptances`); !slices.Equal(rows, []string{"1", "1"}) {
		t.Errorf("disclaimer rows %q, want one per account", rows)
	}
}

// TestHasReadsTheCallersTransaction: Has reads in the transaction it is given,
// so it sees what that transaction wrote.
func TestHasReadsTheCallersTransaction(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	_, acc := h.signIn("a@example.com")
	accountID := uuid.MustParse(acc.ID)
	tx, err := store.NewClient(h.db).Tx(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.ConsentRecord.Create().
		SetAccountID(accountID).
		SetKind(consentrecord.KindStoreHealthData).
		SetAction(consentrecord.ActionGrant).
		SetTextVersion("1").
		SetAt(h.clock.Now()).
		Exec(t.Context()); err != nil {
		t.Fatal(err)
	}
	ok, err := h.consent.Has(t.Context(), tx, accountID, consent.StoreHealthData)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("Has = false after a grant in the same transaction, want true")
	}
}

// TestLatestRecordIsByAtThenID: of two records with the same at, the one with
// the greater id is the latest, even when it was written first: the order of
// writing is not the rule (SAD §6.1).
func TestLatestRecordIsByAtThenID(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, acc := h.signIn("a@example.com")
	accountID := uuid.MustParse(acc.ID)
	at := h.clock.Now().UTC().Truncate(time.Microsecond)
	smaller, greater := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	tx, err := store.NewClient(h.db).Tx(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, r := range []struct {
		id     uuid.UUID
		action consentrecord.Action
	}{{greater, consentrecord.ActionWithdraw}, {smaller, consentrecord.ActionGrant}} {
		if err := tx.ConsentRecord.Create().
			SetID(r.id).
			SetAccountID(accountID).
			SetKind(consentrecord.KindStoreHealthData).
			SetAction(r.action).
			SetTextVersion("1").
			SetAt(at).
			Exec(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	want := consentState{Kind: "storeHealthData", Granted: false, At: h.at(), TextVersion: "1", CurrentTextVersion: "1"}
	if got := h.meState(token).Consents[0]; got != want {
		t.Errorf("/me has %+v, want %+v", got, want)
	}
	if h.has(acc.ID, consent.StoreHealthData) {
		t.Error("Has = true, want false")
	}
}

// TestVerifyReturnsConsentState: the verify answer is Me, so a new account
// sees both kinds not granted and no accepted disclaimer, with the optional
// members absent rather than null.
func TestVerifyReturnsConsentState(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.requestOTP("a@example.com")
	rec := h.verify("a@example.com", h.mailer.code(t, "a@example.com"))
	if rec.Code != http.StatusOK {
		t.Fatalf("verify: %d %s", rec.Code, rec.Body)
	}
	var body struct {
		Consents   []map[string]json.RawMessage `json:"consents"`
		Disclaimer map[string]json.RawMessage   `json:"disclaimer"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, c := range body.Consents {
		if got := slices.Sorted(maps.Keys(c)); !slices.Equal(got, []string{"current_text_version", "granted", "kind"}) {
			t.Errorf("consent members %v, want current_text_version, granted and kind", got)
		}
		if g := string(c["granted"]); g != "false" {
			t.Errorf("granted = %s, want false", g)
		}
		if v := string(c["current_text_version"]); v != `"1"` {
			t.Errorf("current_text_version = %s, want \"1\"", v)
		}
		kinds = append(kinds, string(c["kind"]))
	}
	if want := []string{`"storeHealthData"`, `"emailReminders"`}; !slices.Equal(kinds, want) {
		t.Errorf("kinds %v, want %v", kinds, want)
	}
	if got := slices.Sorted(maps.Keys(body.Disclaimer)); !slices.Equal(got, []string{"current_version"}) {
		t.Errorf("disclaimer members %v, want current_version only", got)
	}
}

// TestConcurrentGrantsWriteOneRow: two identical grants race. The test holds
// accounts in EXCLUSIVE mode, which blocks FOR UPDATE, FOR SHARE and the
// foreign key check of an insert (all ROW SHARE) but not plain reads, so the
// session lookups pass. Both grants wait on the account lock; once both wait,
// the test lets them go. The account row lock serialises them, so the second
// sees the first's row and writes nothing. Without it, both read "not granted"
// before they wait at the foreign key check, and both write.
func TestConcurrentGrantsWriteOneRow(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	lock, err := h.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Rollback() }()
	if _, err := lock.ExecContext(t.Context(), "LOCK TABLE accounts IN EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}

	recs := make([]*httptest.ResponseRecorder, 2)
	var wg sync.WaitGroup
	for i := range recs {
		wg.Go(func() {
			recs[i] = h.postConsent(token, map[string]string{"kind": "storeHealthData", "action": "grant", "text_version": "1"})
		})
	}
	storetest.WaitForLockWaiters(t, h.db, "accounts", len(recs))
	if err := lock.Commit(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()

	for _, rec := range recs {
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d, want 200; body %s", rec.Code, rec.Body)
		}
	}
	if recs[0].Body.String() != recs[1].Body.String() {
		t.Errorf("answers differ: %s vs %s", recs[0].Body, recs[1].Body)
	}
	if rows := h.consentRows(); !slices.Equal(rows, []string{"storeHealthData grant 1"}) {
		t.Fatalf("rows %q, want exactly one grant", rows)
	}
}

// TestAccountDeletionNeedsConsentRecordsGone: consent records do not cascade
// (SAD §6.1), so deleting an account that has them fails on the foreign key;
// once they are deleted, the account's disclaimer acceptances, sessions and
// profile memberships go with it. The profile itself stays: the account
// deletion deletes it first (TestDeletingTheAccountLeavesNothing).
func TestAccountDeletionNeedsConsentRecordsGone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, acc := h.signIn("a@example.com")
	if rec := h.postConsent(token, map[string]string{"kind": "storeHealthData", "action": "grant", "text_version": "1"}); rec.Code != http.StatusOK {
		t.Fatalf("grant: %d %s", rec.Code, rec.Body)
	}
	if rec := h.acceptDisclaimer(token, "1"); rec.Code != http.StatusOK {
		t.Fatalf("accept: %d %s", rec.Code, rec.Body)
	}
	h.createProfile(token, child("A"))

	_, err := h.db.ExecContext(t.Context(), `DELETE FROM accounts WHERE id = $1`, acc.ID)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" { // foreign_key_violation
		t.Fatalf("deleting an account with consent records: err %v, want a foreign key violation", err)
	}

	if _, err := h.db.ExecContext(t.Context(), `DELETE FROM consent_records WHERE account_id = $1`, acc.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.ExecContext(t.Context(), `DELETE FROM accounts WHERE id = $1`, acc.ID); err != nil {
		t.Fatalf("deleting the account once its consent records are gone: %v", err)
	}
	for _, table := range []string{"disclaimer_acceptances", "sessions", "profile_memberships"} {
		if rows := h.rows(`SELECT account_id::text FROM ` + table); len(rows) != 0 {
			t.Errorf("%s still has %d rows", table, len(rows))
		}
	}
}
