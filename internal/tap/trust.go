package tap

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Trust struct {
	Hooks     bool `json:"hooks,omitempty"`
	Workflows bool `json:"workflows,omitempty"`
	Files     bool `json:"files,omitempty"`
}

func (t Trust) Allows(kind string) bool {
	switch kind {
	case "hooks":
		return t.Hooks
	case "workflows":
		return t.Workflows
	case "files":
		return t.Files
	}
	return true
}

func trustPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "loadout", "trust.json"), nil
}

func LoadTrust() (map[string]Trust, error) {
	owners := map[string]Trust{}
	path, err := trustPath()
	if err != nil {
		return owners, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return owners, nil
	}
	if err != nil {
		return owners, err
	}
	var f struct {
		Owners map[string]Trust `json:"owners"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return owners, err
	}
	if f.Owners != nil {
		owners = f.Owners
	}
	return owners, nil
}

func SaveTrust(owners map[string]Trust) error {
	path, err := trustPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(struct {
		Owners map[string]Trust `json:"owners"`
	}{owners}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// Allowed returns the trust level for a tap owner. The current GitHub user and
// their orgs (via gh, when available) are implicitly fully trusted; that result
// is persisted so later commands skip the network.
func Allowed(owner string) (Trust, bool) {
	owners, _ := LoadTrust()
	if tr, ok := owners[owner]; ok {
		return tr, true
	}
	if self(owner) {
		tr := Trust{Hooks: true, Workflows: true, Files: true}
		owners[owner] = tr
		SaveTrust(owners)
		return tr, true
	}
	return Trust{}, false
}

func self(owner string) bool {
	out, err := exec.Command("gh", "api", "user", "-q", ".login").Output()
	if err == nil && strings.EqualFold(strings.TrimSpace(string(out)), owner) {
		return true
	}
	out, err = exec.Command("gh", "api", "user/orgs", "-q", ".[].login").Output()
	if err != nil {
		return false
	}
	for _, org := range strings.Fields(string(out)) {
		if strings.EqualFold(org, owner) {
			return true
		}
	}
	return false
}

func Owner(tapName string) string {
	owner, _, _ := strings.Cut(tapName, "/")
	return owner
}
