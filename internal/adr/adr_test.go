package adr

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/adrg/frontmatter"
	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/template"
)

func readFrontmatter(t *testing.T, data []byte) (map[string]any, []byte) {
	t.Helper()

	var fields map[string]any

	body, err := frontmatter.Parse(bytes.NewReader(data), &fields)
	if err != nil {
		t.Fatal(err)
	}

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

	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	record, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}

	record.Status = StatusAccepted

	conf := &config.Config{Project: dir, Root: ".", AdrTemplate: "", IndexTemplate: ""}
	if err := Update(conf, record); err != nil {
		t.Fatal(err)
	}

	updated, err := os.ReadFile(path) // #nosec G304 -- fixed filename in t.TempDir()
	if err != nil {
		t.Fatal(err)
	}

	want, wantBody := readFrontmatter(t, []byte(contents))
	want["status"] = string(StatusAccepted)
	got, gotBody := readFrontmatter(t, updated)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("frontmatter = %#v, want %#v", got, want)
	}

	if !bytes.Equal(gotBody, wantBody) {
		t.Errorf("body = %q, want %q", gotBody, wantBody)
	}
}

func TestCreateWithYAMLSpecialCharacters(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	conf := &config.Config{Project: dir, Root: ".", AdrTemplate: "adr.md", IndexTemplate: ""}

	if err := template.Write("adr.md", filepath.Join(dir, conf.AdrTemplate)); err != nil {
		t.Fatal(err)
	}

	const title = `Auth: use "OAuth2" #1`

	first, err := Create(conf, title, 0)
	if err != nil {
		t.Fatal(err)
	}

	record, err := Parse(filepath.Join(dir, first.Filename))
	if err != nil {
		t.Fatal(err)
	}

	if record.Title != title {
		t.Errorf("title = %q, want %q", record.Title, title)
	}

	second, err := Create(conf, "Next decision", 0)
	if err != nil {
		t.Fatal(err)
	}

	if second.Number != first.Number+1 {
		t.Errorf("number = %d, want %d", second.Number, first.Number+1)
	}
}

func TestListIgnoresCopiesAndBackups(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	const name = "0001-real.md"

	for _, filename := range []string{name, name + ".bak", "copy-" + name} {
		if err := os.WriteFile(filepath.Join(dir, filename), []byte("---\nnumber: 1\n---\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	conf := &config.Config{Project: dir, Root: ".", AdrTemplate: "", IndexTemplate: ""}

	list, err := List(conf)
	if err != nil {
		t.Fatal(err)
	}

	if list[1] == nil || list[1].Filename != name {
		t.Errorf("expected %s, got %+v", name, list[1])
	}
}
