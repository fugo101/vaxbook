package config_test

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
)

func env(overrides map[string]string) func(string) string {
	base := map[string]string{
		"VAXBOOK_ENV":          "dev",
		"VAXBOOK_DATABASE_URL": "postgres://localhost/vaxbook",
		"VAXBOOK_APP_HOST":     "localhost",
		"VAXBOOK_OTP_PEPPER":   strings.Repeat("p", config.MinPepperLen),
		"VAXBOOK_MAILER":       "console",
	}
	for k, v := range overrides {
		base[k] = v
	}
	return func(k string) string { return base[k] }
}

func TestDevConfig(t *testing.T) {
	c, err := config.FromEnv(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8080" || c.Env != config.EnvDev {
		t.Fatalf("defaults wrong: %+v", c)
	}
}

func TestConsoleMailerIsDevOnly(t *testing.T) {
	for _, e := range []string{"prod", ""} { // empty defaults to prod
		_, err := config.FromEnv(env(map[string]string{"VAXBOOK_ENV": e}))
		if err == nil || !strings.Contains(err.Error(), "console") {
			t.Errorf("VAXBOOK_ENV=%q: err = %v, want console mailer rejected", e, err)
		}
	}
}

func TestInvalidConfig(t *testing.T) {
	cases := map[string]map[string]string{
		"no database":   {"VAXBOOK_DATABASE_URL": ""},
		"no host":       {"VAXBOOK_APP_HOST": ""},
		"host w/ port":  {"VAXBOOK_APP_HOST": "localhost:8080"},
		"short pepper":  {"VAXBOOK_OTP_PEPPER": "short"},
		"no mailer":     {"VAXBOOK_MAILER": ""},
		"bad env":       {"VAXBOOK_ENV": "staging"},
		"bad log level": {"VAXBOOK_LOG_LEVEL": "loud"},
	}
	for name, o := range cases {
		if _, err := config.FromEnv(env(o)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// TestWeakPepperIsRefusedInProd: in prod the pepper must not be the placeholder
// of .env.example or another low-entropy value; dev keeps accepting them, so
// `cp .env.example .env.dev` still runs (issue #9).
func TestWeakPepperIsRefusedInProd(t *testing.T) {
	weak := map[string]string{
		".env.example":      envExample(t, "VAXBOOK_OTP_PEPPER"),
		"one byte repeated": strings.Repeat("p", 64),
		"one word repeated": strings.Repeat("pepper", 8),
	}
	for name, pepper := range weak {
		_, err := config.FromEnv(env(map[string]string{"VAXBOOK_ENV": "prod", "VAXBOOK_OTP_PEPPER": pepper}))
		if err == nil || !strings.Contains(err.Error(), "VAXBOOK_OTP_PEPPER") {
			t.Errorf("prod, %s pepper: err = %v, want the pepper refused", name, err)
		}
		if _, err := config.FromEnv(env(map[string]string{"VAXBOOK_OTP_PEPPER": pepper})); err != nil {
			t.Errorf("dev, %s pepper: %v", name, err)
		}
	}

	// What .env.example says to run, `openssl rand -base64 48`, passes.
	b := make([]byte, 48)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	_, err := config.FromEnv(env(map[string]string{"VAXBOOK_ENV": "prod", "VAXBOOK_OTP_PEPPER": base64.StdEncoding.EncodeToString(b)}))
	if err == nil || !strings.Contains(err.Error(), "console") { // console is dev-only, so prod always fails here
		t.Fatalf("prod: err = %v, want the console mailer refused", err)
	}
	if strings.Contains(err.Error(), "VAXBOOK_OTP_PEPPER") {
		t.Errorf("prod, generated pepper refused: %v", err)
	}
}

// envExample returns the value .env.example gives key.
func envExample(t *testing.T, key string) string {
	t.Helper()
	f, err := os.Open("../../../../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), key+"="); ok {
			return v
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	t.Fatalf(".env.example has no %s", key)
	return ""
}
