package tap

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type Tap struct {
	Name   string
	URL    string
	Ref    string
	Commit string
	Dir    string
}

type Package struct {
	Tap  string
	Name string
	Dir  string
}

func (p Package) ID() string { return p.Tap + "/" + p.Name }

func cacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "loadout"), nil
}

func git(dir string, args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func parse(arg string) (name, url string, err error) {
	repoName := func(parts []string) (string, error) {
		if len(parts) < 2 {
			return "", fmt.Errorf("cannot derive tap name from %q", arg)
		}
		repo := strings.TrimPrefix(strings.TrimSuffix(parts[len(parts)-1], ".git"), "loadout-")
		return parts[len(parts)-2] + "/" + repo, nil
	}
	switch {
	case strings.Contains(arg, "://"):
		name, err = repoName(strings.Split(strings.Trim(strings.SplitN(arg, "://", 2)[1], "/"), "/"))
		return name, arg, err
	case strings.Contains(arg, "@") && strings.Contains(arg, ":"):
		name, err = repoName(strings.Split(strings.Trim(strings.SplitN(arg, ":", 2)[1], "/"), "/"))
		return name, arg, err
	default:
		parts := strings.Split(arg, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return "", "", fmt.Errorf("expected owner/name or a git URL, got %q", arg)
		}
		return arg, "https://github.com/" + parts[0] + "/loadout-" + parts[1], nil
	}
}

func Add(arg string) (*Tap, error) {
	name, url, err := parse(arg)
	if err != nil {
		return nil, err
	}
	if _, ok := Allowed(Owner(name)); !ok {
		return nil, fmt.Errorf("tap owner %q is not trusted\nrun: loadout trust %s   (add --allow-hooks / --allow-workflows / --allow-files as needed)", Owner(name), Owner(name))
	}
	cache, err := cacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cache, filepath.FromSlash(name))
	if _, statErr := os.Stat(filepath.Join(dir, ".git")); statErr == nil {
		if _, err := git(dir, "fetch", "--tags", "origin"); err != nil {
			return nil, err
		}
	} else {
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return nil, err
		}
		// pin LF so tap content hashes/merges identically on Windows
		if _, err := git(filepath.Dir(dir), "clone", "-c", "core.autocrlf=false", url, dir); err != nil {
			return nil, fmt.Errorf("%w\nhint: for private repos, run `gh auth login` or set up SSH keys", err)
		}
	}
	t := &Tap{Name: name, URL: url, Dir: dir}
	if err := t.checkout(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Tap) checkout() error {
	tags, _ := git(t.Dir, "tag", "--sort=-v:refname")
	if tags != "" {
		latest := strings.Fields(tags)[0]
		if _, err := git(t.Dir, "-c", "advice.detachedHead=false", "checkout", latest); err != nil {
			return err
		}
	} else if branch, err := git(t.Dir, "rev-parse", "--abbrev-ref", "HEAD"); err == nil && branch != "HEAD" {
		git(t.Dir, "merge", "--ff-only", "FETCH_HEAD")
	}
	return t.describe()
}

func (t *Tap) describe() error {
	if ref, err := git(t.Dir, "describe", "--tags", "--exact-match"); err == nil {
		t.Ref = ref
	} else if ref, err := git(t.Dir, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		t.Ref = ref
	}
	commit, err := git(t.Dir, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	t.Commit = commit
	return nil
}

func (t *Tap) Show(commit, path string) ([]byte, error) {
	c := exec.Command("git", "show", commit+":"+path)
	c.Dir = t.Dir
	return c.Output()
}

func Installed() ([]*Tap, error) {
	cache, err := cacheDir()
	if err != nil {
		return nil, err
	}
	owners, err := os.ReadDir(cache)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var taps []*Tap
	for _, o := range owners {
		if !o.IsDir() {
			continue
		}
		repos, err := os.ReadDir(filepath.Join(cache, o.Name()))
		if err != nil {
			continue
		}
		for _, r := range repos {
			dir := filepath.Join(cache, o.Name(), r.Name())
			if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
				continue
			}
			t := &Tap{Name: o.Name() + "/" + r.Name(), Dir: dir}
			t.URL, _ = git(dir, "remote", "get-url", "origin")
			if err := t.describe(); err != nil {
				continue
			}
			taps = append(taps, t)
		}
	}
	sort.Slice(taps, func(i, j int) bool { return taps[i].Name < taps[j].Name })
	return taps, nil
}

// Expand returns pkg plus its transitive `requires` (a plain-text file of
// package names in the package folder), dependencies first. Replaced by
// package.yaml requires: later.
func (t *Tap) Expand(pkg Package) ([]Package, error) {
	var out []Package
	seen := map[string]bool{}
	var walk func(p Package) error
	walk = func(p Package) error {
		if seen[p.Name] {
			return nil
		}
		seen[p.Name] = true
		if b, err := os.ReadFile(filepath.Join(p.Dir, "requires")); err == nil {
			for _, name := range strings.Fields(string(b)) {
				dep, err := t.Package(name)
				if err != nil {
					return fmt.Errorf("package %s requires %q: %w", p.Name, name, err)
				}
				if err := walk(dep); err != nil {
					return err
				}
			}
		}
		out = append(out, p)
		return nil
	}
	err := walk(pkg)
	return out, err
}

func (t *Tap) Package(name string) (Package, error) {
	pkgs, err := t.Packages()
	if err != nil {
		return Package{}, err
	}
	for _, p := range pkgs {
		if p.Name == name {
			return p, nil
		}
	}
	return Package{}, fmt.Errorf("no package %q in tap %s", name, t.Name)
}

func (t *Tap) Packages() ([]Package, error) {
	entries, err := os.ReadDir(filepath.Join(t.Dir, "packages"))
	if err != nil {
		return nil, fmt.Errorf("tap %s has no packages/ folder", t.Name)
	}
	var pkgs []Package
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			pkgs = append(pkgs, Package{Tap: t.Name, Name: e.Name(), Dir: filepath.Join(t.Dir, "packages", e.Name())})
		}
	}
	return pkgs, nil
}
