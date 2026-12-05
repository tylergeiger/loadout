package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tylergeiger/loadout/internal/tap"
	"github.com/tylergeiger/loadout/internal/ui"
)

var initCmd = &cobra.Command{
	Use:   "init [tap]",
	Short: "Pick a tap and package interactively, then install",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		taps, err := tap.Installed()
		if err != nil {
			return err
		}
		if len(taps) == 0 {
			return errors.New("no taps installed; run: loadout tap <owner/name>")
		}
		var t *tap.Tap
		switch {
		case len(args) == 1:
			for _, c := range taps {
				if c.Name == args[0] {
					t = c
				}
			}
			if t == nil {
				return fmt.Errorf("tap %q not installed", args[0])
			}
		case len(taps) == 1:
			t = taps[0]
		default:
			names := make([]string, len(taps))
			for i, c := range taps {
				names[i] = c.Name
			}
			name, err := ui.Pick("Tap", names)
			if err != nil {
				return err
			}
			for _, c := range taps {
				if c.Name == name {
					t = c
				}
			}
		}
		pkgs, err := t.Packages()
		if err != nil {
			return err
		}
		if len(pkgs) == 0 {
			return fmt.Errorf("tap %s has no packages", t.Name)
		}
		names := make([]string, len(pkgs))
		for i, p := range pkgs {
			names[i] = p.Name
		}
		name, err := ui.Pick("Package", names)
		if err != nil {
			return err
		}
		for _, p := range pkgs {
			if p.Name == name {
				return runInstall(t, p)
			}
		}
		return nil
	},
}

func init() { rootCmd.AddCommand(initCmd) }
