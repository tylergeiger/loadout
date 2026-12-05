package install

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/tylergeiger/loadout/internal/tap"
)

const stateFile = ".github/loadout-state.json"

type State struct {
	Taps     map[string]TapState     `json:"taps,omitempty"`
	Packages map[string]PackageState `json:"packages,omitempty"`
}

type TapState struct {
	URL string `json:"url"`
	Ref string `json:"ref,omitempty"`
}

type PackageState struct {
	Commit string   `json:"commit"`
	Paths  []string `json:"paths"`
}

func LoadState(root string) (*State, error) {
	s := &State{Taps: map[string]TapState{}, Packages: map[string]PackageState{}}
	b, err := os.ReadFile(filepath.Join(root, stateFile))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *State) Save(root string) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, ".github"), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, stateFile), append(b, '\n'), 0o644)
}

func Record(root string, t *tap.Tap, p *Plan) error {
	s, err := LoadState(root)
	if err != nil {
		return err
	}
	s.Taps[t.Name] = TapState{URL: t.URL, Ref: t.Ref}
	s.Packages[p.Package.ID()] = PackageState{Commit: p.Commit, Paths: p.Paths()}
	return s.Save(root)
}
