//go:build js && wasm

// Command wasm is the engine's browser entry point (ADR-0002). It registers
// two global JavaScript functions, each taking and returning a JSON string:
//
//	vaxbookLoadRuleSet(snapshot) → {"ok":true} | {"error":{kind, message?, problems?}}
//	vaxbookEvaluate(input)       → {"output":Output} | {"error":{kind, message?, problems?}}
//
// An argument that is not well-formed UTF-16 is a decode error (issue #62).
// The logic lives in package bridge, which is tested natively and as WASM;
// main_test.go calls the globals themselves through syscall/js.
package main

import (
	"syscall/js"

	"github.com/fugo101/vaxbook/engine/wasm/internal/bridge"
)

func main() {
	register()
	select {} // keep the Go runtime alive for later calls
}

// register sets the two global functions, sharing one fresh Bridge.
func register() {
	var b bridge.Bridge
	js.Global().Set("vaxbookLoadRuleSet", js.FuncOf(func(_ js.Value, args []js.Value) any {
		s, ok := firstString(args)
		if !ok {
			return string(bridge.NotWellFormed())
		}
		return string(b.LoadRuleSet([]byte(s)))
	}))
	js.Global().Set("vaxbookEvaluate", js.FuncOf(func(_ js.Value, args []js.Value) any {
		s, ok := firstString(args)
		if !ok {
			return string(bridge.NotWellFormed())
		}
		return string(b.Evaluate([]byte(s)))
	}))
}

// isWellFormed is String.prototype.isWellFormed (ES2024). It is called
// through Function.prototype.call, since js.Value.Call panics on a
// primitive string.
var isWellFormed = js.Global().Get("String").Get("prototype").Get("isWellFormed")

// firstString returns the first argument if it is a string; anything else
// becomes "" and is reported as a decode error. ok is false when the string
// is not well-formed UTF-16: js.Value.String would replace each unpaired
// surrogate with U+FFFD, so it is rejected before the conversion (issue
// #62).
func firstString(args []js.Value) (s string, ok bool) {
	if len(args) == 0 || args[0].Type() != js.TypeString {
		return "", true
	}
	if !isWellFormed.Call("call", args[0]).Bool() {
		return "", false
	}
	return args[0].String(), true
}
