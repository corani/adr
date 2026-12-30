package app

import (
	"errors"
	"fmt"

	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/adr"
)

var (
	ErrInvalidStatus = errors.New("invalid status")
	ErrSelfSupersede = errors.New("cannot supersede itself")
)

// UpdateOptions controls optional behavior when updating an ADR.
type UpdateOptions struct {
	Supersedes int
}

func validateUpdate(number int, status string, options UpdateOptions) error {
	switch adr.Status(status) {
	case adr.StatusProposed, adr.StatusAccepted,
		adr.StatusDeprecated, adr.StatusSuperseded:
		// okay
	default:
		return fmt.Errorf("%w: %q: must be one of: proposed, accepted, deprecated, superseded", ErrInvalidStatus, status)
	}

	if options.Supersedes < 0 {
		return fmt.Errorf("%w: %d: must be a positive ADR number", ErrInvalidSuperseded, options.Supersedes)
	}

	if options.Supersedes > 0 && options.Supersedes == number {
		return fmt.Errorf("%w: ADR %d", ErrSelfSupersede, number)
	}

	return nil
}

func Update(conf *config.Config, number int, status string, options UpdateOptions) error {
	if err := validateUpdate(number, status, options); err != nil {
		return err
	}

	found, err := adr.ByID(conf, adr.Number(number))
	if err != nil {
		return fmt.Errorf("%w: update: %w", ErrInternal, err)
	}

	if options.Supersedes > 0 {
		superseded, err := adr.ByID(conf, adr.Number(options.Supersedes))
		if err != nil {
			return fmt.Errorf("%w: update: superseded ADR %d: %w", ErrInternal, options.Supersedes, err)
		}

		found.Link = superseded.Number
		superseded.Status = adr.StatusSuperseded
		superseded.Link = found.Number

		if err := adr.Update(conf, superseded); err != nil {
			return fmt.Errorf("%w: update: %w", ErrInternal, err)
		}
	}

	found.Status = adr.Status(status)

	if err := adr.Update(conf, found); err != nil {
		return fmt.Errorf("%w: update: %w", ErrInternal, err)
	}

	if err := adr.Index(conf); err != nil {
		return fmt.Errorf("%w: update: %w", ErrInternal, err)
	}

	return nil
}
