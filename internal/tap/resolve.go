package tap

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

type Item struct {
	Source  string
	Dest    string
	Append  bool
	Content []byte // overrides Source when set
	Base    []byte // content at the last-installed commit; enables 3-way merge
	Kind    string // "hooks", "workflows", "files" need explicit trust; "" is passive content
}

// Resolver is the seam where package.yaml (include/requires/overlay) lands later.
type Resolver interface {
	Items(pkg Package) ([]Item, error)
}

type Convention struct{}

func (Convention) Items(pkg Package) ([]Item, error) {
	var items []Item

	for _, f := range glob(pkg.Dir, "instructions", "*.md") {
		switch base := filepath.Base(f); {
		case base == "copilot-instructions.md":
			items = append(items, Item{Source: f, Dest: ".github/copilot-instructions.md", Append: true})
		case strings.HasSuffix(base, ".instructions.md"):
			items = append(items, Item{Source: f, Dest: ".github/instructions/" + base})
		}
	}
	if f := filepath.Join(pkg.Dir, "agents-md", "AGENTS.md"); fileExists(f) {
		items = append(items, Item{Source: f, Dest: "AGENTS.md", Append: true})
	}
	for _, f := range glob(pkg.Dir, "prompts", "*.prompt.md") {
		items = append(items, Item{Source: f, Dest: ".github/prompts/" + filepath.Base(f)})
	}
	for _, f := range glob(pkg.Dir, "agents", "*.agent.md") {
		items = append(items, Item{Source: f, Dest: ".github/agents/" + filepath.Base(f)})
	}
	for _, f := range glob(pkg.Dir, "hooks", "*.json") {
		items = append(items, Item{Source: f, Dest: ".github/hooks/" + filepath.Base(f), Kind: "hooks"})
	}
	for _, f := range append(glob(pkg.Dir, "workflows", "*.yml"), glob(pkg.Dir, "workflows", "*.yaml")...) {
		items = append(items, Item{Source: f, Dest: ".github/workflows/" + filepath.Base(f), Kind: "workflows"})
	}

	tree := func(sub, destPrefix, kind string) error {
		root := filepath.Join(pkg.Dir, sub)
		if !fileExists(root) {
			return nil
		}
		return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			items = append(items, Item{Source: p, Dest: path.Join(destPrefix, filepath.ToSlash(rel)), Kind: kind})
			return nil
		})
	}
	if err := tree("skills", ".github/skills", ""); err != nil {
		return nil, err
	}
	if err := tree("files", ".", "files"); err != nil {
		return nil, err
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Dest < items[j].Dest })
	return items, nil
}

func glob(dir, sub, pattern string) []string {
	m, _ := filepath.Glob(filepath.Join(dir, sub, pattern))
	return m
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
