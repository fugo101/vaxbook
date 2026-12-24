package main

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
)

// TestProdRefusesNoWebBuild: prod does not start without the web app (issue
// #134). dev does, for work on the API alone.
func TestProdRefusesNoWebBuild(t *testing.T) {
	none := fstest.MapFS{".gitkeep": {}}
	built := fstest.MapFS{".gitkeep": {}, "index.html": {}}
	if err := requireWeb(none, config.EnvProd); err == nil || !strings.Contains(err.Error(), "web build") {
		t.Errorf("prod without a web build: err = %v, want it refused", err)
	}
	if err := requireWeb(none, config.EnvDev); err != nil {
		t.Errorf("dev without a web build: %v", err)
	}
	if err := requireWeb(built, config.EnvProd); err != nil {
		t.Errorf("prod with a web build: %v", err)
	}
}
