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

func TestMerge(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	base := []byte("a\nb\nc\n")
	f := filepath.Join(src, "f.md")
	pkg := tap.Package{Tap: "o/t", Name: "p", Dir: src}
	dest := filepath.Join(root, "f.md")

	build := func(upstream, local []byte) *Plan {
		os.WriteFile(f, upstream, 0o644)
		os.WriteFile(dest, local, 0o644)
		p, err := Build(pkg, "abc", []tap.Item{{Source: f, Dest: "f.md", Base: base}}, root)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	if p := build([]byte("a\nb\nc\n"), []byte("a\nb\nc\nlocal\n")); p.Steps[0].Action != Skip {
		t.Fatalf("only local changed: got %s, want skip", p.Steps[0].Action)
	}
	if p := build([]byte("up\nb\nc\n"), base); p.Steps[0].Action != Overwrite {
		t.Fatalf("only upstream changed: got %s, want overwrite", p.Steps[0].Action)
	}

	p := build([]byte("up\nb\nc\n"), []byte("a\nb\nc\nlocal\n"))
	if p.Steps[0].Action != Merge || p.Steps[0].Conflicts != 0 {
		t.Fatalf("both changed: got %s (%d conflicts), want clean merge", p.Steps[0].Action, p.Steps[0].Conflicts)
	}
	if n, err := Apply(p, root); err != nil || n != 1 {
		t.Fatalf("clean merge: n=%d err=%v", n, err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != "up\nb\nc\nlocal\n" {
		t.Fatalf("merged = %q", got)
	}

	p = build([]byte("a\nb\nup\n"), []byte("a\nb\nlocal\n"))
	if p.Steps[0].Conflicts != 1 {
		t.Fatalf("conflicting merge: %d conflicts in plan, want 1", p.Steps[0].Conflicts)
	}
	if _, err := Apply(p, root); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(dest)
	if !strings.Contains(string(got), "<<<<<<< local") || !strings.Contains(string(got), ">>>>>>> tap") {
		t.Fatalf("no conflict markers:\n%s", got)
	}
}
