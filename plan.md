# Loadout: spec

A CLI that installs GitHub Copilot customization files from git-based "taps",
the way Homebrew installs formulas. Copilot only for v1. Written in Go.

## Concepts

- **Tap**: a git repo with a `tap.yaml` at the root. Anyone can publish one.
- **Package**: a folder under `packages/` in a tap.
- **Library**: an optional `library/` folder in a tap with shared items that
  packages can pull in.
- No default tap ships with the CLI. No org names or hosts appear in the code.

## Taps and auth

- `loadout tap owner/name` clones `github.com/owner/loadout-name`.
  A full git URL also works for other hosts.
- Fetching shells out to `git`, so SSH keys, credential helpers and
  `gh auth setup-git` all work for private repos. No auth code.
  If the clone fails, print a hint to run `gh auth login`.
- Taps are cached under `~/.cache/loadout/<tap>/`.
- Package IDs are `owner/tap/package`. The short form `package` works if unambiguous.

## Tap layout

```
tap.yaml                      # schemaVersion: 1 (+ optional description)
library/                      # shared items, same type folders as a package
  skills/code-review/SKILL.md
  instructions/security.instructions.md
packages/
  <name>/
    package.yaml              # optional, see below
    <type folders>
```

Packages are discovered from `packages/*`. They are not listed in `tap.yaml`.
Versioning is git tags on the tap (`owner/tap@v2`). Per-package `version` is optional.

## Type folders, and where they install

| Folder in package/library | Installs to |
|---|---|
| `instructions/copilot-instructions.md` | `.github/copilot-instructions.md` |
| `instructions/*.instructions.md` | `.github/instructions/` |
| `agents-md/AGENTS.md` | `AGENTS.md` |
| `prompts/*.prompt.md` | `.github/prompts/` |
| `agents/*.agent.md` | `.github/agents/` |
| `skills/<name>/` | `.github/skills/<name>/` |
| `hooks/*.json` | `.github/hooks/` |
| `workflows/*.yml` | `.github/workflows/` |
| `files/**` | repo root, as is (escape hatch for templates, ignore/exclusion snippets) |

MCP config is left out of v1 until the path per surface is verified.
Copilot content exclusion is a repo/org setting, not a file, so ship it as a
paste-in template under `files/`.

## package.yaml (optional)

Only needed when a package uses the library, depends on another package, or
wants metadata. Anything in the package folder installs automatically.

```yaml
name: igo               # example only
version: 1.4.0          # optional
description: ...
owner: team-x           # optional
requires: [common]      # other packages in the same tap

include:                # pulled from library/, globs allowed
  - skills/*
  - agents/reviewer.agent.md
  - instructions/security.instructions.md
exclude: [skills/legacy-*]
```

## Resolution rules

1. Items in the package folder install by convention (no listing).
2. `include` pulls from `library/`.
3. **Overlay**: a package-local item with the same path replaces the library
   item. For skill folders this works per file, so a package can replace one
   file in a library skill and keep the rest.
4. A package overlays the packages it `requires` (dependent wins). Unrelated
   packages that produce the same path with different content: refuse and
   name both.
5. **Append exception** for `copilot-instructions.md` and `AGENTS.md` only:
   each package's content is appended, in dependency order, between markers:
   `<!-- loadout:begin <pkg> --> ... <!-- loadout:end <pkg> -->`.
   Existing hand-written content outside the markers is never touched.
   `remove` and `update` edit only their own block.
6. Never overwrite a file whose content changed locally without showing a diff.

## State

- A small local state file records which package installed which paths, so
  `remove` doesn't delete files another package also installed.

## Consumer file (committed per repo)

```yaml
# .github/loadout.yaml
taps:
  acme/tools: v3
packages:
  - acme/tools/common
  - acme/tools/python@1.2
```

`loadout sync` installs from it. Pin taps and packages to tags or SHAs.

## Commands (v1)

```
loadout tap <owner/name|url>      loadout list
loadout untap <name>              loadout add <package> [--only <types>]
loadout update                    loadout remove <package>
loadout sync
```

## Not in v1

Lockfile, hooks confirmation UI, MCP, user-level (`~/.copilot`) installs,
cross-tap includes, templating, plugin export, a default tap, search/ratings.
Add them one at a time later.

## Sample tap to build first

- `common`: Spec Kit setup for Copilot (MIT license)
- `caveman`: the Caveman skill (Apache-2.0)
- `python`, `go`: language-specific instructions, a skill and a prompt each
- `library/`: shared security and code-review items used by the packages
