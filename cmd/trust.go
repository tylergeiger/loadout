package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"github.com/tylergeiger/loadout/internal/tap"
)

var (
	allowHooks     bool
	allowWorkflows bool
	allowFiles     bool
	revokeTrust    bool
)

var trustCmd = &cobra.Command{
	Use:   "trust [owner]",
	Short: "Trust a tap owner (org or user); risky content types are opt-in flags",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		owners, err := tap.LoadTrust()
		if err != nil {
			return err
		}
		if len(args) == 0 {
			if len(owners) == 0 {
				fmt.Println("no trusted owners")
				return nil
			}
			var names []string
			for o := range owners {
				names = append(names, o)
			}
			sort.Strings(names)
			for _, o := range names {
				fmt.Printf("%s%s\n", o, trustNote(owners[o]))
			}
			return nil
		}
		owner := args[0]
		if revokeTrust {
			delete(owners, owner)
			if err := tap.SaveTrust(owners); err != nil {
				return err
			}
			fmt.Printf("revoked %s\n", owner)
			return nil
		}
		tr := tap.Trust{Hooks: allowHooks, Workflows: allowWorkflows, Files: allowFiles}
		owners[owner] = tr
		if err := tap.SaveTrust(owners); err != nil {
			return err
		}
		fmt.Printf("trusted %s%s\n", owner, trustNote(tr))
		return nil
	},
}

func trustNote(tr tap.Trust) string {
	var extra []string
	for kind, ok := range map[string]bool{"hooks": tr.Hooks, "workflows": tr.Workflows, "files": tr.Files} {
		if ok {
			extra = append(extra, kind)
		}
	}
	if len(extra) == 0 {
		return " (content only)"
	}
	sort.Strings(extra)
	return fmt.Sprintf(" (content + %v)", extra)
}

func init() {
	trustCmd.Flags().BoolVar(&allowHooks, "allow-hooks", false, "allow Copilot hooks (execute commands)")
	trustCmd.Flags().BoolVar(&allowWorkflows, "allow-workflows", false, "allow GitHub Actions workflows")
	trustCmd.Flags().BoolVar(&allowFiles, "allow-files", false, "allow arbitrary files at the repo root")
	trustCmd.Flags().BoolVar(&revokeTrust, "revoke", false, "remove this owner from the trust list")
	rootCmd.AddCommand(trustCmd)
}
