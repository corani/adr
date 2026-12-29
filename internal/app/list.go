package app

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/adr"
)

const (
	SortByNumber = "number"
	SortByDate   = "date"
	SortByStatus = "status"
	SortByTitle  = "title"
)

// ListOptions controls filtering and ordering of the ADR list.
type ListOptions struct {
	Status string
	SortBy string
	Desc   bool
}

func List(conf *config.Config, format Format, options ListOptions) error {
	if err := validateListOptions(options); err != nil {
		return err
	}

	var entries []adrListEntry

	err := adr.ForEach(conf, func(entry *adr.Adr) error {
		entries = append(entries, adrListEntry{
			Number:   int(entry.Number),
			Title:    entry.Title,
			Status:   string(entry.Status),
			Date:     entry.Date,
			Filepath: entry.Filename,
		})

		return nil
	})
	if err != nil {
		return fmt.Errorf("%w: list: %w", ErrInternal, err)
	}

	entries = filterListEntries(entries, options.Status)
	sortListEntries(entries, options.SortBy, options.Desc)

	switch format {
	case FormatJSON:
		return listJSON(os.Stdout, entries)
	case FormatRaw, FormatMd:
		return renderMarkdownTable(os.Stdout, entries, format, "list")
	default:
		return fmt.Errorf("%w: list: unknown format %q: must be one of: md, raw, json", ErrInternal, format)
	}
}

func validateListOptions(options ListOptions) error {
	if options.Status != "" {
		valid := []string{
			string(adr.StatusProposed),
			string(adr.StatusAccepted),
			string(adr.StatusDeprecated),
			string(adr.StatusSuperseded),
		}
		if !slices.Contains(valid, options.Status) {
			return fmt.Errorf(
				"%w: list: invalid status %q: must be one of: %s",
				ErrInternal,
				options.Status,
				strings.Join(valid, ", "),
			)
		}
	}

	if options.SortBy != "" &&
		options.SortBy != SortByNumber &&
		options.SortBy != SortByDate &&
		options.SortBy != SortByStatus &&
		options.SortBy != SortByTitle {
		return fmt.Errorf(
			"%w: list: invalid sort %q: must be one of: %s, %s, %s, %s",
			ErrInternal,
			options.SortBy,
			SortByNumber,
			SortByDate,
			SortByStatus,
			SortByTitle,
		)
	}

	return nil
}

func filterListEntries(entries []adrListEntry, status string) []adrListEntry {
	if status == "" {
		return entries
	}

	filtered := make([]adrListEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.Status == status {
			filtered = append(filtered, entry)
		}
	}

	return filtered
}

func sortListEntries(entries []adrListEntry, sortBy string, desc bool) {
	slices.SortFunc(entries, func(left, right adrListEntry) int {
		var result int

		switch sortBy {
		case SortByDate:
			result = cmp.Compare(left.Date, right.Date)
		case SortByStatus:
			result = cmp.Compare(left.Status, right.Status)
		case SortByTitle:
			result = cmp.Compare(strings.ToLower(left.Title), strings.ToLower(right.Title))
		default:
			result = cmp.Compare(left.Number, right.Number)
		}

		if result == 0 {
			return cmp.Compare(left.Number, right.Number)
		}

		if desc {
			return -result
		}

		return result
	})
}

func listJSON(writer io.Writer, entries []adrListEntry) error {
	out, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("%w: list: %w", ErrInternal, err)
	}

	if _, err = fmt.Fprintln(writer, string(out)); err != nil {
		return fmt.Errorf("%w: list: %w", ErrInternal, err)
	}

	return nil
}
