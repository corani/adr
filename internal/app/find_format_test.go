package app

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/corani/adr/internal/adr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindJSON(t *testing.T) {
	t.Parallel()

	entries := []adrListEntry{
		{Number: 3, Title: "Use Kafka", Status: "deprecated", Date: "2024-03-01", Filepath: "0003-use-kafka.md"},
	}

	var buf bytes.Buffer

	require.NoError(t, findJSON(&buf, entries))

	var got []adrListEntry

	require.NoError(t, json.Unmarshal(buf.Bytes(), &got), "output: %s", buf.String())

	assert.Equal(t, entries, got)
}

func TestFindMarkdownRaw(t *testing.T) {
	t.Parallel()

	entries := []adrListEntry{
		{Number: 3, Title: "Use Kafka", Status: "deprecated", Date: "2024-03-01", Filepath: "0003-use-kafka.md"},
	}

	var buf bytes.Buffer

	require.NoError(t, renderMarkdownTable(&buf, entries, FormatRaw, "find"))

	out := buf.String()

	const wantRow = "| 0003 | 2024-03-01 | deprecated | Use Kafka |"

	assert.Contains(t, out, wantRow)

	const wantHint = "adr show <id>"

	assert.Contains(t, out, wantHint)
}

func TestMatchesFormat(t *testing.T) {
	t.Parallel()

	entry := &adr.Adr{
		Filename: testFilename,
		Type:     "",
		Number:   1,
		Title:    testTitle,
		Status:   adr.StatusAccepted,
		Date:     testDate,
		Link:     0,
		Custom:   nil,
		Body:     []byte("We chose PostgreSQL because it supports JSONB."),
	}

	re := buildQuery("postgres")

	assert.True(t, matches(re, entry, false), "expected title match")
}
