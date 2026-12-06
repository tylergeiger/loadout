package install

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tylergeiger/loadout/internal/tap"
)

type Action string

const (
	Create    Action = "create"
	Skip      Action = "skip"
	Append    Action = "append"
	Merge     Action = "merge"
	Overwrite Action = "overwrite"
)

type Step struct {
	Item   tap.Item
	Action Action
}

type Plan struct {
	Package tap.Package
	Commit  string
	Steps   []Step
}

func Build(pkg tap.Package, commit string, items []tap.Item, root string) (*Plan, error) {
	p := &Plan{Package: pkg, Commit: commit}
	for _, it := range items {
		src, err := readItem(it)
		if err != nil {
			return nil, err
		}
		cur, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(it.Dest)))
		missing := errors.Is(err, fs.ErrNotExist)
		if err != nil && !missing {
			return nil, err
		}
		var action Action
		switch {
		case missing:
			action = Create
		case it.Append:
			if upsertBlock(string(cur), pkg.ID(), string(src)) == string(cur) {
				action = Skip
			} else {
				action = Append
			}
		case bytes.Equal(cur, src):
			action = Skip
		case it.Base != nil && bytes.Equal(src, it.Base):
			action = Skip // upstream unchanged; keep local edits
		case it.Base != nil && !bytes.Equal(cur, it.Base):
			action = Merge // both sides changed
		default:
			action = Overwrite
		}
		p.Steps = append(p.Steps, Step{it, action})
	}
	return p, nil
}

func (p *Plan) Paths() []string {
	var out []string
	for _, s := range p.Steps {
		out = append(out, s.Item.Dest)
	}
	return out
}

func readItem(it tap.Item) ([]byte, error) {
	if it.Content != nil {
		return it.Content, nil
	}
	return os.ReadFile(it.Source)
}

func beginMark(pkg string) string { return "<!-- loadout:begin " + pkg + " -->" }
func endMark(pkg string) string   { return "<!-- loadout:end " + pkg + " -->" }

func upsertBlock(existing, pkg, content string) string {
	b := beginMark(pkg) + "\n" + strings.TrimRight(content, "\n") + "\n" + endMark(pkg) + "\n"
	bi := strings.Index(existing, beginMark(pkg))
	ei := strings.Index(existing, endMark(pkg))
	if bi >= 0 && ei > bi {
		return existing[:bi] + strings.TrimSuffix(b, "\n") + existing[ei+len(endMark(pkg)):]
	}
	if existing == "" {
		return b
	}
	return strings.TrimRight(existing, "\n") + "\n\n" + b
}
