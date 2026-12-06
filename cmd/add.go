package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/term"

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

func promptToSkill(it tap.Item) (tap.Item, error) {
	b, err := os.ReadFile(it.Source)
	if err != nil {
		return it, err
	}
	name := strings.TrimSuffix(filepath.Base(it.Source), ".prompt.md")
	out := tap.Item{
		Source:  it.Source,
		Dest:    ".github/skills/" + name + "/SKILL.md",
		Content: convertPrompt(name, b),
	}
	if it.Base != nil {
		out.Base = convertPrompt(name, it.Base)
	}
	return out, nil
}

func convertPrompt(name string, b []byte) []byte {
	body, desc := string(b), ""
	if strings.HasPrefix(body, "---\n") {
		if i := strings.Index(body[4:], "\n---\n"); i >= 0 {
			for _, line := range strings.Split(body[4:4+i], "\n") {
				if v, ok := strings.CutPrefix(line, "description:"); ok {
					desc = strings.TrimSpace(v)
				}
			}
			body = strings.TrimLeft(body[4+i+5:], "\n")
		}
	}
	return []byte("---\nname: " + name + "\ndescription: " + desc + "\n---\n\n" + body)
}

func fillBases(t *tap.Tap, st *install.State, pkgID string, items []tap.Item) {
	ps, ok := st.Packages[pkgID]
	if !ok || ps.Commit == "" {
		return
	}
	for i, it := range items {
		rel, err := filepath.Rel(t.Dir, it.Source)
		if err != nil {
			continue
		}
		if b, err := t.Show(ps.Commit, filepath.ToSlash(rel)); err == nil {
			items[i].Base = b
		}
	}
}

func runInstall(t *tap.Tap, pkg tap.Package) error {
	pkgs, err := t.Expand(pkg)
	if err != nil {
		return err
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	st, err := install.LoadState(root)
	if err != nil {
		return err
	}
	owner := tap.Owner(t.Name)
	trust, trusted := tap.Allowed(owner)
	if !trusted {
		return fmt.Errorf("tap owner %q is not trusted\nrun: loadout trust %s", owner, owner)
	}
	type resolved struct {
		p     tap.Package
		items []tap.Item
	}
	var all []resolved
	prompts := 0
	for _, p := range pkgs {
		items, err := tap.Convention{}.Items(p)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			continue
		}
		fillBases(t, st, p.ID(), items)
		for _, it := range items {
			if !trust.Allows(it.Kind) {
				return fmt.Errorf("package %s contains %s items, which owner %q is not trusted for\nrun: loadout trust %s --allow-%s", p.ID(), it.Kind, owner, owner, it.Kind)
			}
			if strings.HasPrefix(it.Dest, ".github/prompts/") {
				prompts++
			}
		}
		all = append(all, resolved{p, items})
	}
	if prompts > 0 && !addYes {
		asSkills, err := ui.Confirm(fmt.Sprintf("Install %d prompts as skills instead?", prompts))
		if err != nil {
			return err
		}
		if asSkills {
			for _, r := range all {
				for i, it := range r.items {
					if strings.HasPrefix(it.Dest, ".github/prompts/") {
						if r.items[i], err = promptToSkill(it); err != nil {
							return err
						}
					}
				}
			}
		}
	}
	var plans []*install.Plan
	todo := 0
	for _, r := range all {
		plan, err := install.Build(r.p, t.Commit, r.items, root)
		if err != nil {
			return err
		}
		plans = append(plans, plan)
	}
	if len(plans) == 0 {
		return fmt.Errorf("package %s has nothing to install", pkg.ID())
	}
	short := t.Commit
	if len(short) > 7 {
		short = short[:7]
	}
	var changes []install.Step
	for _, plan := range plans {
		fmt.Printf("install plan: %s @ %s\n", plan.Package.ID(), short)
		for _, s := range plan.Steps {
			note := ""
			if s.Conflicts > 0 {
				note = fmt.Sprintf("  (%d conflicts)", s.Conflicts)
			}
			fmt.Printf("  %-9s %s%s\n", s.Action, s.Item.Dest, note)
			if s.Action != install.Skip {
				todo++
				changes = append(changes, s)
			}
		}
	}
	record := func() error {
		for _, plan := range plans {
			if err := install.Record(root, t, plan); err != nil {
				return err
			}
		}
		return nil
	}
	if todo == 0 {
		fmt.Println("nothing to do")
		return record()
	}
	if !addYes {
		apply := fmt.Sprintf("apply (%d files)", todo)
		for {
			opts := []string{apply}
			for _, s := range changes {
				opts = append(opts, "diff: "+s.Item.Dest)
			}
			opts = append(opts, "abort")
			pick, err := ui.Pick("Review plan", opts)
			if err != nil {
				return err
			}
			if pick == apply {
				break
			}
			if pick == "abort" {
				fmt.Println("aborted")
				return nil
			}
			for _, s := range changes {
				if "diff: "+s.Item.Dest == pick {
					if err := showDiff(root, s); err != nil {
						return err
					}
					break
				}
			}
		}
	}
	n := 0
	for _, plan := range plans {
		written, err := install.Apply(plan, root)
		if err != nil {
			return err
		}
		n += written
	}
	if err := record(); err != nil {
		return err
	}
	fmt.Printf("installed %s (%d files)\n", pkg.ID(), n)
	for _, s := range changes {
		if s.Conflicts > 0 {
			fmt.Printf("conflict: %s (resolve the <<<<<<< markers)\n", s.Item.Dest)
		}
	}
	return nil
}

func showDiff(root string, s install.Step) error {
	dir, err := os.MkdirTemp("", "loadout-diff-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cur, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(s.Item.Dest)))
	for name, b := range map[string][]byte{"local": cur, "tap": s.Out} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			return err
		}
	}
	color := "never"
	if term.IsTerminal(int(os.Stdout.Fd())) {
		color = "always"
	}
	c := exec.Command("git", "-c", "core.pager=cat", "diff", "--no-index", "--color="+color, "local", "tap")
	c.Dir = dir
	out, _ := c.CombinedOutput() // exit 1 just means the files differ
	fmt.Printf("\n%s %s\n%s\n", s.Action, s.Item.Dest, out)
	return nil
}
