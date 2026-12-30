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

type Status = adr.Status

type SortBy string

const (
	SortByNumber SortBy = "number"
	SortByDate   SortBy = "date"
	SortByStatus SortBy = "status"
	SortByTitle  SortBy = "title"
)

func (s SortBy) Valid() []string {
	return []string{
		string(SortByNumber),
		string(SortByDate),
		string(SortByStatus),
		string(SortByTitle),
	}
}

func (s SortBy) IsValid() bool {
	return slices.Contains(s.Valid(), string(s))
}

// ListOptions controls filtering and ordering of the ADR list.
type ListOptions struct {
	Status Status
	SortBy SortBy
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
		if !options.Status.IsValid() {
			return fmt.Errorf(
				"%w: list: invalid status %q: must be one of: %s",
				ErrInternal,
				options.Status,
				strings.Join(options.Status.Valid(), ", "),
			)
		}
	}

	if options.SortBy != "" {
		if !options.SortBy.IsValid() {
			return fmt.Errorf(
				"%w: list: invalid sort %q: must be one of: %s",
				ErrInternal,
				options.SortBy,
				strings.Join(options.SortBy.Valid(), ", "),
			)
		}
	}

	return nil
}

func filterListEntries(entries []adrListEntry, status Status) []adrListEntry {
	if status == "" {
		return entries
	}

	filtered := make([]adrListEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.Status == string(status) {
			filtered = append(filtered, entry)
		}
	}

	return filtered
}

func sortListEntries(entries []adrListEntry, sortBy SortBy, desc bool) {
	slices.SortFunc(entries, func(left, right adrListEntry) int {
		var result int

		switch sortBy {
		case SortByDate:
			result = cmp.Compare(left.Date, right.Date)
		case SortByStatus:
			result = cmp.Compare(left.Status, right.Status)
		case SortByTitle:
			result = cmp.Compare(strings.ToLower(left.Title), strings.ToLower(right.Title))
		case SortByNumber:
			fallthrough
		default:
			result = cmp.Compare(left.Number, right.Number)
		}

		// NOTE: adr number is always unique, so when we sort by number (the default)
		// `result` will never be zero here.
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
