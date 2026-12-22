package httpapi_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/identity"
)

// The tests in this file pin the deletion of an account (issue #127, SAD §6.1
// "Write locks", §7.4; F01.4).

func (h *harness) deleteMe(token string) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.do(req{method: http.MethodDelete, path: "/api/v1/me", cookie: token})
}

// requireDeleted: rec is DELETE /me's 204, which clears the cookie.
func requireDeleted(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /me: %d %s, want 204", rec.Code, rec.Body)
	}
	requireClearedCookie(t, rec)
}

// requireClearedCookie: rec clears the session cookie and sets no other, so a
// cookie re-issued for the same request does not go out with it.
func requireClearedCookie(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if c := sessionCookie(t, rec); c.Value != "" || c.MaxAge >= 0 {
		t.Errorf("session cookie not cleared: %+v", c)
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 1 {
		t.Errorf("Set-Cookie = %q, want the cleared cookie alone", got)
	}
}

// dump is every row of every table, as JSON text by table. The table list
// comes from the database catalog, so a table a later migration adds is in it.
// Only goose's own version table is left out.
func (h *harness) dump() map[string][]string {
	h.t.Helper()
	out := map[string][]string{}
	for _, table := range h.rows(`SELECT c.oid::regclass::text FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind IN ('r', 'p') AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		AND c.relname <> 'goose_db_version'`) {
		// to_jsonb renders bytea as "\\x" and lowercase hex.
		out[table] = h.rows(`SELECT to_jsonb(t)::text FROM ` + table + ` t ORDER BY 1`)
	}
	if len(out) == 0 {
		h.t.Fatal("the catalog lists no tables")
	}
	return out
}

// requireDump: the database holds exactly the rows of want.
func (h *harness) requireDump(want map[string][]string) {
	h.t.Helper()
	for table, rows := range h.dump() {
		if !slices.Equal(rows, want[table]) {
			h.t.Errorf("%s holds\n%s\nwant\n%s", table, strings.Join(rows, "\n"), strings.Join(want[table], "\n"))
		}
	}
}

// requireEmpty: no table holds a row.
func (h *harness) requireEmpty() {
	h.t.Helper()
	h.requireDump(nil)
}

// seededAccount is what seedEveryTable stored. ids are the IDs the rows of the
// account hold: its own, its profiles' and their dose records'.
type seededAccount struct {
	email  string
	tokens []string // one per session
	code   string   // the pending sign-in code
	ids    []string
}

// seedEveryTable signs email in twice and gives the account rows in every
// user table. It fails when a table got none: a table added later needs a row
// here, so that TestDeletingTheAccountLeavesNothing covers it.
func (h *harness) seedEveryTable(email, nickname string) seededAccount {
	h.t.Helper()
	before := h.dump()
	first, acc := h.account(email)
	second, _ := h.signIn(email)
	if rec := h.acceptDisclaimer(first, "1"); rec.Code != http.StatusOK {
		h.t.Fatalf("accept disclaimer: %d %s", rec.Code, rec.Body)
	}
	kid := h.createProfile(first, with(child(nickname), "is_self", true))
	adult := h.createProfile(first, with(child(nickname), "birth", obj{"value": "1990-01-01", "precision": "day"}, "text_version", "1"))
	d := h.createDose(first, kid.ID, dose("2021-01-15"))
	for resource, body := range map[string]obj{
		"pregnancy":              {"status": "planning"},
		"declarations/pertussis": {"kind": "unknown"},
	} {
		if rec := h.send(first, http.MethodPut, "/api/v1/profiles/"+adult.ID+"/"+resource, body); rec.Code != http.StatusCreated {
			h.t.Fatalf("PUT %s: %d %s", resource, rec.Code, rec.Body)
		}
	}
	if rec := h.requestOTP(email); rec.Code != http.StatusAccepted {
		h.t.Fatalf("request otp: %d %s", rec.Code, rec.Body)
	}
	for table, rows := range h.dump() {
		if len(rows) <= len(before[table]) {
			h.t.Fatalf("seedEveryTable stores no row in %s: seed the table here, and make sure account deletion covers it", table)
		}
	}
	return seededAccount{
		email:  email,
		tokens: []string{first, second},
		code:   h.mailer.code(h.t, email),
		ids:    []string{acc.ID, kid.ID, adult.ID, d.ID},
	}
}

// emailHash is the hash otp_challenges holds for email, as dump shows it.
func emailHash(email string) string {
	m := hmac.New(sha256.New, testPepper)
	m.Write([]byte("email\x00" + email))
	return hex.EncodeToString(m.Sum(nil))
}

// TestDeletingTheAccountLeavesNothing: DELETE /me deletes every row that refers
// to the account, its profiles or its email, ends every session at once, and
// leaves every row of another account as it was.
func TestDeletingTheAccountLeavesNothing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const nickname = "marker-nickname"
	other := h.seedEveryTable("other.person@example.com", "Other")
	want := h.dump()
	a := h.seedEveryTable("secret.person@example.com", nickname)

	holds := func(needle string) []string {
		var tables []string
		for table, rows := range h.dump() {
			if slices.ContainsFunc(rows, func(row string) bool { return strings.Contains(row, needle) }) {
				tables = append(tables, table)
			}
		}
		return tables
	}
	needles := append(slices.Clone(a.ids), a.email, emailHash(a.email), nickname)
	for _, needle := range needles {
		if len(holds(needle)) == 0 {
			t.Fatalf("no table holds %q before the deletion, so its absence would prove nothing", needle)
		}
	}

	requireDeleted(t, h.deleteMe(a.tokens[0]))

	for _, needle := range needles {
		if tables := holds(needle); len(tables) != 0 {
			t.Errorf("%v still hold %q", tables, needle)
		}
	}
	h.requireDump(want)
	for i, token := range a.tokens {
		rec := h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: token})
		requireProblem(t, rec, http.StatusUnauthorized)
		requireClearedCookie(t, rec)
		requireProblem(t, h.deleteMe(token), http.StatusUnauthorized)
		if t.Failed() {
			t.Fatalf("session %d outlived the account", i)
		}
	}
	for _, token := range other.tokens {
		if rec := h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: token}); rec.Code != http.StatusOK {
			t.Errorf("the other account: /me: %d %s", rec.Code, rec.Body)
		}
	}
	for _, s := range []string{"secret.person", nickname} {
		if logs := h.logs.String(); strings.Contains(logs, s) {
			t.Errorf("logs contain %q:\n%s", s, logs)
		}
	}
}

func TestDeletingTheAccountNeedsASessionAndTheCSRFHeader(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	a := h.seedEveryTable("a@example.com", "A")
	want := h.dump()
	requireProblem(t, h.deleteMe(""), http.StatusUnauthorized)
	requireProblem(t, h.do(req{method: http.MethodDelete, path: "/api/v1/me", cookie: a.tokens[0], noCSRF: true}), http.StatusForbidden)
	h.requireDump(want)
}

// TestDeletingAnAccountWithoutStorageConsent: the deletion needs no consent
// (F01.4), whether the storage consent was never given or was withdrawn.
func TestDeletingAnAccountWithoutStorageConsent(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	never, _ := h.signIn("never@example.com")
	requireDeleted(t, h.deleteMe(never))
	withdrawn, _ := h.account("withdrawn@example.com")
	if rec := h.postConsent(withdrawn, map[string]string{"kind": "storeHealthData", "action": "withdraw"}); rec.Code != http.StatusOK {
		t.Fatalf("withdraw: %d %s", rec.Code, rec.Body)
	}
	requireDeleted(t, h.deleteMe(withdrawn))
	h.requireEmpty()
}

// TestFailedAccountDeletionChangesNothing: the deletion is one transaction. A
// foreign key without a cascade, on a table the server does not know, refuses
// its last statement; the answer is 500, every row is still there and the
// session still works.
func TestFailedAccountDeletionChangesNothing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const nickname = "marker-nickname"
	a := h.seedEveryTable("secret.person@example.com", nickname)
	for _, q := range []string{
		`CREATE TABLE blockers (account_id uuid REFERENCES accounts (id))`,
		`INSERT INTO blockers SELECT id FROM accounts`,
	} {
		if _, err := h.db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	want := h.dump()
	rec := h.deleteMe(a.tokens[0])
	requireProblem(t, rec, http.StatusInternalServerError)
	if got := rec.Header().Get("Set-Cookie"); got != "" {
		t.Errorf("Set-Cookie = %q on a failed deletion, want none", got)
	}
	h.requireDump(want)
	if rec := h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: a.tokens[0]}); rec.Code != http.StatusOK {
		t.Errorf("/me after the failed deletion: %d %s", rec.Code, rec.Body)
	}
	for _, s := range []string{"secret.person", nickname} {
		if logs := h.logs.String(); strings.Contains(logs, s) {
			t.Errorf("logs contain %q:\n%s", s, logs)
		}
	}
}

// TestSigningInAfterAccountDeletionStartsAnew: a code sent before the deletion
// does not open a new account after it, and signing in again with the same
// email gives a new, empty account.
func TestSigningInAfterAccountDeletionStartsAnew(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	a := h.seedEveryTable("a@example.com", "A")
	requireDeleted(t, h.deleteMe(a.tokens[0]))
	requireProblem(t, h.verify(a.email, a.code), http.StatusBadRequest)
	h.requireEmpty()

	token, acc := h.signIn(a.email)
	if acc.ID == a.ids[0] {
		t.Errorf("the new account has the deleted account's ID %s", acc.ID)
	}
	st := h.meState(token)
	for _, c := range st.Consents {
		if c.Granted || c.At != "" || c.TextVersion != "" {
			t.Errorf("the new account has a consent: %+v", c)
		}
	}
	if st.Disclaimer.AcceptedVersion != "" {
		t.Errorf("the new account has accepted the disclaimer: %+v", st.Disclaimer)
	}
	if got := decode[[]profileBody](t, h.send(token, http.MethodGet, "/api/v1/profiles", nil)); len(got) != 0 {
		t.Errorf("the new account has profiles: %+v", got)
	}
}

// hold starts a transaction that runs query, and returns the function that
// commits it. A test uses it to stop requests at a lock of its choice.
func (h *harness) hold(query string, args ...any) (release func()) {
	h.t.Helper()
	tx := h.begin()
	if _, err := tx.ExecContext(h.t.Context(), query, args...); err != nil {
		h.t.Fatal(err)
	}
	return func() {
		h.t.Helper()
		if err := tx.Commit(); err != nil {
			h.t.Fatal(err)
		}
	}
}

func (h *harness) begin() *sql.Tx {
	h.t.Helper()
	// The cleanup ends it: a test that fails early must let its requests go.
	tx, err := h.db.BeginTx(context.WithoutCancel(h.t.Context()), nil)
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { _ = tx.Rollback() })
	return tx
}

// TestAccountDeletionWaitsForAWriteInProgress: a write that holds the account
// row when the deletion starts completes, and the deletion then deletes what it
// wrote. The test holds the write at its insert, after its account lock. In the
// profile case the write has inserted the profile and waits to insert its
// membership: a deletion that did not wait for the account row would find no
// profile to delete, and the profile would outlive the account.
func TestAccountDeletionWaitsForAWriteInProgress(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		table string // whose insert the write waits at
		write func(h *harness, token string) func() *httptest.ResponseRecorder
		code  int
	}{
		{"profile", "profile_memberships", func(h *harness, token string) func() *httptest.ResponseRecorder {
			return func() *httptest.ResponseRecorder {
				return h.send(token, http.MethodPost, "/api/v1/profiles", child("A"))
			}
		}, http.StatusCreated},
		{"dose", "dose_records", func(h *harness, token string) func() *httptest.ResponseRecorder {
			p := h.createProfile(token, child("A"))
			return func() *httptest.ResponseRecorder {
				return h.send(token, http.MethodPost, "/api/v1/profiles/"+p.ID+"/doses", dose("2021-01-15"))
			}
		}, http.StatusCreated},
		{"consent", "consent_records", func(h *harness, token string) func() *httptest.ResponseRecorder {
			return func() *httptest.ResponseRecorder {
				return h.postConsent(token, map[string]string{"kind": "emailReminders", "action": "grant", "text_version": "1"})
			}
		}, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			token, _ := h.account("a@example.com")
			write := tc.write(h, token)
			// SHARE stops an insert and lets reads through.
			release := h.hold("LOCK TABLE " + tc.table + " IN SHARE MODE")
			var written, deleted *httptest.ResponseRecorder
			var wg sync.WaitGroup
			wg.Go(func() { written = write() })
			h.waitForLockWaits(1)
			wg.Go(func() { deleted = h.deleteMe(token) })
			h.waitForLockWaits(2)
			release()
			wg.Wait()
			if written.Code != tc.code {
				t.Errorf("write: %d %s, want %d", written.Code, written.Body, tc.code)
			}
			requireDeleted(t, deleted)
			h.requireEmpty()
		})
	}
}

// TestAccountDeletionWaitsForACodeRequest: a code request that is replacing a
// pending code when the deletion starts completes, and the deletion then
// deletes the new code. A trigger holds the request at its insert, after it has
// deleted the old challenge. A deletion that went straight to its DELETE would
// wait for the old row, skip it once it is gone and never see the new one.
func TestAccountDeletionWaitsForACodeRequest(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const email = "a@example.com"
	token, _ := h.account(email)
	if rec := h.requestOTP(email); rec.Code != http.StatusAccepted {
		t.Fatalf("request otp: %d %s", rec.Code, rec.Body)
	}
	h.clock.Advance(identity.ResendInterval)
	for _, q := range []string{
		`CREATE FUNCTION wait_for_test() RETURNS trigger LANGUAGE plpgsql
			AS $$ BEGIN PERFORM pg_advisory_xact_lock(127); RETURN NEW; END $$`,
		`CREATE TRIGGER wait_for_test BEFORE INSERT ON otp_challenges
			FOR EACH ROW EXECUTE FUNCTION wait_for_test()`,
	} {
		if _, err := h.db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	release := h.hold(`SELECT pg_advisory_xact_lock(127)`)
	var requested, deleted *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Go(func() { requested = h.requestOTP(email) })
	h.waitForLockWaits(1)
	wg.Go(func() { deleted = h.deleteMe(token) })
	h.waitForLockWaits(2)
	release()
	wg.Wait()

	if requested.Code != http.StatusAccepted {
		t.Fatalf("request otp: %d %s, want 202", requested.Code, requested.Body)
	}
	requireDeleted(t, deleted)
	h.requireEmpty()
	requireProblem(t, h.verify(email, h.mailer.code(t, email)), http.StatusBadRequest)
}

// TestRequestsDuringAnAccountDeletion: a request that authenticated while the
// deletion held the account row waits for it and then finds no account. Every
// write answers the 401 of a request without a session and stores nothing; a
// second deletion answers 204. The test holds a consent record of the account,
// so the deletion stops there with the account row locked. The two deletions
// and the first write each use a session that is due for renewal, so
// authentication re-issues its cookie before the answer clears it.
func TestRequestsDuringAnAccountDeletion(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	a := h.seedEveryTable("a@example.com", "A")
	token, kid, adult, doseID := a.tokens[0], "/api/v1/profiles/"+a.ids[1], "/api/v1/profiles/"+a.ids[2], a.ids[3]
	h.clock.Advance(identity.ResendInterval)
	third, _ := h.signIn(a.email)
	h.clock.Advance(identity.SessionTouchInterval)
	release := h.hold(`SELECT id FROM consent_records WHERE account_id = $1 FOR UPDATE`, a.ids[0])

	var wg sync.WaitGroup
	var first, second *httptest.ResponseRecorder
	wg.Go(func() { first = h.deleteMe(token) })
	h.waitForLockWaits(1)

	consents := "/api/v1/consents"
	writes := []struct {
		method, path string
		body         obj
	}{
		{http.MethodPost, consents, obj{"kind": "emailReminders", "action": "grant", "text_version": "1"}},
		{http.MethodPost, consents, obj{"kind": "storeHealthData", "action": "withdraw"}},
		{http.MethodPost, consents, obj{"kind": "adultProfile", "action": "grant", "text_version": "1", "profile_id": a.ids[2]}},
		{http.MethodPost, consents, obj{"kind": "adultProfile", "action": "withdraw", "profile_id": a.ids[2]}},
		{http.MethodPost, "/api/v1/disclaimer-acceptances", obj{"version": "1"}},
		{http.MethodPost, "/api/v1/profiles", child("B")},
		{http.MethodPut, kid, child("B")},
		{http.MethodDelete, kid, nil},
		{http.MethodPost, kid + "/doses", dose("2021-02-15")},
		{http.MethodPut, kid + "/doses/" + doseID, dose("2021-02-15")},
		{http.MethodDelete, kid + "/doses/" + doseID, nil},
		{http.MethodPut, adult + "/pregnancy", obj{"status": "planning"}},
		{http.MethodDelete, adult + "/pregnancy", nil},
		{http.MethodPut, adult + "/declarations/pertussis", obj{"kind": "declined"}},
		{http.MethodDelete, adult + "/declarations/pertussis", nil},
	}
	recs := make([]*httptest.ResponseRecorder, len(writes))
	for i, w := range writes {
		session := token // renewed by the first deletion
		if i == 0 {
			session = third
		}
		wg.Go(func() { recs[i] = h.send(session, w.method, w.path, w.body) })
	}
	wg.Go(func() { second = h.deleteMe(a.tokens[1]) })
	h.waitForLockWaits(1 + len(writes) + 1)
	release()
	wg.Wait()

	requireDeleted(t, first)
	requireDeleted(t, second)
	want := h.do(req{method: http.MethodGet, path: "/api/v1/me"}).Body.String()
	for i, w := range writes {
		t.Run(w.method+" "+w.path, func(t *testing.T) {
			requireProblem(t, recs[i], http.StatusUnauthorized)
			if got := recs[i].Body.String(); got != want {
				t.Errorf("body %s, want that of a request without a session, %s", got, want)
			}
			requireClearedCookie(t, recs[i])
		})
	}
	h.requireEmpty()
}

// TestVerificationWaitsForAnAccountDeletion: a verification that reads the
// account while a deletion holds it waits, and then creates a new account. The
// code is requested after the deletion has passed the email's challenge. A
// verification that read the account without a lock would open a session for a
// row that is gone.
func TestVerificationWaitsForAnAccountDeletion(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, old := h.account("a@example.com")
	release := h.hold(`SELECT id FROM consent_records WHERE account_id = $1 FOR UPDATE`, old.ID)
	var deleted, verified *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Go(func() { deleted = h.deleteMe(token) })
	h.waitForLockWaits(1)
	if rec := h.requestOTP("a@example.com"); rec.Code != http.StatusAccepted {
		t.Fatalf("request otp: %d %s", rec.Code, rec.Body)
	}
	code := h.mailer.code(t, "a@example.com")
	wg.Go(func() { verified = h.verify("a@example.com", code) })
	h.waitForLockWaits(2)
	release()
	wg.Wait()

	requireDeleted(t, deleted)
	if verified.Code != http.StatusOK {
		t.Fatalf("verify: %d %s, want 200", verified.Code, verified.Body)
	}
	if got := decode[me](t, verified); got.ID == old.ID {
		t.Errorf("verify answered the deleted account %s", got.ID)
	}
	if rec := h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: sessionCookie(t, verified).Value}); rec.Code != http.StatusOK {
		t.Errorf("/me of the new account: %d %s", rec.Code, rec.Body)
	}
}

// TestAccountDeletionWaitsForAVerification: a verification and a deletion both
// take the email's challenge before the account row, so they never deadlock.
// The test holds the challenge; the verification queues for it first, the
// deletion second. A deletion that locked the account first would hold what
// the verification needs next, and wait for what it holds.
func TestAccountDeletionWaitsForAVerification(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	a := h.seedEveryTable("a@example.com", "A")
	release := h.hold(`SELECT id FROM otp_challenges FOR UPDATE`)
	var deleted, verified *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Go(func() { verified = h.verify(a.email, a.code) })
	h.waitForLockWaits(1)
	wg.Go(func() { deleted = h.deleteMe(a.tokens[0]) })
	h.waitForLockWaits(2)
	release()
	wg.Wait()

	if verified.Code != http.StatusOK {
		t.Fatalf("verify: %d %s, want 200", verified.Code, verified.Body)
	}
	requireDeleted(t, deleted)
	requireProblem(t, h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: sessionCookie(t, verified).Value}), http.StatusUnauthorized)
	h.requireEmpty()
}

// TestAuthenticationDuringAnAccountDeletion: authentication reads the session
// and then its account, so the account can go in between. The answer is the
// 401 of a session that has ended. The test holds the accounts table while the
// request waits to read it, and deletes the account.
func TestAuthenticationDuringAnAccountDeletion(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	tx := h.begin()
	exec := func(query string) {
		t.Helper()
		if _, err := tx.ExecContext(t.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	exec(`LOCK TABLE accounts IN ACCESS EXCLUSIVE MODE`)
	var rec *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Go(func() { rec = h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: token}) })
	h.waitForLockWaits(1)
	exec(`DELETE FROM accounts`)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	requireProblem(t, rec, http.StatusUnauthorized)
	requireClearedCookie(t, rec)
}
