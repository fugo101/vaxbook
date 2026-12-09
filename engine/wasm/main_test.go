//go:build js && wasm

package main

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"syscall/js"
	"testing"
)

const testdata = "../testdata"

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// call invokes a global the way a browser does and requires a JS string back.
func call(t *testing.T, name string, args ...any) string {
	t.Helper()
	f := js.Global().Get(name)
	if f.Type() != js.TypeFunction {
		t.Fatalf("global %s is %s, want function", name, f.Type())
	}
	res := f.Invoke(args...)
	if res.Type() != js.TypeString {
		t.Fatalf("%s returned %s, want string", name, res.Type())
	}
	return res.String()
}

// jsString joins parts (Go strings or js.Values) in JavaScript, so a part
// can carry an unpaired surrogate, which no Go string can. It goes through
// String.prototype.concat.call, since js.Value.Call panics on a primitive
// string.
func jsString(parts ...any) js.Value {
	return js.Global().Get("String").Get("prototype").Get("concat").Call("call", append([]any{""}, parts...)...)
}

// unit is the one-code-unit JavaScript string with code unit u.
func unit(u int) js.Value { return js.Global().Get("String").Call("fromCharCode", u) }

// contains reports whether s contains sub.
func contains(s, sub string) bool { return bytes.Contains([]byte(s), []byte(sub)) }

// TestJSBoundary runs one golden case through the registered globals, so the
// global names, argument handling and string results are covered, not only
// package bridge.
func TestJSBoundary(t *testing.T) {
	register()
	f := filepath.Join(testdata, "golden", "f13-on-track.json")
	var g struct {
		RuleSet string         `json:"ruleset"`
		Input   jsontext.Value `json:"input"`
		Output  jsontext.Value `json:"output"`
	}
	if err := json.Unmarshal(read(t, f), &g, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("%s: %v", f, err)
	}

	// Before a rule set loads, and with a non-string argument, the globals
	// still answer with a JSON error string.
	if got := call(t, "vaxbookEvaluate", string(g.Input)); !bytes.Contains([]byte(got), []byte(`"kind":"notLoaded"`)) {
		t.Errorf("vaxbookEvaluate before load = %s", got)
	}
	if got := call(t, "vaxbookLoadRuleSet", 42); !bytes.Contains([]byte(got), []byte(`"kind":"decode"`)) {
		t.Errorf("vaxbookLoadRuleSet(42) = %s", got)
	}

	// An argument that is not well-formed UTF-16 (an unpaired surrogate) is
	// a decode error, never a U+FFFD replacement (#62, SAD §5.1). Two IDs
	// that differ only in their lone surrogate must not collapse into a
	// duplicate. A paired surrogate (an astral character) is well-formed.
	lone := jsString(`{"version":"v","diseases":[{"id":"a`, unit(0xD800), `","name":"A"}],"series":[]}`)
	if got := call(t, "vaxbookLoadRuleSet", lone); !contains(got, `"kind":"decode"`) {
		t.Errorf("vaxbookLoadRuleSet(lone surrogate in an ID) = %s, want kind decode", got)
	}
	twoLone := jsString(`{"version":"v","diseases":[{"id":"a`, unit(0xD800), `","name":"A"},{"id":"a`, unit(0xDC00),
		`","name":"B"}],"series":[]}`)
	if got := call(t, "vaxbookLoadRuleSet", twoLone); !contains(got, `"kind":"decode"`) || contains(got, "DUPLICATE_ID") {
		t.Errorf("vaxbookLoadRuleSet(two IDs with lone surrogates) = %s, want kind decode and no DUPLICATE_ID", got)
	}
	if got := call(t, "vaxbookLoadRuleSet", `{"version":"v","diseases":[{"id":"a","name":"A😀"}],"series":[]}`); got != `{"ok":true}` {
		t.Errorf("vaxbookLoadRuleSet(paired surrogate in a name) = %s, want ok", got)
	}

	snapshot := read(t, filepath.Join(testdata, "rulesets", g.RuleSet+".json"))
	if got := call(t, "vaxbookLoadRuleSet", string(snapshot)); got != `{"ok":true}` {
		t.Fatalf("vaxbookLoadRuleSet = %s", got)
	}
	want := bytes.Clone(g.Output)
	if err := (*jsontext.Value)(&want).Compact(); err != nil {
		t.Fatal(err)
	}
	want = append(append([]byte(`{"output":`), want...), '}')
	if got := call(t, "vaxbookEvaluate", string(g.Input)); got != string(want) {
		t.Errorf("vaxbookEvaluate:\ngot  %s\nwant %s", got, want)
	}

	// The same for an input: one dose ID with a lone surrogate, two that
	// differ only in theirs, and a free product with a paired one.
	const head = `{"today":"2026-04-01","profile":{"birth":{"value":"2026-02-01","precision":"day"}},"doses":[`
	const dose = `","diseases":["measles"],"date":{"precision":"unknown"}}`
	if got := call(t, "vaxbookEvaluate", jsString(head, `{"id":"r`, unit(0xD800), dose, `]}`)); !contains(got, `"kind":"decode"`) {
		t.Errorf("vaxbookEvaluate(lone surrogate in a dose ID) = %s, want kind decode", got)
	}
	got := call(t, "vaxbookEvaluate", jsString(head, `{"id":"r`, unit(0xD800), dose, `,{"id":"r`, unit(0xDC00), dose, `]}`))
	if !contains(got, `"kind":"decode"`) || contains(got, "DUPLICATE_ID") {
		t.Errorf("vaxbookEvaluate(two dose IDs with lone surrogates) = %s, want kind decode and no DUPLICATE_ID", got)
	}
	paired := head + `{"id":"r1","diseases":["measles"],"freeProduct":"X😀","date":{"precision":"unknown"}}]}`
	if got := call(t, "vaxbookEvaluate", paired); !strings.HasPrefix(got, `{"output":`) {
		t.Errorf("vaxbookEvaluate(paired surrogate in a free product) = %s, want an output", got)
	}
}
