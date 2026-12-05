package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tylergeiger/loadout/internal/tap"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List taps and their packages",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		taps, err := tap.Installed()
		if err != nil {
			return err
		}
		if len(taps) == 0 {
			fmt.Println("no taps. run: loadout tap <owner/name>")
			return nil
		}
		for _, t := range taps {
			fmt.Printf("%s @ %s\n", t.Name, t.Ref)
			pkgs, err := t.Packages()
			if err != nil {
				fmt.Printf("  (%v)\n", err)
				continue
			}
			for _, p := range pkgs {
				fmt.Printf("  %s\n", p.Name)
			}
		}
		return nil
	},
}

func init() { rootCmd.AddCommand(listCmd) }
