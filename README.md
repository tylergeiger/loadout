# loadout

A package manager for GitHub Copilot customization files, modeled on Homebrew
taps. A tap is a git repo of packages. Installing a package copies its
instructions, prompts, skills, agents, and hooks into the `.github/` layout of
whatever repo you run loadout in.

## How it works

Taps are plain git repos named `loadout-<name>`. `loadout tap owner/name`
clones `github.com/owner/loadout-name` into your user cache and checks out the
latest release tag, or the default branch when the tap has no tags. Fetching
shells out to git, so SSH keys, credential helpers, and `gh auth setup-git`
work for private taps.

Each package is a folder under `packages/`. Subfolders decide where files
install:

| in the package | installs to |
|---|---|
| `instructions/copilot-instructions.md` | `.github/copilot-instructions.md` (appended between markers) |
| `instructions/*.instructions.md` | `.github/instructions/` |
| `agents-md/AGENTS.md` | `AGENTS.md` (appended between markers) |
| `prompts/*.prompt.md` | `.github/prompts/` |
| `agents/*.agent.md` | `.github/agents/` |
| `skills/<name>/` | `.github/skills/<name>/` |
| `hooks/*.json` | `.github/hooks/` |
| `workflows/*.yml` | `.github/workflows/` |
| `files/**` | repo root |

A `requires` file in a package (one package name per line) installs those
packages from the same tap first. When a package ships prompts, loadout asks
whether to install them as skills instead.

Every install starts with a plan. Each file is marked create, overwrite,
merge, or skip; you can open a per-file diff; nothing is written until you
confirm. Installed paths and the tap commit are recorded in
`.github/loadout-state.json`.

That recorded commit is the merge base. When `loadout update` finds that both
you and the tap changed a file, it runs `git merge-file` with your copy, the
version you installed, and the new release. Overlapping edits get normal git
conflict markers. A file only you changed is left alone.
`copilot-instructions.md` and `AGENTS.md` are never replaced: each package
appends its own `<!-- loadout:begin -->` block and later edits only that
block, so hand-written content survives.

Taps from other owners need `loadout trust <owner>` once. Base trust covers
plain content (instructions, prompts, skills, agents). Hooks, workflows, and
root files each need their own flag because they can run code. Your own
account and its orgs are trusted automatically via `gh`.

## Install

```
go install github.com/tylergeiger/loadout@latest
```

Or build from source:

```
git clone https://github.com/tylergeiger/loadout
cd loadout
go build -o loadout .
```

Requires git on PATH. Runs on macOS, Linux, and Windows.

## Usage

```
loadout tap tylergeiger/core          # clone github.com/tylergeiger/loadout-core
loadout list                          # taps and their packages
loadout init                          # pick a tap and package interactively
loadout add python                    # install a package (short name or full id)
loadout add tylergeiger/core/python
loadout add common -y                 # no prompts, for scripts and CI
loadout update                        # refresh taps, re-plan, merge upstream changes
loadout trust                         # list trusted owners
loadout trust acme                    # trust a third-party tap owner
loadout trust acme --allow-hooks      # also allow Copilot hooks
loadout trust acme --revoke
```
