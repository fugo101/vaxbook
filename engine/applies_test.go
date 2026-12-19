package engine_test

import (
	"testing"

	"github.com/fugo101/vaxbook/engine"
)

func TestApplies(t *testing.T) {
	e := loadEngine(t, "illustrative-boosters")
	for _, tc := range []struct {
		name, disease string
		kind          engine.DeclarationKind
		want          bool
	}{
		{"known disease", "tetanus", engine.DeclaredUnknown, true},
		{"unknown disease", "removed-disease", engine.DeclaredUnknown, false},
		{"immune on a booster disease", "tetanus", engine.DeclaredImmune, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := e.Applies(engine.Declaration{Disease: tc.disease, Kind: tc.kind}); got != tc.want {
				t.Errorf("Applies = %t, want %t", got, tc.want)
			}
		})
	}
}
