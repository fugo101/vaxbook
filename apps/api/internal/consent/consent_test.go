package consent_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
)

// TestCurrentVersionsAreWellFormed: a version is an identifier the client
// sends back, with the pattern of a rule set version (Q225).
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

// TestConsentRecordsAreAppendOnly: no code updates or deletes a consent
// record (SAD §6.1). It parses every non-test Go file under apps/api except
// the generated ent code. A ConsentRecord client may only be called at once
// for an insert or a read: any other method, and a client kept in a variable,
// passed on or taken as a method value, fails, since through those Update* or
// Delete* can be called where this test cannot see it. A string literal that
// updates, deletes from, truncates or merges into consent_records fails too:
// ent is generated with sql/execquery, so raw SQL can reach the table. Account
// deletion will be the one allowed caller.
func TestConsentRecordsAreAppendOnly(t *testing.T) {
	const root = "../.." // apps/api
	skip := filepath.Join(root, "internal", "store", "ent")
	rawSQL := regexp.MustCompile(`(?i)\b(update|delete\s+from|truncate(\s+table)?|merge\s+into)\s+(only\s+)?("?\w+"?\.)?"?consent_records\b`)
	allowed := map[string]bool{"Create": true, "CreateBulk": true, "MapCreateBulk": true, "Query": true, "Get": true, "GetX": true, "QueryAccount": true}
	self := filepath.Join(root, "internal", "consent", "consent.go")
	parsed := false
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
		parsed = parsed || path == self
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		// pkg.ConsentRecord, with pkg an imported package, is the type
		// ent.ConsentRecord, not a client.
		pkgs := map[string]bool{}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			name := p[strings.LastIndex(p, "/")+1:]
			if imp.Name != nil {
				name = imp.Name.Name
			}
			pkgs[name] = true
		}
		called := map[*ast.SelectorExpr]bool{} // clients a method is selected on
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				// ast.Inspect visits x.ConsentRecord.M before x.ConsentRecord.
				if client, ok := n.X.(*ast.SelectorExpr); ok && client.Sel.Name == "ConsentRecord" {
					called[client] = true
					if !allowed[n.Sel.Name] {
						t.Errorf("%s: ConsentRecord.%s: consent records are append-only", fset.Position(n.Pos()), n.Sel.Name)
					}
				}
				if n.Sel.Name != "ConsentRecord" || called[n] {
					return true
				}
				if pkg, ok := n.X.(*ast.Ident); !ok || !pkgs[pkg.Name] {
					t.Errorf("%s: a ConsentRecord client used other than by calling Create or Query on it: consent records are append-only", fset.Position(n.Pos()))
				}
			case *ast.BasicLit:
				if n.Kind != token.STRING {
					return true
				}
				if s, err := strconv.Unquote(n.Value); err == nil && rawSQL.MatchString(s) {
					t.Errorf("%s: SQL that changes consent_records: consent records are append-only", fset.Position(n.Pos()))
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !parsed {
		t.Fatalf("%s was not parsed; is the walk rooted at apps/api?", self)
	}
}
