package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tylergeiger/loadout/internal/tap"
)

func TestPromptToSkill(t *testing.T) {
	src := filepath.Join(t.TempDir(), "go-tests.prompt.md")
	os.WriteFile(src, []byte("---\ndescription: Write Go tests.\n---\n\nDo the thing.\n"), 0o644)

	got, err := promptToSkill(tap.Item{Source: src, Dest: ".github/prompts/go-tests.prompt.md"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Dest != ".github/skills/go-tests/SKILL.md" {
		t.Fatalf("dest = %q", got.Dest)
	}
	want := "---\nname: go-tests\ndescription: Write Go tests.\n---\n\nDo the thing.\n"
	if string(got.Content) != want {
		t.Fatalf("content:\n%q\nwant:\n%q", got.Content, want)
	}

	os.WriteFile(src, []byte("No frontmatter here.\n"), 0o644)
	got, _ = promptToSkill(tap.Item{Source: src})
	if !strings.HasPrefix(string(got.Content), "---\nname: go-tests\ndescription: \n---\n\nNo frontmatter here.\n") {
		t.Fatalf("no-frontmatter content:\n%q", got.Content)
	}
}
