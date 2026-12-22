package consent_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
)

// TestCurrentVersionsAreWellFormed: a version is an identifier the client sends
// back, with the pattern of a rule set version.
func TestCurrentVersionsAreWellFormed(t *testing.T) {
	pattern := regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	v := consent.Current()
	for name, version := range map[string]string{
		"StoreHealthData": v.StoreHealthData,
		"EmailReminders":  v.EmailReminders,
		"AdultProfile":    v.AdultProfile,
		"Disclaimer":      v.Disclaimer,
	} {
		if !pattern.MatchString(version) {
			t.Errorf("%s version %q does not match %s", name, version, pattern)
		}
	}
}

// The one function that may delete consent records, and the one file outside
// its own that may name it (SAD §6.1 "Hard delete"). Paths are relative to
// apps/api.
const (
	deleter     = "DeleteRecords"
	deleterFile = "internal/consent/consent.go"
	deleterUser = "cmd/vaxbook/main.go"
)

// TestConsentRecordsAreAppendOnly: no code updates a consent record, and only
// consent.DeleteRecords, the account deletion's, deletes one (SAD §6.1). It
// checks every non-test Go file under apps/api except the generated ent code
// with appendOnlyViolations.
func TestConsentRecordsAreAppendOnly(t *testing.T) {
	const root = "../.." // apps/api
	skip := filepath.Join(root, "internal", "store", "ent")
	parsed := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == skip {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		parsed[rel] = true
		violations, err := appendOnlyViolations(rel, src)
		for _, v := range violations {
			t.Error(v)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{deleterFile, deleterUser} {
		if !parsed[path] {
			t.Errorf("%s was not parsed; is the walk rooted at apps/api?", path)
		}
	}
}

// appendOnlyViolations lists what in the Go file src, at path under apps/api,
// could change a stored consent record. A ConsentRecord client may only be
// called at once for an insert or a read: any other method, and a client kept
// in a variable, passed on or taken as a method value, is a violation, since
// through those Update* or Delete* can be called where this check cannot see
// it. So is a string literal that updates, deletes from, truncates or merges
// into consent_records: ent is generated with sql/execquery, so raw SQL can
// reach the table. The function deleter of deleterFile may also call Delete,
// and only deleterUser may name that function.
func appendOnlyViolations(path string, src []byte) ([]string, error) {
	rawSQL := regexp.MustCompile(`(?i)\b(update|delete\s+from|truncate(\s+table)?|merge\s+into)\s+(only\s+)?("?\w+"?\.)?"?consent_records\b`)
	allowed := map[string]bool{"Create": true, "CreateBulk": true, "MapCreateBulk": true, "Query": true, "Get": true, "GetX": true, "QueryAccount": true}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []string
	violation := func(n ast.Node, what string) {
		out = append(out, fset.Position(n.Pos()).String()+": "+what+": consent records are append-only")
	}
	// pkg.ConsentRecord, with pkg an imported package, is the type
	// ent.ConsentRecord, not a client.
	pkgs := map[string]bool{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return nil, err
		}
		name := p[strings.LastIndex(p, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		pkgs[name] = true
	}
	for _, decl := range f.Decls {
		fn, _ := decl.(*ast.FuncDecl)
		deletes := fn != nil && fn.Recv == nil && fn.Name.Name == deleter && path == deleterFile
		called := map[*ast.SelectorExpr]bool{} // clients a method is selected on
		ast.Inspect(decl, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				if n.Name == deleter && path != deleterUser && (!deletes || n != fn.Name) {
					violation(n, "a use of "+deleter+" other than the account deletion's")
				}
			case *ast.SelectorExpr:
				// ast.Inspect visits x.ConsentRecord.M before x.ConsentRecord.
				if client, ok := n.X.(*ast.SelectorExpr); ok && client.Sel.Name == "ConsentRecord" {
					called[client] = true
					if !allowed[n.Sel.Name] && (!deletes || n.Sel.Name != "Delete") {
						violation(n, "ConsentRecord."+n.Sel.Name)
					}
				}
				if n.Sel.Name != "ConsentRecord" || called[n] {
					return true
				}
				if pkg, ok := n.X.(*ast.Ident); !ok || !pkgs[pkg.Name] {
					violation(n, "a ConsentRecord client used other than by calling Create or Query on it")
				}
			case *ast.BasicLit:
				if n.Kind != token.STRING {
					return true
				}
				if s, err := strconv.Unquote(n.Value); err == nil && rawSQL.MatchString(s) {
					violation(n, "SQL that changes consent_records")
				}
			}
			return true
		})
	}
	return out, nil
}

// TestAppendOnlyCheckAllowsOneDeleter: the exception of
// TestConsentRecordsAreAppendOnly holds for one function by name and file, for
// Delete only. A second function that deletes, and a second user of the first,
// are violations.
func TestAppendOnlyCheckAllowsOneDeleter(t *testing.T) {
	const remove = `{ _, err := tx.ConsentRecord.Delete().Exec(ctx); return err }`
	for _, c := range []struct {
		name, path, src string
		violations      int
	}{
		{"the deleter", deleterFile, `func DeleteRecords() error ` + remove, 0},
		{"main names it", deleterUser, `func run() { use(consent.DeleteRecords) }`, 0},
		{"a second function in its file", deleterFile, `func DeleteRecords() error ` + remove + `
			func Purge() error ` + remove, 1},
		{"a method of its name", deleterFile, `func (s *Service) DeleteRecords() error ` + remove, 2},
		{"a function of its name elsewhere", "internal/profiles/profiles.go", `func DeleteRecords() error ` + remove, 2},
		{"a second user in its package", deleterFile, `func (s *Service) Withdraw() error { return DeleteRecords() }`, 1},
		{"a second user elsewhere", "internal/profiles/profiles.go", `func Delete() error { return consent.DeleteRecords() }`, 1},
		{"DeleteOneID in the deleter", deleterFile, `func DeleteRecords() error { return tx.ConsentRecord.DeleteOneID(id).Exec(ctx) }`, 1},
		{"an update in the deleter", deleterFile, `func DeleteRecords() error { return tx.ConsentRecord.Update().Exec(ctx) }`, 1},
		{"SQL in the deleter", deleterFile, "func DeleteRecords() error { return exec(`DELETE FROM consent_records`) }", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := appendOnlyViolations(c.path, []byte("package p\n"+c.src))
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != c.violations {
				t.Errorf("%d violations, want %d:\n%s", len(got), c.violations, strings.Join(got, "\n"))
			}
		})
	}
}
