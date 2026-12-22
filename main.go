/*
Copyright © 2021 Daniel Bos <corani@gmail.com>

SPDX-License-Identifier: LicenseRef-MITNC-1.0
See LICENSE for the full license text.
*/

package main

import (
	"log"
	"os"

	"github.com/corani/adr/cmd"
	"github.com/corani/adr/internal/config"
	"github.com/spf13/cobra"
)

func newRootCommand() *cobra.Command {
	conf, err := config.ReadConfig()
	if err != nil && !os.IsNotExist(err) {
		log.Fatalf("couldn't read config: %v", err)
	}

	//nolint:exhaustruct_v5
	root := &cobra.Command{
		Use:   os.Args[0],
		Short: "A command line tool to maintain Architecture Decision Records",
		PersistentPreRunE: func(c *cobra.Command, _ []string) error {
			switch c.Name() {
			case "init", "version", "help", "completion":
				return nil
			}

			if conf == nil {
				log.Fatal("no ADR configuration found, run 'adr init' first")
			}

			return nil
		},
	}

	root.AddCommand(cmd.AdrCommands(conf)...)

	return root
}

func main() {
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
