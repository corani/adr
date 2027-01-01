package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The default templates contain Go template syntax, so their file names
// must start with an underscore for Jekyll/GitHub Pages to skip them
// instead of trying to process them as Liquid.
func TestInitConfigTemplateNamesAreSkippedByJekyll(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, os.Mkdir(filepath.Join(dir, ".git"), 0o750))

	t.Chdir(dir)

	conf, err := InitConfig(filepath.Join("docs", "adr"))
	require.NoError(t, err)

	for _, tmpl := range []string{conf.AdrTemplate, conf.IndexTemplate} {
		assert.True(t, strings.HasPrefix(filepath.Base(tmpl), "_"), "template %q does not start with an underscore", tmpl)
	}

	require.NoError(t, Init(conf))

	for _, tmpl := range []string{conf.AdrTemplate, conf.IndexTemplate} {
		assert.FileExists(t, filepath.Join(conf.Project, tmpl), "template %q was not created", tmpl)
	}
}
