package main

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/fugo101/vaxbook/apps/api/internal/store"
	"github.com/fugo101/vaxbook/apps/api/internal/store/storetest"
)

var pg *storetest.Server

// runServerEnv makes the test binary run main instead of the tests, so a test
// can start the real server as a child process and send it signals.
const runServerEnv = "VAXBOOK_TEST_RUN_SERVER"

func TestMain(m *testing.M) {
	if os.Getenv(runServerEnv) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(storetest.Main(m, &pg))
}

// TestSIGTERMLetsAnInFlightRequestFinish is the regression test for the bug
// fixed in PR #4 (issue #101, Q276): with the signal context as the server's
// BaseContext, SIGTERM cancelled every in-flight request's context, so its
// database work failed. Here a request is held inside its database work (its
// insert waits for a lock the test holds) when SIGTERM arrives. The test lets
// it go only once the server has closed its listener; the request must still
// succeed, and the process must exit 0.
func TestSIGTERMLetsAnInFlightRequestFinish(t *testing.T) {
	url := pg.NewURL(t)
	srv := startServer(t, url)
	addr, _ := srv.await(t, "listening")["addr"].(string)

	db, err := store.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	lock, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Rollback() }()
	if _, err := lock.ExecContext(t.Context(), "LOCK TABLE otp_challenges IN SHARE MODE"); err != nil {
		t.Fatal(err)
	}

	// The goroutine reports through the channel only: a t.Logf after the test
	// has ended (it failed before reading the channel) would panic.
	type result struct {
		status int
		err    error
	}
	done := make(chan result, 1)
	go func() {
		req, _ := http.NewRequest(http.MethodPost, "http://"+addr+"/api/v1/auth/otp", strings.NewReader(`{"email":"a@example.com"}`))
		req.Host = "vaxbook.test"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-VaxBook-CSRF", "1")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			done <- result{err: err}
			return
		}
		_ = resp.Body.Close()
		done <- result{status: resp.StatusCode}
	}()
	storetest.WaitForLockWaiters(t, db, "otp_challenges", 1)

	if err := srv.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	srv.await(t, "shutting down")
	awaitClosed(t, addr)
	if err := lock.Commit(); err != nil {
		t.Fatal(err)
	}

	if got := <-done; got.err != nil || got.status != http.StatusAccepted {
		t.Fatalf("in-flight request: status %d, error %v; want 202", got.status, got.err)
	}
	select {
	case err := <-srv.exited:
		if err != nil {
			t.Fatalf("server exit: %v, want status 0", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("server still running 30s after SIGTERM")
	}
}

// server is a child process running main, and its log records.
type server struct {
	cmd     *exec.Cmd
	records chan map[string]any
	exited  chan error
}

// startServer runs main in a child process against the database at url, on a
// free loopback port, with the dev console mailer.
func startServer(t *testing.T, url string) *server {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = []string{
		runServerEnv + "=1",
		"VAXBOOK_ENV=dev",
		"VAXBOOK_HTTP_ADDR=127.0.0.1:0",
		"VAXBOOK_DATABASE_URL=" + url,
		"VAXBOOK_APP_HOST=vaxbook.test",
		"VAXBOOK_OTP_PEPPER=test-pepper-test-pepper-test-pepper!",
		"VAXBOOK_MAILER=console",
	}
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() }) // a no-op once it has exited
	s := &server{cmd: cmd, records: make(chan map[string]any, 1000), exited: make(chan error, 1)}
	go func() {
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			var rec map[string]any
			if json.Unmarshal(sc.Bytes(), &rec) == nil {
				s.records <- rec
			}
		}
		close(s.records)
		s.exited <- cmd.Wait() // after the last read, as StdoutPipe requires
	}()
	return s
}

// await returns the first log record with message msg, skipping earlier ones.
func (s *server) await(t *testing.T, msg string) map[string]any {
	t.Helper()
	timeout := time.After(30 * time.Second)
	for {
		select {
		case rec, ok := <-s.records:
			if !ok {
				t.Fatalf("server exited before logging %q", msg)
			}
			if rec["msg"] == msg {
				return rec
			}
		case <-timeout:
			t.Fatalf("no %q log within 30s", msg)
		}
	}
}

// awaitClosed waits until addr refuses connections: the server has stopped
// accepting and is draining.
func awaitClosed(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		c, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			return
		}
		_ = c.Close()
		if time.Now().After(deadline) {
			t.Fatal("listener still open 30s after SIGTERM")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
