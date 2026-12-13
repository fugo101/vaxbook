// Package rulesource holds the current rule set: the snapshot the app host
// serves at /rules/{version}.json and the engine prepared for it (SAD §5.8).
// Until the editorial store exists, the snapshot is a file embedded in the
// binary (issue #104, Q221); the store will replace the source of the Current
// value, and the routes stay the same.
package rulesource

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"regexp"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// embedded is a copy of engine/testdata/rulesets/illustrative-vn.json: an
// embed pattern cannot reach outside this directory, and Go ignores testdata
// directories. TestEmbeddedSnapshotLoads fails when a contract change breaks
// the copy.
//
//go:embed illustrative-vn.json
var embedded []byte

// versionPattern is what a snapshot's version must match: the version goes
// into the URL path /rules/{version}.json and the X-RuleSet-Version header,
// and the schema only requires it to be non-empty (Q225).
var versionPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// Current is one loaded rule set. It is immutable: a new rule set is a new
// Current, never a change to an existing one.
type Current struct {
	// Version is the snapshot's version.
	Version string
	// Checksum is the SHA-256 of Bytes, in lowercase hex (Q225).
	Checksum string
	// Bytes is the snapshot file exactly as it is served. Never modify it.
	Bytes []byte
	// Engine is the engine prepared for the snapshot.
	Engine *engine.Engine
	// Suspensions are the admin suspensions in force, in the engine.Input
	// shape. They are kept outside the snapshot so that they survive a
	// rollback; there are none until the editorial store adds them (Q224).
	Suspensions []engine.Suspension
}

// Embedded loads the snapshot embedded in the binary (Q221).
func Embedded(env config.Env) (*Current, error) { return Load(embedded, env) }

// Load decodes a snapshot file and prepares the engine for it. It refuses a
// file that does not decode (ruleset.Decode), whose version is not URL-safe,
// that is illustrative while env is not dev, or that ruleset.Validate rejects
// (engine.New). Fixture and demo snapshots are illustrative because they are
// not medically verified (SAD §5.2), so prod refuses them the way it refuses
// the console mailer.
func Load(b []byte, env config.Env) (*Current, error) {
	s, err := ruleset.Decode(b)
	if err != nil {
		return nil, fmt.Errorf("rulesource: %w", err)
	}
	if !versionPattern.MatchString(s.Version) {
		return nil, fmt.Errorf("rulesource: rule set version %q must match %s", s.Version, versionPattern)
	}
	if s.Illustrative && env != config.EnvDev {
		return nil, fmt.Errorf("rulesource: rule set %s is illustrative (not medically verified) and is allowed only with VAXBOOK_ENV=dev", s.Version)
	}
	e, err := engine.New(s)
	if err != nil {
		return nil, fmt.Errorf("rulesource: rule set %s: %w", s.Version, err)
	}
	sum := sha256.Sum256(b)
	return &Current{Version: s.Version, Checksum: hex.EncodeToString(sum[:]), Bytes: bytes.Clone(b), Engine: e}, nil
}
