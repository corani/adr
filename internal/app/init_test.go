package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The default templates contain Go template syntax, so their file names
// must start with an underscore for Jekyll/GitHub Pages to skip them
// instead of trying to process them as Liquid.
func TestInitConfigTemplateNamesAreSkippedByJekyll(t *testing.T) {
	dir := t.TempDir()

	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o750); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}

	t.Chdir(dir)

	conf, err := InitConfig(filepath.Join("docs", "adr"))
	if err != nil {
		t.Fatalf("InitConfig: %v", err)
	}

	for _, tmpl := range []string{conf.AdrTemplate, conf.IndexTemplate} {
		if base := filepath.Base(tmpl); !strings.HasPrefix(base, "_") {
			t.Errorf("template %q does not start with an underscore", tmpl)
		}
	}

	if err := Init(conf); err != nil {
		t.Fatalf("Init: %v", err)
	}

	for _, tmpl := range []string{conf.AdrTemplate, conf.IndexTemplate} {
		if _, err := os.Stat(filepath.Join(conf.Project, tmpl)); err != nil {
			t.Errorf("template %q was not created: %v", tmpl, err)
		}
	}
}
