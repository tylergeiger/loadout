package install

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func Apply(p *Plan, root string) (int, error) {
	n := 0
	for _, s := range p.Steps {
		if s.Action == Skip {
			continue
		}
		src, err := os.ReadFile(s.Item.Source)
		if err != nil {
			return n, err
		}
		dest := filepath.Join(root, filepath.FromSlash(s.Item.Dest))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return n, err
		}
		out := src
		if s.Item.Append {
			cur, err := os.ReadFile(dest)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return n, err
			}
			out = []byte(upsertBlock(string(cur), p.Package.ID(), string(src)))
		}
		if err := os.WriteFile(dest, out, 0o644); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
