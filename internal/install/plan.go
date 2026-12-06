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
	Item      tap.Item
	Action    Action
	Out       []byte // exact bytes Apply writes (nil for skip)
	Conflicts int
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
		step := Step{Item: it}
		switch {
		case missing && it.Append:
			step.Action, step.Out = Create, []byte(upsertBlock("", pkg.ID(), string(src)))
		case missing:
			step.Action, step.Out = Create, src
		case it.Append:
			merged := upsertBlock(string(cur), pkg.ID(), string(src))
			if merged == string(cur) {
				step.Action = Skip
			} else {
				step.Action, step.Out = Append, []byte(merged)
			}
		case bytes.Equal(cur, src):
			step.Action = Skip
		case it.Base != nil && bytes.Equal(src, it.Base):
			step.Action = Skip // upstream unchanged; keep local edits
		case it.Base != nil && !bytes.Equal(cur, it.Base):
			merged, conflicts, err := merge3(cur, it.Base, src)
			if err != nil {
				return nil, err
			}
			step.Action, step.Out, step.Conflicts = Merge, merged, conflicts
		default:
			step.Action, step.Out = Overwrite, src
		}
		p.Steps = append(p.Steps, step)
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
