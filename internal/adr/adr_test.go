package adr

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/adrg/frontmatter"
	"github.com/corani/adr/config"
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
