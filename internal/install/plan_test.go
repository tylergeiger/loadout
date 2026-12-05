package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tylergeiger/loadout/internal/tap"
)

func TestUpsertBlock(t *testing.T) {
	b := upsertBlock("", "o/t/p", "hello\n")
	want := "<!-- loadout:begin o/t/p -->\nhello\n<!-- loadout:end o/t/p -->\n"
	if b != want {
		t.Fatalf("fresh block:\n%q\nwant:\n%q", b, want)
	}
	if got := upsertBlock(b, "o/t/p", "hello"); got != b {
		t.Fatalf("not idempotent:\n%q", got)
	}
	mixed := upsertBlock("# mine\n", "o/t/p", "hello")
	if !strings.HasPrefix(mixed, "# mine\n\n<!-- loadout:begin o/t/p -->") {
		t.Fatalf("hand-written content not preserved:\n%q", mixed)
	}
	doc := "intro\n" + b + "outro\n"
	got := upsertBlock(doc, "o/t/p", "bye")
	want = "intro\n<!-- loadout:begin o/t/p -->\nbye\n<!-- loadout:end o/t/p -->\noutro\n"
	if got != want {
		t.Fatalf("in-place replace:\n%q\nwant:\n%q", got, want)
	}
}

func TestBuildAndApply(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	ci := filepath.Join(src, "ci.md")
	sk := filepath.Join(src, "SKILL.md")
	os.WriteFile(ci, []byte("rules\n"), 0o644)
	os.WriteFile(sk, []byte("skill\n"), 0o644)
	pkg := tap.Package{Tap: "o/t", Name: "p", Dir: src}
	items := []tap.Item{
		{Source: ci, Dest: ".github/copilot-instructions.md", Append: true},
		{Source: sk, Dest: ".github/skills/s/SKILL.md"},
	}

	actions := func() []Action {
		p, err := Build(pkg, "abc", items, root)
		if err != nil {
			t.Fatal(err)
		}
		var out []Action
		for _, s := range p.Steps {
			out = append(out, s.Action)
		}
		return out
	}
	check := func(got []Action, want ...Action) {
		t.Helper()
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("step %d: got %s want %s", i, got[i], want[i])
			}
		}
	}

	check(actions(), Create, Create)

	p, _ := Build(pkg, "abc", items, root)
	if n, err := Apply(p, root); err != nil || n != 2 {
		t.Fatalf("apply: n=%d err=%v", n, err)
	}
	check(actions(), Skip, Skip)

	os.WriteFile(filepath.Join(root, ".github/skills/s/SKILL.md"), []byte("edited\n"), 0o644)
	check(actions(), Skip, Overwrite)

	os.WriteFile(ci, []byte("new rules\n"), 0o644)
	check(actions(), Append, Overwrite)

	p, _ = Build(pkg, "abc", items, root)
	Apply(p, root)
	got, _ := os.ReadFile(filepath.Join(root, ".github/copilot-instructions.md"))
	if string(got) != "<!-- loadout:begin o/t/p -->\nnew rules\n<!-- loadout:end o/t/p -->\n" {
		t.Fatalf("append result:\n%q", got)
	}
}
