package cmd

import (
	"context"
	"log"
	"strings"

	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/app"
	"github.com/spf13/cobra"
)

func NewNewCommand(conf *config.Config) *cobra.Command {
	var supersedes int

	//nolint:exhaustruct_v5
	cmd := &cobra.Command{
		Use:     "new [title]",
		Aliases: []string{"add", "create"},
		Short:   "Create a new ADR with optional title",
		Long: `Create a new ADR with an auto-incremented number and optional title.

The title can be supplied as arguments or left empty to be filled in later.
Use --supersedes to mark an existing ADR as superseded and link both ADRs.
After creating the file, it is immediately opened in the default editor
(see $EDITOR).`,
		Run: func(cmd *cobra.Command, args []string) {
			if cmd.Flags().Changed("supersedes") && supersedes <= 0 {
				log.Printf("invalid superseded id %d: expected a positive number", supersedes)

				return
			}

			ctx := context.TODO()
			title := strings.Join(args, " ")
			options := app.CreateOptions{
				Supersedes: supersedes,
			}

			if err := app.Create(ctx, conf, title, options); err != nil {
				log.Printf("couldn't create adr: %v", err)
			}
		},
	}

	cmd.Flags().IntVarP(&supersedes, "supersedes", "s", 0, "number of the ADR superseded by this one")

	return cmd
}
