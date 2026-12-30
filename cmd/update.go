package cmd

import (
	"log"
	"strconv"
	"strings"

	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/app"
	"github.com/spf13/cobra"
)

func NewUpdateCommand(conf *config.Config) *cobra.Command {
	var supersedes int

	//nolint:exhaustruct_v5
	cmd := &cobra.Command{
		Use:   "update <id> <status>",
		Short: "Update the ADR with number <id> to status <status>",
		Long: `Update the status of the ADR with the given number.

Valid statuses are: proposed, accepted, deprecated, superseded.
Use --supersedes to mark another ADR as superseded by this one and link both ADRs.

The index (README.md) is regenerated automatically after the update.`,
		Args: cobra.ExactArgs(2), //nolint:mnd
		Run: func(cmd *cobra.Command, args []string) {
			number, err := strconv.Atoi(args[0])
			if err != nil {
				log.Printf("invalid id %q: expected a number", args[0])

				return
			}

			if cmd.Flags().Changed("supersedes") && supersedes <= 0 {
				log.Printf("invalid superseded id %d: expected a positive number", supersedes)

				return
			}

			status := strings.ToLower(args[1])
			options := app.UpdateOptions{
				Supersedes: supersedes,
			}

			if err := app.Update(conf, number, status, options); err != nil {
				log.Printf("couldn't update adr %d: %v", number, err)
			}
		},
	}

	cmd.Flags().IntVarP(&supersedes, "supersedes", "s", 0, "number of the ADR superseded by this one")

	return cmd
}
