package app

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListJSON(t *testing.T) {
	t.Parallel()

	entries := []adrListEntry{
		{Number: 1, Title: "Use PostgreSQL", Status: testStatus, Date: testDate, Filepath: testFilename},
		{Number: 2, Title: "Use Redis", Status: "proposed", Date: testDateFeb, Filepath: "0002-use-redis.md"},
	}

	var buf bytes.Buffer

	require.NoError(t, listJSON(&buf, entries))

	var got []adrListEntry

	require.NoError(t, json.Unmarshal(buf.Bytes(), &got), "output: %s", buf.String())

	require.Len(t, got, len(entries))

	for i, want := range entries {
		assert.Equal(t, want, got[i], "index %d", i)
	}
}

func TestListMarkdownRaw(t *testing.T) {
	t.Parallel()

	entries := []adrListEntry{
		{Number: 1, Title: "Use PostgreSQL", Status: testStatus, Date: testDate, Filepath: testFilename},
	}

	var buf bytes.Buffer

	require.NoError(t, renderMarkdownTable(&buf, entries, FormatRaw, "list"))

	out := buf.String()

	const wantHeader = "| # | date | status | title |"

	assert.Contains(t, out, wantHeader)

	const wantRow = "| 0001 | 2024-01-15 | accepted | Use PostgreSQL |"

	assert.Contains(t, out, wantRow)

	const wantHint = "adr show <id>"

	assert.Contains(t, out, wantHint)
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

	require.Len(t, got, 2)

	assert.Equal(t, 1, got[0].Number)
	assert.Equal(t, 3, got[1].Number)

	assert.Len(t, filterListEntries(entries, ""), len(entries))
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
		sortBy SortBy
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

			require.Len(t, entries, len(testCase.want))

			for idx, want := range testCase.want {
				assert.Equal(t, want, entries[idx].Number, "index %d", idx)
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
	require.NoError(t, validateListOptions(valid))

	badStatus := ListOptions{
		Status: "unknown",
		SortBy: "",
		Desc:   false,
	}
	require.Error(t, validateListOptions(badStatus), "invalid status accepted")

	badSort := ListOptions{
		Status: "",
		SortBy: "unknown",
		Desc:   false,
	}
	require.Error(t, validateListOptions(badSort), "invalid sort accepted")
}
