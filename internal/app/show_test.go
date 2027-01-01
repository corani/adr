package app

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/corani/adr/internal/adr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShowJSON(t *testing.T) {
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
		Body:     []byte("  We chose PostgreSQL.\n"),
	}

	var buf bytes.Buffer

	require.NoError(t, showJSON(&buf, entry))

	var got adrShowEntry

	require.NoError(t, json.Unmarshal(buf.Bytes(), &got), "output: %s", buf.String())

	assert.Equal(t, 1, got.Number)
	assert.Equal(t, testTitle, got.Title)
	assert.Equal(t, testStatus, got.Status)
	assert.Equal(t, "We chose PostgreSQL.", got.Body)
}

func TestShowMarkdownRaw(t *testing.T) {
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
		Body:     []byte("We chose PostgreSQL.\n"),
	}

	var buf bytes.Buffer

	require.NoError(t, showMarkdown(&buf, entry, FormatRaw))

	out := buf.String()

	assert.Contains(t, out, "| Status | "+testStatus+" |")
	assert.Contains(t, out, "We chose PostgreSQL.")
}

func TestShowIncludesLinkWhenSet(t *testing.T) {
	t.Parallel()

	const linkedNumber = 2

	entry := &adr.Adr{
		Filename: testFilename,
		Type:     "",
		Number:   1,
		Title:    testTitle,
		Status:   adr.StatusSuperseded,
		Date:     testDate,
		Link:     linkedNumber,
		Custom:   nil,
		Body:     []byte("Superseded.\n"),
	}

	var jsonBuf bytes.Buffer

	require.NoError(t, showJSON(&jsonBuf, entry))

	var got struct {
		Link int `json:"link"`
	}

	require.NoError(t, json.Unmarshal(jsonBuf.Bytes(), &got))

	assert.Equal(t, linkedNumber, got.Link)

	var mdBuf bytes.Buffer

	require.NoError(t, showMarkdown(&mdBuf, entry, FormatRaw))

	assert.Contains(t, mdBuf.String(), "| Link | 0002 |")
}
