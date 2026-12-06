package engine_test

import (
	"testing"

	"github.com/fugo101/vaxbook/engine"
)

// BenchmarkEvaluate measures one evaluation including JSON: DecodeInput,
// Evaluate and EncodeOutput of the next golden input, cycling through the
// corpus (SAD §5.5). Engines and inputs are loaded once, outside the timer.
// It is run natively and under js/wasm by task bench.
func BenchmarkEvaluate(b *testing.B) {
	type op struct {
		e  *engine.Engine
		in []byte
	}
	engines := map[string]*engine.Engine{}
	var ops []op
	for _, path := range goldenFiles(b) {
		g := readGolden(b, path)
		e, ok := engines[g.RuleSet]
		if !ok {
			e = loadEngine(b, g.RuleSet)
			engines[g.RuleSet] = e
		}
		ops = append(ops, op{e: e, in: []byte(g.Input)})
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		o := ops[i%len(ops)]
		in, err := engine.DecodeInput(o.in)
		if err != nil {
			b.Fatal(err)
		}
		out, err := o.e.Evaluate(in)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := engine.EncodeOutput(out); err != nil {
			b.Fatal(err)
		}
	}
}
