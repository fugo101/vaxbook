package rulesource_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
	"github.com/fugo101/vaxbook/apps/api/internal/rulesource"
	"github.com/fugo101/vaxbook/ruleset"
)

// snapshot is a valid one-disease snapshot with the given version; extra is
// spliced in after the version member.
func snapshot(version, extra string) []byte {
	return fmt.Appendf(nil, `{"version":%q,%s"diseases":[{"id":"d","name":"D"}],`+
		`"series":[{"id":"s","disease":"d","stage":"childhood","plans":[{"id":"p","doses":[`+
		`{"minAge":"P6W","recommended":{"from":"birth","offset":"P2M"}}]}]}]}`, version, extra)
}

// TestLoadRefuses: the binary refuses to start on a snapshot that does not
// decode, that Validate rejects, whose version is not URL-safe (Q225), or that
// is illustrative in prod (Q221).
func TestLoadRefuses(t *testing.T) {
	t.Parallel()
	// A disease ID used twice is a DUPLICATE_ID Reject.
	rejected := bytes.Replace(snapshot("v1", ""), []byte(`"diseases":[{"id":"d","name":"D"}]`),
		[]byte(`"diseases":[{"id":"d","name":"D"},{"id":"d","name":"D"}]`), 1)
	refused := []struct {
		name string
		b    []byte
		env  config.Env
		want string // in the error
	}{
		{"does not decode", snapshot("v1", `"unknownMember":1,`), config.EnvDev, "decode rule set snapshot"},
		{"rejected", rejected, config.EnvDev, "DUPLICATE_ID"},
		{"version with a space", snapshot("v 1", ""), config.EnvDev, "must match"},
		{"version with a slash", snapshot("v/1", ""), config.EnvDev, "must match"},
		{"version of 65 characters", snapshot(strings.Repeat("v", 65), ""), config.EnvDev, "must match"},
		{"illustrative in prod", snapshot("v1", `"illustrative":true,`), config.EnvProd, "illustrative"},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			cur, err := rulesource.Load(c.b, c.env)
			if err == nil {
				t.Fatalf("loaded %s, want refused", cur.Version)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want it to mention %q", err, c.want)
			}
		})
	}
	var rejectedErr *ruleset.RejectedError
	if _, err := rulesource.Load(rejected, config.EnvDev); !errors.As(err, &rejectedErr) {
		t.Errorf("rejected: err = %v, want a *ruleset.RejectedError", err)
	}

	accepted := []struct {
		name    string
		b       []byte
		env     config.Env
		version string
	}{
		{"illustrative in dev", snapshot("v1", `"illustrative":true,`), config.EnvDev, "v1"},
		{"not illustrative in prod", snapshot("v1", ""), config.EnvProd, "v1"},
		{"version of 64 characters", snapshot(strings.Repeat("v", 64), ""), config.EnvDev, strings.Repeat("v", 64)},
		{"version with every allowed kind of character", snapshot("Aa0._-", ""), config.EnvDev, "Aa0._-"},
	}
	for _, c := range accepted {
		t.Run(c.name, func(t *testing.T) {
			cur, err := rulesource.Load(c.b, c.env)
			if err != nil {
				t.Fatal(err)
			}
			requireLoaded(t, cur, c.b, c.version)
		})
	}
}

// TestEmbeddedSnapshotLoads: the embedded copy of illustrative-vn.json loads
// in dev, so a contract change that breaks the copy fails here; prod refuses
// it, since it is illustrative (Q221).
func TestEmbeddedSnapshotLoads(t *testing.T) {
	t.Parallel()
	cur, err := rulesource.Embedded(config.EnvDev)
	if err != nil {
		t.Fatal(err)
	}
	requireLoaded(t, cur, cur.Bytes, "illustrative-vn-s2")
	if _, err := rulesource.Embedded(config.EnvProd); err == nil || !strings.Contains(err.Error(), "illustrative") {
		t.Fatalf("prod: err = %v, want the illustrative snapshot refused", err)
	}
}

func requireLoaded(t *testing.T, cur *rulesource.Current, b []byte, version string) {
	t.Helper()
	sum := sha256.Sum256(b)
	switch {
	case cur.Version != version:
		t.Errorf("Version = %q, want %q", cur.Version, version)
	case cur.Checksum != hex.EncodeToString(sum[:]):
		t.Errorf("Checksum = %q, want the SHA-256 of the file", cur.Checksum)
	case !bytes.Equal(cur.Bytes, b):
		t.Errorf("Bytes differ from the file")
	case cur.Engine == nil:
		t.Errorf("Engine is nil")
	case len(cur.Suspensions) != 0:
		t.Errorf("Suspensions = %v, want none", cur.Suspensions)
	}
}
