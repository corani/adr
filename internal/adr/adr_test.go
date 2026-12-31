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
		if err != nil {
			t.Fatalf("Create(%q): %v", title, err)
		}

		wantNumber := Number(idx + 1)
		if created.Number != wantNumber {
			t.Errorf("Create(%q) number = %d, want %d", title, created.Number, wantNumber)
		}

		record, err := Parse(filepath.Join(dir, created.Filename))
		if err != nil {
			t.Fatalf("Parse(%s): %v", created.Filename, err)
		}

		if record.Title != title {
			t.Errorf("Parse(%s) title = %q, want %q", created.Filename, record.Title, title)
		}
	}
}

func TestListIgnoresCopiesAndBackups(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	const name = "0001-real.md"

	for _, filename := range []string{name, name + ".bak", "copy-" + name, "README.md"} {
		if err := os.WriteFile(filepath.Join(dir, filename), []byte("---\nnumber: 1\n---\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	conf := &config.Config{Project: dir, Root: ".", AdrTemplate: "", IndexTemplate: ""}

	list, err := List(conf)
	if err != nil {
		t.Fatal(err)
	}

	if len(list) != 1 {
		t.Fatalf("len(list) = %d, want 1", len(list))
	}

	if list[1] == nil || list[1].Filename != name {
		t.Errorf("expected %s, got %+v", name, list[1])
	}
}
