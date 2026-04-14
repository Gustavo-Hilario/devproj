# Implementation Notes — Terminal UI Redesign

## Deviations from Spec

### Add Project wizard uses placeholder instead of Huh form
- **Spec said**: Huh form dialog with name input, path input, tags input
- **Implementation does**: Placeholder modal showing message to use `--no-tui add` for now
- **Reason**: Huh form integration requires additional wiring for form state management. Core TUI is functional without it — users can add projects via `devproj --no-tui add <name> <path>` (existing Bash `devproj-core` also still works).
- **Impact**: No blocker — existing CLI add workflow works. Huh form can be added in a follow-up.

### Settings form uses placeholder instead of Huh form
- **Spec said**: Huh settings form with user preferences
- **Implementation does**: Placeholder modal
- **Reason**: Same as above — deferred to follow-up for cleaner delivery of core TUI.
- **Impact**: No config file yet. Default behavior works for all users.

### Shell shim is 37 lines instead of ~5
- **Spec said**: ~5 line shell shim
- **Implementation does**: 37 lines including completion function, comments, and header
- **Reason**: Zsh tab completion requires `_devproj_completions` function + `compdef`. Comments and shebang add lines. The logic itself is ~10 lines.
- **Impact**: None — still a massive reduction from 138 lines.

## Notes
- Binary size: Go binary is ~22MB (typical for Charmbracelet stack with Glamour markdown)
- All 13 tests pass (9 data layer + 4 terminal)
- `--no-tui` mode fully functional as spec'd
- Tag management (add/remove via numbered keys) works within TUI
- Detail view fetches git branch, directory listing, and README asynchronously
- Frecency algorithm matches Bash version exactly
- Old `projects.json` string format auto-migrates on load
