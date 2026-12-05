package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tylergeiger/loadout/internal/tap"
)

var tapCmd = &cobra.Command{
	Use:   "tap <owner/name|url>",
	Short: "Clone a tap into the local cache",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		t, err := tap.Add(args[0])
		if err != nil {
			return err
		}
		pkgs, err := t.Packages()
		if err != nil {
			return err
		}
		fmt.Printf("tapped %s @ %s (%d packages)\n", t.Name, t.Ref, len(pkgs))
		return nil
	},
}

func init() { rootCmd.AddCommand(tapCmd) }
