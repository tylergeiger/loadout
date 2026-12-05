package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tylergeiger/loadout/internal/install"
	"github.com/tylergeiger/loadout/internal/tap"
	"github.com/tylergeiger/loadout/internal/ui"
)

var addYes bool

var addCmd = &cobra.Command{
	Use:   "add <package>",
	Short: "Install a package into the current repo",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		t, pkg, err := findPackage(args[0])
		if err != nil {
			return err
		}
		return runInstall(t, pkg)
	},
}

func init() {
	addCmd.Flags().BoolVarP(&addYes, "yes", "y", false, "skip confirmation")
	rootCmd.AddCommand(addCmd)
}

func findPackage(arg string) (*tap.Tap, tap.Package, error) {
	var none tap.Package
	taps, err := tap.Installed()
	if err != nil {
		return nil, none, err
	}
	if len(taps) == 0 {
		return nil, none, errors.New("no taps installed; run: loadout tap <owner/name>")
	}
	if strings.Count(arg, "/") == 2 {
		i := strings.LastIndex(arg, "/")
		tapName, pkgName := arg[:i], arg[i+1:]
		for _, t := range taps {
			if t.Name != tapName {
				continue
			}
			pkgs, err := t.Packages()
			if err != nil {
				return nil, none, err
			}
			for _, p := range pkgs {
				if p.Name == pkgName {
					return t, p, nil
				}
			}
			return nil, none, fmt.Errorf("no package %q in tap %s", pkgName, tapName)
		}
		return nil, none, fmt.Errorf("tap %q not installed", tapName)
	}
	type match struct {
		t *tap.Tap
		p tap.Package
	}
	var found []match
	for _, t := range taps {
		pkgs, err := t.Packages()
		if err != nil {
			continue
		}
		for _, p := range pkgs {
			if p.Name == arg {
				found = append(found, match{t, p})
			}
		}
	}
	switch len(found) {
	case 0:
		return nil, none, fmt.Errorf("package %q not found in any tap", arg)
	case 1:
		return found[0].t, found[0].p, nil
	default:
		var ids []string
		for _, m := range found {
			ids = append(ids, m.p.ID())
		}
		return nil, none, fmt.Errorf("%q is ambiguous: %s", arg, strings.Join(ids, ", "))
	}
}

func runInstall(t *tap.Tap, pkg tap.Package) error {
	items, err := tap.Convention{}.Items(pkg)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return fmt.Errorf("package %s has nothing to install", pkg.ID())
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	plan, err := install.Build(pkg, t.Commit, items, root)
	if err != nil {
		return err
	}
	short := plan.Commit
	if len(short) > 7 {
		short = short[:7]
	}
	fmt.Printf("install plan: %s @ %s\n", pkg.ID(), short)
	todo := 0
	for _, s := range plan.Steps {
		fmt.Printf("  %-9s %s\n", s.Action, s.Item.Dest)
		if s.Action != install.Skip {
			todo++
		}
	}
	if todo == 0 {
		fmt.Println("nothing to do")
		return install.Record(root, t, plan)
	}
	if !addYes {
		ok, err := ui.Confirm(fmt.Sprintf("Write %d files?", todo))
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println("aborted")
			return nil
		}
	}
	n, err := install.Apply(plan, root)
	if err != nil {
		return err
	}
	if err := install.Record(root, t, plan); err != nil {
		return err
	}
	fmt.Printf("installed %s (%d files)\n", pkg.ID(), n)
	return nil
}
