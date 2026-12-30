package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/corani/adr/internal/adr"
)

func sampleLinkTestADRs() adr.Adrs {
	return adr.Adrs{
		1: &adr.Adr{
			Filename: "0001-use-mysql.md",
			Type:     "adr",
			Number:   1,
			Title:    "Use MySQL",
			Date:     "2026-01-01",
			Status:   adr.StatusAccepted,
			Link:     0,
			Custom:   nil,
			Body:     nil,
		},
		2: &adr.Adr{
			Filename: "0002-use-postgresql.md",
			Type:     "adr",
			Number:   2,
			Title:    testTitlePostgreSQL,
			Date:     "2026-01-02",
			Status:   adr.StatusProposed,
			Link:     0,
			Custom:   nil,
			Body:     nil,
		},
	}
}

type linkTestCase struct {
	name  string
	self  adr.Number
	input string
	want  string
}

func linkMentionTestCases() []linkTestCase {
	return []linkTestCase{
		{
			name:  "links single mention in body",
			self:  2,
			input: "See ADR-0001 for background.\n",
			want:  "See [ADR-0001](0001-use-mysql.md) for background.\n",
		},
		{
			name:  "links mention with punctuation and parentheses",
			self:  2,
			input: "We replace (ADR-0001) and follow ADR-0001.\n",
			want:  "We replace ([ADR-0001](0001-use-mysql.md)) and follow [ADR-0001](0001-use-mysql.md).\n",
		},
		{
			name:  "does not link self reference",
			self:  2,
			input: "# ADR-0002. Use PostgreSQL\n\nSupersedes ADR-0001.\n",
			want:  "# ADR-0002. Use PostgreSQL\n\nSupersedes [ADR-0001](0001-use-mysql.md).\n",
		},
		{
			name:  "ignores unknown ADR numbers",
			self:  2,
			input: "Compare ADR-0001 with ADR-0099.\n",
			want:  "Compare [ADR-0001](0001-use-mysql.md) with ADR-0099.\n",
		},
		{
			name:  "idempotent on existing markdown links",
			self:  2,
			input: "See [ADR-0001](0001-use-mysql.md) and [details about ADR-0001](0001-use-mysql.md).\n",
			want:  "See [ADR-0001](0001-use-mysql.md) and [details about ADR-0001](0001-use-mysql.md).\n",
		},
		{
			name:  "skips inline code and fenced code blocks",
			self:  2,
			input: "Use `ADR-0001` as text.\n\n```markdown\nADR-0001\n```\n\n~~~text\nADR-0001\n~~~\n\nBack to ADR-0001.\n",
			want: "Use `ADR-0001` as text.\n\n```markdown\nADR-0001\n```\n\n~~~text\nADR-0001\n~~~\n\n" +
				"Back to [ADR-0001](0001-use-mysql.md).\n",
		},
		{
			name:  "skips URLs and filenames",
			self:  2,
			input: "See https://example.com/ADR-0001 and ADR-0001.md and my-ADR-0001.\n",
			want:  "See https://example.com/ADR-0001 and ADR-0001.md and my-ADR-0001.\n",
		},
	}
}

func TestLinkADRMentions(t *testing.T) {
	t.Parallel()

	adrs := sampleLinkTestADRs()

	for _, testCase := range linkMentionTestCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := linkADRMentions(testCase.input, adrs, testCase.self)
			if got != testCase.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, testCase.want)
			}
		})
	}
}

func readADRFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}

	return string(data)
}

func TestLinkADRReferencesEndToEnd(t *testing.T) {
	t.Parallel()

	conf := setupTestADRRepo(t)
	ctx := context.Background()

	if err := Create(ctx, conf, "Use MySQL", CreateOptions{Supersedes: 0}); err != nil {
		t.Fatalf("Create ADR 1: %v", err)
	}

	if err := Create(ctx, conf, testTitlePostgreSQL, CreateOptions{Supersedes: 0}); err != nil {
		t.Fatalf("Create ADR 2: %v", err)
	}

	const secondID = 2

	second, err := adr.ByID(conf, secondID)
	if err != nil {
		t.Fatalf("ByID(2): %v", err)
	}

	secondPath := filepath.Join(conf.Project, conf.Root, second.Filename)
	raw := readADRFile(t, secondPath)
	edited := strings.Replace(raw, "# Context\n", "# Context\n\nPreviously decided in ADR-0001.\n", 1)

	if err := os.WriteFile(secondPath, []byte(edited), defaultFileMode); err != nil { // #nosec G304,G703
		t.Fatalf("WriteFile: %v", err)
	}

	if err := linkADRReferences(conf, secondID); err != nil {
		t.Fatalf("linkADRReferences: %v", err)
	}

	updated := readADRFile(t, secondPath)
	if !strings.Contains(updated, "Previously decided in [ADR-0001](0001-use-mysql.md).") {
		t.Errorf("expected hyperlink in updated ADR:\n%s", updated)
	}

	if !strings.Contains(updated, "# ADR-0002. Use PostgreSQL") {
		t.Errorf("expected self heading to remain unlinked:\n%s", updated)
	}

	if err := linkADRReferences(conf, secondID); err != nil {
		t.Fatalf("second linkADRReferences: %v", err)
	}

	if secondPass := readADRFile(t, secondPath); secondPass != updated {
		t.Errorf("expected second pass to be idempotent:\ngot:\n%s\nwant:\n%s", secondPass, updated)
	}
}
