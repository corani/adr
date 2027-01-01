package app

import (
	"testing"

	"github.com/corani/adr/internal/adr"
	"github.com/stretchr/testify/assert"
)

func TestBuildQuery(t *testing.T) {
	t.Parallel()

	const fooBar = "foo bar"

	const fooDotBar = "foo.bar"

	tests := []struct {
		query string
		input string
		want  bool
	}{
		{"foo", fooBar, true},
		{"foo", "bar baz", false},
		{fooBar, "foo baz bar", true},
		{fooBar, "bar foo", false},
		{fooBar, "foobar", true},
		{fooDotBar, fooDotBar, true},
		{fooDotBar, "fooXbar", false},
	}

	for _, test := range tests {
		t.Run(test.query+"/"+test.input, func(t *testing.T) {
			t.Parallel()

			re := buildQuery(test.query)

			assert.Equal(t, test.want, re.MatchString(test.input), "buildQuery(%q).MatchString(%q)", test.query, test.input)
		})
	}
}

func TestMatches(t *testing.T) {
	t.Parallel()

	entry := &adr.Adr{
		Filename: testFilename,
		Type:     "",
		Number:   1,
		Title:    testTitle,
		Status:   adr.StatusAccepted,
		Date:     testDate,
		Link:     0,
		Custom:   map[string]any{"owner": "payments", "tags": []string{"database", "backend"}},
		Body:     []byte("We chose PostgreSQL because it supports JSONB."),
	}

	tests := []struct {
		name     string
		query    string
		fullText bool
		want     bool
	}{
		{"title match", "postgres storage", false, true},
		{"title case-insensitive", "POSTGRES", false, true},
		{"title no match", "mysql", false, false},
		{"body not searched without flag", "jsonb", false, false},
		{"body searched with flag", "jsonb", true, true},
		{"status searched with flag", testStatus, true, true},
		{"date searched with flag", "2024-01", true, true},
		{"custom field ignored without flag", "payments", false, false},
		{"custom field searched with flag", "owner payments", true, true},
		{"custom list searched with flag", "tags backend", true, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			re := buildQuery(test.query)

			assert.Equal(t, test.want, matches(re, entry, test.fullText), "matches(%q, fullText=%v)", test.query, test.fullText)
		})
	}
}
