package app

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestListJSON(t *testing.T) {
	t.Parallel()

	entries := []adrListEntry{
		{Number: 1, Title: "Use PostgreSQL", Status: testStatus, Date: testDate, Filepath: testFilename},
		{Number: 2, Title: "Use Redis", Status: "proposed", Date: testDateFeb, Filepath: "0002-use-redis.md"},
	}

	var buf bytes.Buffer

	if err := listJSON(&buf, entries); err != nil {
		t.Fatalf("listJSON: %v", err)
	}

	var got []adrListEntry

	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v\noutput: %s", err, buf.String())
	}

	if len(got) != len(entries) {
		t.Fatalf("len = %d, want %d", len(got), len(entries))
	}

	for i, want := range entries {
		if got[i] != want {
			t.Errorf("[%d] = %+v, want %+v", i, got[i], want)
		}
	}
}

func TestListMarkdownRaw(t *testing.T) {
	t.Parallel()

	entries := []adrListEntry{
		{Number: 1, Title: "Use PostgreSQL", Status: testStatus, Date: testDate, Filepath: testFilename},
	}

	var buf bytes.Buffer

	if err := renderMarkdownTable(&buf, entries, FormatRaw, "list"); err != nil {
		t.Fatalf("renderMarkdownTable: %v", err)
	}

	out := buf.String()

	const wantHeader = "| # | date | status | title |"

	if !strings.Contains(out, wantHeader) {
		t.Errorf("output missing header %q\ngot: %s", wantHeader, out)
	}

	const wantRow = "| 0001 | 2024-01-15 | accepted | Use PostgreSQL |"

	if !strings.Contains(out, wantRow) {
		t.Errorf("output missing row %q\ngot: %s", wantRow, out)
	}

	const wantHint = "adr show <id>"

	if !strings.Contains(out, wantHint) {
		t.Errorf("output missing hint %q\ngot: %s", wantHint, out)
	}
}

const (
	testDateFeb          = "2024-02-01"
	testDateMar          = "2024-03-01"
	testStatusProposed   = "proposed"
	testStatusDeprecated = "deprecated"
	testTitlePostgreSQL  = "Use PostgreSQL"
	testTitleRedis       = "Use Redis"
	testTitleKafka       = "Use Kafka"
	testFileRedis        = "0002-use-redis.md"
	testFileKafka        = "0003-use-kafka.md"
)

func TestFilterListEntries(t *testing.T) {
	t.Parallel()

	entries := []adrListEntry{
		{Number: 1, Title: testTitlePostgreSQL, Status: testStatus, Date: testDate, Filepath: testFilename},
		{Number: 2, Title: testTitleRedis, Status: testStatusProposed, Date: "2024-02-01", Filepath: testFileRedis},
		{Number: 3, Title: testTitleKafka, Status: testStatus, Date: testDateMar, Filepath: testFileKafka},
	}

	got := filterListEntries(entries, testStatus)

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}

	if got[0].Number != 1 || got[1].Number != 3 {
		t.Errorf("filtered numbers = %d, %d; want 1, 3", got[0].Number, got[1].Number)
	}

	if all := filterListEntries(entries, ""); len(all) != len(entries) {
		t.Errorf("len with empty status = %d, want %d", len(all), len(entries))
	}
}

func TestSortListEntries(t *testing.T) {
	t.Parallel()

	makeEntries := func() []adrListEntry {
		return []adrListEntry{
			{Number: 1, Title: testTitlePostgreSQL, Status: testStatus, Date: testDateMar, Filepath: testFilename},
			{Number: 2, Title: testTitleRedis, Status: testStatusProposed, Date: "2024-01-01", Filepath: testFileRedis},
			{Number: 3, Title: testTitleKafka, Status: testStatusDeprecated, Date: testDateFeb, Filepath: testFileKafka},
		}
	}

	tests := []struct {
		name   string
		sortBy string
		desc   bool
		want   []int
	}{
		{name: "number ascending", sortBy: SortByNumber, desc: false, want: []int{1, 2, 3}},
		{name: "number descending", sortBy: SortByNumber, desc: true, want: []int{3, 2, 1}},
		{name: "date ascending", sortBy: SortByDate, desc: false, want: []int{2, 3, 1}},
		{name: "date descending", sortBy: SortByDate, desc: true, want: []int{1, 3, 2}},
		{name: "status ascending", sortBy: SortByStatus, desc: false, want: []int{1, 3, 2}},
		{name: "title ascending", sortBy: SortByTitle, desc: false, want: []int{3, 1, 2}},
		{name: "title descending", sortBy: SortByTitle, desc: true, want: []int{2, 1, 3}},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			entries := makeEntries()
			sortListEntries(entries, testCase.sortBy, testCase.desc)

			for idx, want := range testCase.want {
				if entries[idx].Number != want {
					t.Errorf("[%d] = %d, want %d", idx, entries[idx].Number, want)
				}
			}
		})
	}
}

func TestValidateListOptions(t *testing.T) {
	t.Parallel()

	valid := ListOptions{
		Status: testStatus,
		SortBy: SortByDate,
		Desc:   false,
	}
	if err := validateListOptions(valid); err != nil {
		t.Errorf("valid options rejected: %v", err)
	}

	badStatus := ListOptions{
		Status: "unknown",
		SortBy: "",
		Desc:   false,
	}
	if err := validateListOptions(badStatus); err == nil {
		t.Error("invalid status accepted")
	}

	badSort := ListOptions{
		Status: "",
		SortBy: "unknown",
		Desc:   false,
	}
	if err := validateListOptions(badSort); err == nil {
		t.Error("invalid sort accepted")
	}
}
