# Terminal UI Redesign — Requirements

## Goal
Rewrite devproj as a full-screen Go TUI using the Charmbracelet ecosystem (Bubble Tea, Lip Gloss, Bubbles, Huh, Glamour), replacing the Bash core and shell wrapper with a rich, keyboard-driven project navigator. Inspired by the terminal interface in linear-worktree.

## Requirements

1. **Rich project list** — 2-line items showing: name (bold, colored), path (dimmed), tags as colored pills, frecency indicator (visual heat/rank), last visit (relative timestamp like "2h ago")
2. **Fuzzy filtering** — Real-time client-side search, filter by typing, `/` to activate
3. **Vim keybindings** — j/k navigation, arrow keys, single-letter commands for actions
4. **Detail panel** — Toggle view showing: directory listing, current git branch, README preview (markdown-rendered via Glamour), project metadata (tags, visits, last visit, path)
5. **Tag management UI** — Add/remove tags from within the TUI via modal dialog
6. **Project add wizard** — Huh form dialog: name, path (with browse/autocomplete), optional tags
7. **Project removal** — Confirmation dialog before removing
8. **Settings/config form** — Default action, color theme, any user preferences
9. **Status bar** — Bottom bar showing: project count, active filter/search term, current view mode
10. **Help overlay** — `?` key shows centered keybindings reference
11. **cmux integration** — On project select: rename workspace (if 1 surface) or rename tab (if >1 surfaces), set status pill with hash-based color
12. **iTerm integration** — On project select: emit OSC escape sequences for tab title + color
13. **Backwards-compatible data** — Read/write existing `~/.config/devproj/projects.json` format (name, path, tags, visits, last_visit)
14. **Frecency sorting** — Port the existing algorithm: score = visits x recency_factor (4x < 1h, 2x < 24h, 1x < 1w, 0.5x < 1mo, 0.25x older)
15. **Shell shim** — ~5 line devproj.zsh: calls Go binary, cd's to output path. Alias `dp`.
16. **Consistent color palette** — Inspired by Charmbracelet design language (purple primary, cyan accents, green success, dimmed secondary text)
17. **Tag filtering** — Quick-filter by tag via keyboard shortcut or `@tag` argument
18. **Responsive layout** — Adapt to terminal size, handle resize events

## Constraints
- Go + Charmbracelet stack (Bubble Tea, Lip Gloss, Bubbles, Huh, Glamour)
- macOS primary target
- Keep `projects.json` schema backwards-compatible — existing projects must survive the migration
- Go binary lives in the project's `cmd/` or root, installed to `~/bin/` via symlink
- Shell shim replaces current `shell/devproj.zsh` (140 lines → ~5 lines)

## Out of Scope
- Linear API or any external service integrations
- Remote git status (fetching from remotes)
- Multi-team/multi-workspace tabs (linear-worktree's team switching)
- Slot management (linear-worktree's Claude session slots)

## Open Questions
- Should the Go binary name be `devproj` (replacing the shell function name) or something like `devproj-tui` to avoid conflicts during migration?
- Should we support a `--no-tui` flag for scriptable output (just print the path, no interactive UI)?
- Config file format: keep JSON or move to TOML/YAML for richer settings?

## Related Code / Patterns Found
- `bin/devproj-core` (614 lines) — Current Bash core with frecency, tags, fzf selection. Algorithm and data format to port.
- `bin/devproj-tab` (103 lines) — cmux surface count check + workspace/tab rename logic. Port to Go.
- `shell/devproj.zsh` (138 lines) — Current shell wrapper. Will be replaced by ~5 line shim.
- `~/.config/devproj/projects.json` — Data schema to maintain compatibility with.
- `linear-worktree/` — Reference TUI implementation in Go + Charmbracelet. Key files:
  - `main.go` — Bubble Tea app setup with alt screen
  - `model_state.go` — List item rendering with rich 2-line format, color palette
  - `model_detail.go` — Detail viewport with markdown rendering, section dividers
  - `model_list_actions.go` — Keyboard navigation, filtering, search patterns
  - `go.mod` — Dependency versions for Charmbracelet ecosystem
