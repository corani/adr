package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/adr"
)

var ErrInvalidSuperseded = errors.New("invalid superseded ADR")

// CreateOptions controls optional behavior when creating a new ADR.
type CreateOptions struct {
	Supersedes int
}

func Create(ctx context.Context, conf *config.Config, title string, options CreateOptions) error {
	if options.Supersedes < 0 {
		return fmt.Errorf("%w: %d: must be a positive ADR number", ErrInvalidSuperseded, options.Supersedes)
	}

	var superseded *adr.Adr

	if options.Supersedes > 0 {
		var err error

		superseded, err = adr.ByID(conf, adr.Number(options.Supersedes))
		if err != nil {
			return fmt.Errorf("%w: create: superseded ADR %d: %w", ErrInternal, options.Supersedes, err)
		}
	}

	created, err := adr.Create(conf, title, adr.Number(options.Supersedes))
	if err != nil {
		return fmt.Errorf("%w: create: %w", ErrInternal, err)
	}

	if superseded != nil {
		superseded.Status = adr.StatusSuperseded
		superseded.Link = created.Number

		if err := adr.Update(conf, superseded); err != nil {
			return fmt.Errorf("%w: create: %w", ErrInternal, err)
		}
	}

	if err := adr.Index(conf); err != nil {
		return fmt.Errorf("%w: create: %w", ErrInternal, err)
	}

	return Edit(ctx, conf, int(created.Number))
}
