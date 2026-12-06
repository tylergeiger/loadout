package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// Apply writes the plan. Returns files written and dests left with conflict markers.
func Apply(p *Plan, root string) (int, []string, error) {
	n := 0
	var conflicted []string
	for _, s := range p.Steps {
		if s.Action == Skip {
			continue
		}
		src, err := readItem(s.Item)
		if err != nil {
			return n, conflicted, err
		}
		dest := filepath.Join(root, filepath.FromSlash(s.Item.Dest))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return n, conflicted, err
		}
		out := src
		switch {
		case s.Item.Append:
			cur, err := os.ReadFile(dest)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return n, conflicted, err
			}
			out = []byte(upsertBlock(string(cur), p.Package.ID(), string(src)))
		case s.Action == Merge:
			cur, err := os.ReadFile(dest)
			if err != nil {
				return n, conflicted, err
			}
			merged, conflicts, err := merge3(cur, s.Item.Base, src)
			if err != nil {
				return n, conflicted, err
			}
			out = merged
			if conflicts > 0 {
				conflicted = append(conflicted, s.Item.Dest)
			}
		}
		if err := os.WriteFile(dest, out, 0o644); err != nil {
			return n, conflicted, err
		}
		n++
	}
	return n, conflicted, nil
}

// merge3 runs `git merge-file` on local/base/tap. Nonzero conflict count means
// the output contains git-style conflict markers.
func merge3(local, base, tap []byte) ([]byte, int, error) {
	dir, err := os.MkdirTemp("", "loadout-merge-")
	if err != nil {
		return nil, 0, err
	}
	defer os.RemoveAll(dir)
	var paths [3]string
	for i, b := range [][]byte{local, base, tap} {
		paths[i] = filepath.Join(dir, fmt.Sprint(i))
		if err := os.WriteFile(paths[i], b, 0o600); err != nil {
			return nil, 0, err
		}
	}
	c := exec.Command("git", "merge-file", "-p",
		"-L", "local", "-L", "base", "-L", "tap",
		paths[0], paths[1], paths[2])
	out, err := c.Output()
	if err != nil {
		var ee *exec.ExitError
		// exit status 1..127 is the conflict count; higher means a real error
		if errors.As(err, &ee) && ee.ExitCode() > 0 && ee.ExitCode() < 128 {
			return out, ee.ExitCode(), nil
		}
		return nil, 0, err
	}
	return out, 0, nil
}
