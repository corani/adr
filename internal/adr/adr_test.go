package adr

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/frontmatter"
	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/template"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readFrontmatter(t *testing.T, data []byte) (map[string]any, []byte) {
	t.Helper()

	var fields map[string]any

	body, err := frontmatter.Parse(bytes.NewReader(data), &fields)
	require.NoError(t, err)

	return fields, body
}

func TestUpdatePreservesCustomFrontmatter(t *testing.T) {
	t.Parallel()

	const contents = `---
type: adr
number: 1
title: Use PostgreSQL
date: 2025-01-01
status: proposed
owner: payments
tags: [storage, backend]
review:
  required: false
  id: "007"
---
# Decision
`

	dir := t.TempDir()
	path := filepath.Join(dir, "0001-use-postgresql.md")

	require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))

	record, err := Parse(path)
	require.NoError(t, err)

	record.Status = StatusAccepted

	conf := &config.Config{Project: dir, Root: ".", AdrTemplate: "", IndexTemplate: ""}
	require.NoError(t, Update(conf, record))

	updated, err := os.ReadFile(path) // #nosec G304 -- fixed filename in t.TempDir()
	require.NoError(t, err)

	want, wantBody := readFrontmatter(t, []byte(contents))
	want["status"] = string(StatusAccepted)
	got, gotBody := readFrontmatter(t, updated)

	assert.Equal(t, want, got)
	assert.Equal(t, wantBody, gotBody)
}

func TestCreateWithYAMLSpecialCharacters(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	conf := &config.Config{Project: dir, Root: ".", AdrTemplate: "adr.md", IndexTemplate: ""}

	require.NoError(t, template.Write("adr.md", filepath.Join(dir, conf.AdrTemplate)))

	titles := []string{
		"Auth: use OAuth2",
		`Auth: use "OAuth2" #1`,
		`Use "PostgreSQL" & 'Redis'`,
		`[RFC] #42: C:\path\to\file`,
		`{env: "prod"} & *alias | >literal`,
		"Next decision",
	}

	for idx, title := range titles {
		created, err := Create(conf, title, 0)
		require.NoError(t, err, "Create(%q)", title)

		wantNumber := Number(idx + 1)
		assert.Equal(t, wantNumber, created.Number, "Create(%q) number", title)

		record, err := Parse(filepath.Join(dir, created.Filename))
		require.NoError(t, err, "Parse(%s)", created.Filename)

		assert.Equal(t, title, record.Title, "Parse(%s) title", created.Filename)
	}
}

func TestListIgnoresCopiesAndBackups(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	const name = "0001-real.md"

	for _, filename := range []string{name, name + ".bak", "copy-" + name, "README.md"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, filename), []byte("---\nnumber: 1\n---\n"), 0o600))
	}

	conf := &config.Config{Project: dir, Root: ".", AdrTemplate: "", IndexTemplate: ""}

	list, err := List(conf)
	require.NoError(t, err)

	require.Len(t, list, 1)

	require.NotNil(t, list[1])
	assert.Equal(t, name, list[1].Filename)
}
