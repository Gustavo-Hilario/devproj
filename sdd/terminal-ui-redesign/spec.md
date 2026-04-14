# Spec: Terminal UI Redesign

## Goal
Rewrite devproj as a full-screen Go TUI using Charmbracelet (Bubble Tea, Lip Gloss, Bubbles, Huh, Glamour). The Go binary replaces the Bash core and handles all logic — project selection, CRUD, tag management, detail views, cmux/iTerm integration. A ~5 line shell shim handles `cd`. Existing `projects.json` stays backwards-compatible.

## Requirements Summary
- Rich 2-line project list with colored tags, frecency indicators, relative timestamps
- Fuzzy filtering, vim keybindings, single-letter commands
- Detail panel with directory listing, git branch, README preview (Glamour-rendered markdown)
- Tag management, project add wizard, remove confirmation — all via TUI modals
- Settings form, help overlay, status bar
- cmux workspace/tab rename + iTerm OSC integration on project select
- `--no-tui` flag for scriptable output (print path, no interactive UI)
- Backwards-compatible with `~/.config/devproj/projects.json`

## Chosen Approach
**Monolithic single package in project root**

All `.go` files as `package main` in the project root, following linear-worktree's proven architecture. Files are organized by concern (model, views, data, styles, terminal) but share a single package — no interface ceremony needed for a tool of this size (~2-3K lines estimated).

Binary name: `devproj`. Shell function calls it and cd's to its stdout output.

### Alternatives Considered
- **Multi-package `internal/`**: Over-engineered for ~2K lines. Adds boilerplate interfaces between data/UI/terminal without meaningful benefit. Harder to reference linear-worktree patterns.
- **Single package in `cmd/devproj/`**: Cleaner root but adds nesting depth. Not worth it since Go files coexist fine with `shell/`, `sdd/`, etc.

## Technical Details

### Architecture

```
User runs `dp` (shell alias)
  → shell function calls `devproj` binary
    → Bubble Tea TUI launches (alt screen)
    → User navigates, filters, manages projects
    → On select: record visit, detect terminal, rename tab/workspace
    → TUI exits, prints selected path to stdout
  → shell function reads stdout, runs `cd`
```

For `--no-tui` mode: skip Bubble Tea, apply tag filter or name lookup, print path, exit. This replaces `devproj-core get <name>` for scripting.

### View Modes

| Mode | Trigger | Description |
|------|---------|-------------|
| `viewList` | Default | Main project list with 2-line items, status bar |
| `viewDetail` | `d` / `enter` | Project detail: dir listing, git branch, README, metadata |
| `viewTagManager` | `t` | Modal: add/remove tags on selected project |
| `viewAddProject` | `a` | Huh form: name, path, optional tags |
| `viewRemoveConfirm` | `x` | Confirmation dialog before deletion |
| `viewSettings` | `s` | Settings form (preferences) |
| `viewHelp` | `?` | Centered keybindings overlay |

### Key Bindings

| Key | Action | View |
|-----|--------|------|
| `j`/`k`, arrows | Navigate list | list |
| `enter` | Select project (exit + cd) | list |
| `d` | Toggle detail panel | list |
| `/` | Activate fuzzy filter | list |
| `tab` | Cycle tag filter (all → each tag) | list |
| `t` | Tag management modal | list |
| `a` | Add project wizard | list |
| `x` | Remove project (with confirm) | list |
| `s` | Settings | list |
| `?` | Help overlay | any |
| `q` / `esc` | Quit / back | any |
| `j`/`k` | Scroll | detail |
| `g` | Open in browser/finder | detail |

### Data Layer

**Read/write `~/.config/devproj/projects.json`** — same schema:
```json
{
  "project-name": {
    "path": "/absolute/path",
    "tags": ["tag1", "tag2"],
    "visits": 42,
    "last_visit": 1704067200
  }
}
```

**Frecency algorithm** (ported from Bash):
```
score = visits × recency_factor
recency_factor:
  < 1 hour:  4.0
  < 24 hours: 2.0
  < 1 week:  1.0
  < 1 month: 0.5
  older:     0.25
```

**Migration**: If the Go binary encounters old string-format entries (`"name": "/path"`), it migrates them to the object format on first write — same as current Bash logic.

### Terminal Integration

On project select, before exiting:

1. **Detect terminal**: Check `CMUX_WORKSPACE_ID` (cmux), `TERM_PROGRAM` (iTerm), fallback
2. **cmux**: Count surfaces via `cmux list-pane-surfaces | wc -l`. If ≤1: `cmux rename-workspace` + `cmux set-status`. If >1: `cmux rename-tab --surface $CMUX_SURFACE_ID`
3. **iTerm**: Emit OSC escape sequences for tab title + MD5-based RGB color
4. **Fallback**: Standard OSC title sequence

Terminal commands run via `os/exec` — same CLI calls as current `devproj-tab`.

### List Item Rendering

Two-line items following linear-worktree's `ItemDelegate` pattern:

```
Line 1:  ██ project-name                              2h ago
Line 2:  ~/Development/my-project  [work] [go]    ★★★☆☆
```

- **Line 1**: Frecency heat indicator (colored block), project name (bold, purple), relative timestamp (dimmed)
- **Line 2**: Path (dimmed, truncated), tag pills (colored per tag hash), frecency stars or bar
- **Filter value**: name + path + tags (all searchable)

### Color Palette

Following Charmbracelet design language (same values as linear-worktree):

| Role | Color | Hex |
|------|-------|-----|
| Primary (titles, active) | Purple | `#7C3AED` |
| Accent (paths, links) | Cyan | `#06B6D4` |
| Success (selected, active) | Green | `#22C55E` |
| Warning (overdue, attention) | Yellow | `#EAB308` |
| Danger (remove, error) | Red | `#EF4444` |
| Dimmed (secondary text) | Gray | `#888888` |
| Dark (borders, inactive) | Dark gray | `#444444` |

Tag pill colors: MD5 hash of tag name → hex color (same algorithm as current `hash_color()`).

### File Changes

| File | Change Type | Description |
|------|-------------|-------------|
| `main.go` | new | Entry point: parse flags, launch Bubble Tea or --no-tui mode |
| `model.go` | new | Model struct, Init(), top-level Update() dispatch |
| `model_state.go` | new | View mode enum, item types, message types |
| `model_view.go` | new | View() switch, all view renderers |
| `model_update.go` | new | Per-view update handlers (list, detail, modals) |
| `model_commands.go` | new | tea.Cmd functions (load projects, git info, dir listing) |
| `data.go` | new | projects.json CRUD, frecency calculation, migration |
| `styles.go` | new | All Lip Gloss style definitions, color palette |
| `terminal.go` | new | cmux/iTerm/fallback detection and integration |
| `keys.go` | new | Key binding definitions, help text |
| `go.mod` | new | Module definition + Charmbracelet dependencies |
| `shell/devproj.zsh` | modify | Replace 138 lines with ~5 line shim |
| `install.sh` | modify | Add `go build` step, symlink binary to ~/bin |
| `bin/devproj-core` | retire | Logic moves to Go (keep for reference during migration) |
| `bin/devproj-tab` | retire | Logic moves to terminal.go |

## Out of Scope
- Linear API or external service integrations
- Remote git status (no `git fetch`)
- Multi-team/workspace tabs
- Slot management
- Cross-platform support (macOS only for v1)

## Open Questions Resolved
- **Binary name**: `devproj` — shell function calls it, no conflict since function wraps the binary
- **`--no-tui` flag**: Yes — for scripting: `devproj --no-tui <name>` prints path to stdout
- **Config format**: Keep JSON — consistent with projects.json, no new dependency
