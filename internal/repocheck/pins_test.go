// Package repocheck holds checks on the repository itself that no single
// package owns.
package repocheck_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// root is the repository root; go test runs a package in its own directory.
const root = "../.."

// pins returns the first submatch of every match of pattern in file (relative
// to the repository root), and fails the test when there is none.
func pins(t *testing.T, file, pattern string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range regexp.MustCompile(pattern).FindAllSubmatch(b, -1) {
		out = append(out, string(m[1]))
	}
	if len(out) == 0 {
		t.Fatalf("%s: nothing matches %q", file, pattern)
	}
	return out
}

// TestGoVersionIsSingleSource: the golang image in the Dockerfile names the Go
// version that ships, and Dependabot bumps it. Every setup-go step takes the
// version from there (scripts/go-version.sh), so CI tests what ships and a
// golang image PR needs no other edit. The go lines of go.mod and tools/go.mod
// are only minimums. They need no check here: setup-go and the golang image set
// GOTOOLCHAIN=local, so go itself refuses a go line above the image's version.
func TestGoVersionIsSingleSource(t *testing.T) {
	if out, err := exec.Command("sh", filepath.Join(root, "scripts", "go-version.sh")).CombinedOutput(); err != nil {
		t.Errorf("scripts/go-version.sh: %v: %s", err, out)
	}
	setup := regexp.MustCompile(`uses: actions/setup-go@`)
	fromImage := regexp.MustCompile(`id: go
 +run: sh scripts/go-version\.sh >> "\$GITHUB_OUTPUT"
 +- uses: actions/setup-go@.*
 +with:
 +go-version: \$\{\{ steps\.go\.outputs\.version \}\}
`)
	runsGo := regexp.MustCompile(`(?m)^\s*(?:-\s+)?(?:run:\s*)?go (?:build|generate|run|test|tool|vet)\b`)
	golang := regexp.MustCompile(`(?m)^[^#\n]*\bgolang[:@]`)
	seen := 0
	// All of .github, so that a composite action counts too.
	err := filepath.WalkDir(filepath.Join(root, ".github"), func(f string, d fs.DirEntry, err error) error {
		if ext := filepath.Ext(f); err != nil || d.IsDir() || ext != ".yml" && ext != ".yaml" {
			return err
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		name := filepath.Base(f)
		steps := len(setup.FindAll(b, -1))
		seen += steps
		if got := len(fromImage.FindAll(b, -1)); got != steps {
			t.Errorf("%s: %d of %d setup-go steps take the Go version from the Dockerfile; copy the two steps of ci.yml", name, got, steps)
		}
		if steps == 0 && runsGo.Match(b) {
			t.Errorf("%s runs go without a setup-go step, so on the runner's own Go; copy the two steps of ci.yml", name)
		}
		if golang.Match(b) {
			t.Errorf("%s names a golang image; only the Dockerfile does", name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("no setup-go step found; the pattern is stale")
	}
}

// TestNodeVersionAgrees: the Node major is one value wherever the build names
// it. No bot bumps it (Dependabot is told to leave its majors alone), and the
// Freshness workflow reports when it falls behind.
func TestNodeVersionAgrees(t *testing.T) {
	const ci = ".github/workflows/ci.yml"
	want := pins(t, ci, `node-version: '(\d+)'`)[0]
	for _, c := range []struct{ file, pattern string }{
		{ci, `node-version: *(\S+)`},
		{"Taskfile.yml", `needs Node (\d+)`},
		{"Dockerfile", `(?m)^FROM node:(\d+)`},
		{"apps/web/package.json", `"node": "\^(\d+)\.`},
		{"apps/web/package.json", `"@types/node": "(\d+)\.`},
	} {
		for _, got := range pins(t, c.file, c.pattern) {
			if strings.Trim(got, "'") != want {
				t.Errorf("%s names Node %s but ci.yml uses %s", c.file, got, want)
			}
		}
	}
	// A setup-node step without node-version would take the runner's Node.
	if steps, named := len(pins(t, ci, `uses: (actions/setup-node)@`)), len(pins(t, ci, `node-version:( )`)); steps != named {
		t.Errorf("ci.yml has %d setup-node steps and %d node-version lines", steps, named)
	}
}

// TestGolangciLintVersionIsSingleSource: CI (version-file) and the Taskfile
// (sh: cat) both read .golangci-lint-version; a pinned version in either would
// bring the two sources back.
func TestGolangciLintVersionIsSingleSource(t *testing.T) {
	version := strings.TrimSpace(pins(t, ".golangci-lint-version", `(?m)^(v\d+\.\d+\.\d+)$`)[0])
	if got := len(pins(t, ".github/workflows/ci.yml", `version-file: (\.golangci-lint-version)`)); got != 2 {
		t.Errorf("ci.yml reads .golangci-lint-version in %d golangci-lint steps, want 2", got)
	}
	pins(t, "Taskfile.yml", `sh: cat (\.golangci-lint-version)`)
	for _, file := range []string{".github/workflows/ci.yml", "Taskfile.yml"} {
		b, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), version) {
			t.Errorf("%s names %s; read .golangci-lint-version instead", file, version)
		}
	}
}

// TestActionsArePinnedBySHA: D6. A tag such as @v7 can be moved to other code;
// every `uses:` is a full commit SHA with a version comment, which Dependabot
// keeps current. Local actions (./) and docker:// references do not apply.
func TestActionsArePinnedBySHA(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no workflow files found: %v", err)
	}
	use := regexp.MustCompile(`(?m)^\s*(?:-\s+)?uses:\s*(\S+)(.*)$`)
	pinned := regexp.MustCompile(`^[\w.-]+/[\w./-]+@[0-9a-f]{40}$`)
	seen := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range use.FindAllStringSubmatch(string(b), -1) {
			seen++
			name := filepath.Base(f)
			if !pinned.MatchString(m[1]) {
				t.Errorf("%s: %s is not pinned by a full commit SHA", name, m[1])
			} else if !regexp.MustCompile(`#\s*v\d`).MatchString(m[2]) {
				t.Errorf("%s: %s has no version comment (# vX.Y.Z)", name, m[1])
			}
		}
	}
	if seen == 0 {
		t.Fatal("no uses: lines found; the pattern is stale")
	}
}

// TestDockerfileSyntaxFrontendIsPinned: a `# syntax=` line makes BuildKit pull
// that frontend image on every build, as a supply-chain input like a base
// image. Dependabot does not read the directive, so the Dockerfile uses the
// frontend built into BuildKit (enough for RUN --mount=type=cache); a directive
// may come back only pinned by digest.
func TestDockerfileSyntaxFrontendIsPinned(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`(?mi)^#\s*syntax\s*=\s*(\S+)`).FindAllStringSubmatch(string(b), -1) {
		if !regexp.MustCompile(`@sha256:[0-9a-f]{64}$`).MatchString(m[1]) {
			t.Errorf("Dockerfile syntax directive %s is not pinned by digest; remove it or pin it", m[1])
		}
	}
}

// TestGoLicenceShips: the binary serves wasm_exec.js, and engine.wasm has the Go
// runtime in it. Go's licence wants its notice and text with both. Vite puts
// apps/web/public into the web build.
func TestGoLicenceShips(t *testing.T) {
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(goroot)), "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	const shipped = "apps/web/public/licenses/go-BSD-3-Clause.txt"
	got, err := os.ReadFile(filepath.Join(root, shipped))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s is not the LICENSE of the Go toolchain; copy that file again", shipped)
	}
}
