package cmd

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tylergeiger/loadout/internal/install"
	"github.com/tylergeiger/loadout/internal/tap"
)

var updateCmd = &cobra.Command{
	Use:     "update",
	Aliases: []string{"sync"},
	Short:   "Refresh taps and re-plan every installed package, merging upstream changes",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := os.Getwd()
		if err != nil {
			return err
		}
		st, err := install.LoadState(root)
		if err != nil {
			return err
		}
		if len(st.Packages) == 0 {
			return errors.New("nothing installed here (no .github/loadout-state.json)")
		}
		taps := map[string]*tap.Tap{}
		for name, ts := range st.Taps {
			t, err := tap.Add(ts.URL)
			if err != nil {
				return err
			}
			taps[name] = t
			fmt.Printf("tap %s @ %s\n", t.Name, t.Ref)
		}
		var ids []string
		for id := range st.Packages {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			i := strings.LastIndex(id, "/")
			t := taps[id[:i]]
			if t == nil {
				fmt.Printf("skipping %s: tap not in state\n", id)
				continue
			}
			pkg, err := t.Package(id[i+1:])
			if err != nil {
				return err
			}
			if err := runInstall(t, pkg); err != nil {
				return err
			}
		}
		return nil
	},
}

func init() {
	updateCmd.Flags().BoolVarP(&addYes, "yes", "y", false, "skip confirmation")
	rootCmd.AddCommand(updateCmd)
}
