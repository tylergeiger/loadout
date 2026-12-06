package tap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpand(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"common", "python", "go"} {
		os.MkdirAll(filepath.Join(dir, "packages", name), 0o755)
	}
	os.WriteFile(filepath.Join(dir, "packages", "python", "requires"), []byte("common\n"), 0o644)

	tp := &Tap{Name: "o/t", Dir: dir}
	py, err := tp.Package("python")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := tp.Expand(py)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range pkgs {
		names = append(names, p.Name)
	}
	if len(names) != 2 || names[0] != "common" || names[1] != "python" {
		t.Fatalf("Expand(python) = %v, want [common python]", names)
	}

	gp, _ := tp.Package("go")
	if pkgs, _ := tp.Expand(gp); len(pkgs) != 1 {
		t.Fatalf("Expand(go) = %d packages, want 1", len(pkgs))
	}

	os.WriteFile(filepath.Join(dir, "packages", "go", "requires"), []byte("missing\n"), 0o644)
	if _, err := tp.Expand(gp); err == nil {
		t.Fatal("Expand with unknown dep: want error")
	}
}

func TestTrustAllows(t *testing.T) {
	tr := Trust{Hooks: true}
	for kind, want := range map[string]bool{"": true, "hooks": true, "workflows": false, "files": false} {
		if got := tr.Allows(kind); got != want {
			t.Errorf("Allows(%q) = %v, want %v", kind, got, want)
		}
	}
	if Owner("acme/tools") != "acme" {
		t.Errorf("Owner = %q", Owner("acme/tools"))
	}
}
