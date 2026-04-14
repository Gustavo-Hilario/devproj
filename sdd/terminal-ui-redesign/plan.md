# Implementation Plan: Terminal UI Redesign

Based on: sdd/terminal-ui-redesign/spec.md

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

Reference project: `linear-worktree/` — study its Bubble Tea patterns, Lip Gloss styles, list item delegates, view dispatch, and key binding approach. Adapt (not copy) for devproj.

## Tasks

### Phase 1 — Foundation (parallelizable, no inter-dependencies)

### Task 1: Initialize Go module
- **Files**: `go.mod`
- **Do**:
  1. Run `go mod init github.com/gustavo/devproj`
  2. Add Charmbracelet dependencies: `go get github.com/charmbracelet/bubbletea@latest github.com/charmbracelet/bubbles@latest github.com/charmbracelet/lipgloss@latest github.com/charmbracelet/huh@latest github.com/charmbracelet/glamour@latest`
  3. Run `go mod tidy`
  4. Commit: `feat: initialize Go module with Charmbracelet dependencies`
- **Verify**: `go mod tidy` succeeds with no errors
- **Depends on**: none

### Task 2: Data layer — Project struct + JSON I/O
- **Files**: `data.go`, `data_test.go`
- **Do**:
  1. Write test: load sample `projects.json` with 3 projects, verify struct fields
  2. Write test: roundtrip (load → save → load), verify equality
  3. Write test: migrate old string-format entry `"name": "/path"` to object format
  4. Verify tests fail
  5. Define `Project` struct: `Path string`, `Tags []string`, `Visits int`, `LastVisit int64`
  6. Define `ProjectStore` map type: `map[string]Project`
  7. Implement `LoadProjects(path string) (ProjectStore, error)` — read JSON, handle old format
  8. Implement `SaveProjects(path string, projects ProjectStore) error` — write JSON with indent
  9. Implement `DefaultConfigDir() string` — returns `~/.config/devproj/`
  10. Verify tests pass
  11. Commit: `feat: add project data layer with JSON I/O and migration`
- **Verify**: `go test -run TestLoad -v` passes, `go test -run TestMigrate -v` passes
- **Depends on**: Task 1

### Task 3: Data layer — Frecency algorithm
- **Files**: `data.go`, `data_test.go`
- **Do**:
  1. Write test: project visited 10 times, 30 minutes ago → score = 10 × 4.0 = 40.0
  2. Write test: project visited 5 times, 3 days ago → score = 5 × 1.0 = 5.0
  3. Write test: `SortByFrecency` returns projects in descending score order
  4. Verify tests fail
  5. Implement `CalcFrecency(visits int, lastVisit int64) float64` with time-decay factors
  6. Implement `RecordVisit(store ProjectStore, name string)` — increment visits, update timestamp
  7. Implement `SortByFrecency(store ProjectStore) []ProjectEntry` — returns sorted name+project pairs
  8. Define `ProjectEntry` struct: `Name string`, `Project Project`, `Score float64`
  9. Verify tests pass
  10. Commit: `feat: add frecency algorithm with time-decay scoring`
- **Verify**: `go test -run TestFrecency -v` passes
- **Depends on**: Task 2

### Task 4: Styles — Color palette + Lip Gloss definitions
- **Files**: `styles.go`
- **Do**:
  1. Define color constants: `colorPrimary = "#7C3AED"`, `colorAccent = "#06B6D4"`, `colorSuccess = "#22C55E"`, `colorWarning = "#EAB308"`, `colorDanger = "#EF4444"`, `colorDim = "#888888"`, `colorDark = "#444444"`
  2. Define module-level styles: `titleStyle` (bold, purple), `pathStyle` (dim, cyan), `tagPillStyle` (function taking tag name → colored pill), `statusBarStyle` (dim, padded), `dimStyle`, `appStyle` (padded)
  3. Implement `HashColor(name string) string` — MD5 hash → hex color for tag pills
  4. Define modal styles: `modalBorderStyle` (rounded border, purple border color, padded)
  5. Commit: `feat: add Lip Gloss styles and color palette`
- **Verify**: `go build .` succeeds (styles referenced later)
- **Depends on**: Task 1

### Task 5: Key bindings
- **Files**: `keys.go`
- **Do**:
  1. Define `keyMap` struct with fields: `Navigate`, `Select`, `Detail`, `Filter`, `TagFilter`, `TagManage`, `AddProject`, `RemoveProject`, `Settings`, `Help`, `Quit`, `Back`, `Open`
  2. Implement `defaultKeyMap() keyMap` with bindings from spec: j/k, enter, d, /, tab, t, a, x, s, ?, q, esc, g
  3. Implement `ShortHelp() []key.Binding` — returns most common bindings
  4. Implement `FullHelp() [][]key.Binding` — returns all bindings grouped by category
  5. Commit: `feat: add key binding definitions`
- **Verify**: `go build .` succeeds
- **Depends on**: Task 1

### Phase 2 — Core TUI

### Task 6: State types — view modes, item types, messages
- **Files**: `model_state.go`
- **Do**:
  1. Define `viewMode` iota enum: `viewList`, `viewDetail`, `viewTagManager`, `viewAddProject`, `viewRemoveConfirm`, `viewSettings`, `viewHelp`
  2. Define `projectItem` struct: `name string`, `project Project`, `score float64`
  3. Implement `projectItem.Title() string` — Line 1: frecency heat block + name (bold purple) + relative timestamp
  4. Implement `projectItem.Description() string` — Line 2: path (dimmed) + tag pills (colored) + frecency stars
  5. Implement `projectItem.FilterValue() string` — name + path + tags joined
  6. Implement `relativeTime(unix int64) string` — "just now", "2h ago", "3d ago", etc.
  7. Define message types: `projectsLoadedMsg`, `gitInfoMsg{branch string}`, `dirListingMsg{entries []string}`, `readmeMsg{content string}`
  8. Commit: `feat: add view modes, project item rendering, message types`
- **Verify**: `go build .` succeeds
- **Depends on**: Tasks 2, 3, 4, 5

### Task 7: Model struct + Init
- **Files**: `model.go`
- **Do**:
  1. Define `Model` struct: `store ProjectStore`, `entries []ProjectEntry`, `list list.Model`, `view viewMode`, `keys keyMap`, `help help.Model`, `detailViewport viewport.Model`, `width int`, `height int`, `statusMsg string`, `selectedPath string`, `configDir string`, `tagFilter string`, `allTags []string`
  2. Implement `NewModel() Model` — initialize list with delegate (height=2, spacing=0, description=true), configure list styles, init help, init viewport, set view=viewList
  3. Implement `Init() tea.Cmd` — return `loadProjectsCmd`
  4. Commit: `feat: add model struct and initialization`
- **Verify**: `go build .` succeeds
- **Depends on**: Task 6

### Task 8: Entry point — main.go
- **Files**: `main.go`
- **Do**:
  1. Parse flags: `--no-tui` (bool), `--tag` (string), positional arg (project name)
  2. If `--no-tui` + name: load projects, find by name, record visit, print path, exit
  3. If `--no-tui` + no name: load projects, sort by frecency, print first path, exit
  4. Default: create `NewModel()`, launch `tea.NewProgram(model, tea.WithAltScreen())`
  5. After program exits: if `model.selectedPath != ""`, print to stdout
  6. Commit: `feat: add entry point with --no-tui support`
- **Verify**: `go build .` produces binary. `./devproj --no-tui <known-project>` prints path. `./devproj` launches TUI (even if empty)
- **Depends on**: Task 7

### Task 9: List view renderer
- **Files**: `model_view.go`
- **Do**:
  1. Implement `View() string` — switch on `m.view`, default to `m.viewList()`
  2. Implement `viewList() string` — compose: list content + status bar (project count, active filter) + help hint ("? help")
  3. Handle empty state: if no projects, show hint "No projects yet. Press 'a' to add one."
  4. Commit: `feat: add list view renderer with status bar`
- **Verify**: Binary launches, shows formatted project list with 2-line items and status bar
- **Depends on**: Task 8

### Task 10: List update handler
- **Files**: `model_update.go`
- **Do**:
  1. Implement `Update(msg tea.Msg) (tea.Model, tea.Cmd)` — handle `tea.WindowSizeMsg` (resize list + viewport), `tea.KeyMsg` (dispatch by view), `projectsLoadedMsg` (populate list), `spinner.TickMsg`
  2. Implement `updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd)` — handle: enter (record visit, set selectedPath, quit), d (switch to viewDetail), t (switch to viewTagManager), a (switch to viewAddProject), x (switch to viewRemoveConfirm), s (switch to viewSettings), ? (toggle help), q (quit), tab (cycle tag filter)
  3. Pass through to `m.list.Update(msg)` for j/k, arrows, / filter
  4. Commit: `feat: add list update handler with navigation and select`
- **Verify**: Can navigate with j/k, filter with /, select with enter (prints path), quit with q
- **Depends on**: Task 9

### Task 11: Commands — load projects + git info
- **Files**: `model_commands.go`
- **Do**:
  1. Implement `loadProjectsCmd(configDir string) tea.Cmd` — load JSON, sort by frecency, return `projectsLoadedMsg{entries, allTags}`
  2. Implement `fetchGitBranchCmd(path string) tea.Cmd` — run `git -C <path> branch --show-current`, return `gitInfoMsg`
  3. Implement `fetchDirListingCmd(path string) tea.Cmd` — `os.ReadDir`, return `dirListingMsg`
  4. Implement `fetchReadmeCmd(path string) tea.Cmd` — read README.md if exists, render with Glamour, return `readmeMsg`
  5. Commit: `feat: add async commands for project loading and git info`
- **Verify**: Projects load from real `~/.config/devproj/projects.json` on startup
- **Depends on**: Task 10

### Phase 3 — Features (parallelizable within phase)

### Task 12: Detail view
- **Files**: `model_view.go`, `model_update.go`
- **Do**:
  1. Implement `viewDetail() string` — sections with dividers: METADATA (name, path, tags, visits, last visit, frecency score), GIT (branch name), FILES (directory listing), README (Glamour-rendered markdown). Use viewport for scrolling.
  2. Implement `updateDetail(msg tea.KeyMsg)` — j/k scroll viewport, esc/d back to list, g open in Finder
  3. On entering detail: dispatch `fetchGitBranchCmd` + `fetchDirListingCmd` + `fetchReadmeCmd`
  4. Handle message types in `Update()`: `gitInfoMsg`, `dirListingMsg`, `readmeMsg` — update model fields, re-render viewport content
  5. Commit: `feat: add project detail view with git, files, and README`
- **Verify**: Press d on project, detail shows with metadata, git branch, file list, README
- **Depends on**: Task 11

### Task 13: Tag management modal
- **Files**: `model_view.go`, `model_update.go`
- **Do**:
  1. Add to Model: `tagInput textinput.Model`, `tagProject string`
  2. Implement `viewTagManager() string` — centered modal: project name header, current tags as deletable pills, text input for new tag, instructions
  3. Implement `updateTagManager(msg tea.KeyMsg)` — enter adds tag (from input), d/backspace on selected tag removes it, esc closes, save to JSON on close
  4. Commit: `feat: add tag management modal`
- **Verify**: Press t, add a tag, remove a tag, changes persist in projects.json
- **Depends on**: Task 11

### Task 14: Add project wizard
- **Files**: `model_view.go`, `model_update.go`
- **Do**:
  1. Add to Model: `addForm *huh.Form`
  2. Implement `initAddForm()` — Huh form with: name input (required, alphanumeric+dash+dot), path input (default to cwd), tags input (comma-separated)
  3. Implement `viewAddProject() string` — centered modal with form
  4. Implement `updateAddProject(msg tea.KeyMsg)` — delegate to form, on submit: validate path exists, add to store, save JSON, reload list, switch to viewList
  5. Commit: `feat: add project wizard with Huh form`
- **Verify**: Press a, fill form, submit, new project appears in list and JSON
- **Depends on**: Task 11

### Task 15: Remove project confirmation
- **Files**: `model_view.go`, `model_update.go`
- **Do**:
  1. Add to Model: `removeProject string`
  2. Implement `viewRemoveConfirm() string` — centered danger-styled modal: "Remove <name>?" with path shown, y/n options
  3. Implement `updateRemoveConfirm(msg tea.KeyMsg)` — y: delete from store, save JSON, reload list, switch to viewList. n/esc: cancel
  4. Commit: `feat: add remove project confirmation dialog`
- **Verify**: Press x, see confirmation, press y to remove, project gone from list and JSON
- **Depends on**: Task 11

### Task 16: Help overlay
- **Files**: `model_view.go`, `model_update.go`
- **Do**:
  1. Implement `viewHelp() string` — render base view (viewList) then overlay centered bordered box with `m.help.View(m.keys)` showing all keybindings
  2. In `updateList`: `?` toggles `m.showHelp` bool
  3. When `showHelp` is true, `viewList()` renders the help overlay on top
  4. Commit: `feat: add help overlay with keybinding reference`
- **Verify**: Press ?, overlay shows all keybindings, press ? again to dismiss
- **Depends on**: Task 11

### Task 17: Settings form
- **Files**: `model_view.go`, `model_update.go`
- **Do**:
  1. Add to Model: `settingsForm *huh.Form`, `config Config`
  2. Define `Config` struct in `data.go`: default action (cd/cmux/code), any user preferences
  3. Implement `LoadConfig()` / `SaveConfig()` — `~/.config/devproj/config.json`
  4. Implement `viewSettings() string` — centered form modal
  5. Implement `updateSettings(msg tea.KeyMsg)` — delegate to form, save on submit
  6. Commit: `feat: add settings form`
- **Verify**: Press s, form shows, changes save to config.json
- **Depends on**: Task 11

### Task 18: Tag filter cycling
- **Files**: `model_update.go`
- **Do**:
  1. In `updateList()` for `tab` key: cycle `m.tagFilter` through `""` (all) → each unique tag from `m.allTags`
  2. When filter changes: rebuild list items (filter to matching projects only)
  3. Update status bar to show active filter: `"all"` or `"@tagname"`
  4. Commit: `feat: add tag filter cycling with tab key`
- **Verify**: Press tab, list filters to first tag, press again for next, eventually returns to all
- **Depends on**: Task 11

### Phase 4 — Integration

### Task 19: Terminal integration — cmux/iTerm/fallback
- **Files**: `terminal.go`, `terminal_test.go`
- **Do**:
  1. Write test: `DetectTerminal()` returns `cmux` when `CMUX_WORKSPACE_ID` is set
  2. Write test: `DetectTerminal()` returns `iterm` when `TERM_PROGRAM=iTerm.app`
  3. Write test: `BuildCmuxRenameArgs()` returns workspace rename for surfaceCount ≤ 1, tab rename for > 1
  4. Verify tests fail
  5. Implement `DetectTerminal() string` — check env vars
  6. Implement `RenameForProject(name, path string) error` — detect terminal, exec cmux commands or emit OSC sequences
  7. Implement `HashColor(name string) string` — MD5 → hex (reuse from styles or shared)
  8. Call `RenameForProject()` in `updateList()` on enter, before setting selectedPath
  9. Verify tests pass
  10. Commit: `feat: add terminal integration for cmux and iTerm`
- **Verify**: In cmux with 1 surface: workspace renames. With >1 surfaces: only tab renames. In iTerm: tab color changes.
- **Depends on**: Task 10

### Task 20: Shell shim + installer update
- **Files**: `shell/devproj.zsh`, `install.sh`
- **Do**:
  1. Replace `shell/devproj.zsh` with ~15 line shim: `devproj()` function calls binary, cd's to stdout output. Handle `--no-tui` passthrough for tag/name args. Alias `dp`. Completion via `devproj --no-tui --list-names`.
  2. Update `install.sh`: add `go build -o "$SCRIPT_DIR/devproj" .` step, symlink binary to `~/bin/devproj`, keep shell source line
  3. Add `.gitignore` entry for the `devproj` binary
  4. Commit: `feat: add shell shim and update installer for Go binary`
- **Verify**: `source ~/.zshrc`, `dp` launches TUI, selecting a project cd's to it, `dp <name>` works via --no-tui
- **Depends on**: Tasks 8, 19
