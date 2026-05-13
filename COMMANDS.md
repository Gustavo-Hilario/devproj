# devproj — Command Reference

Short alias: `dp` (equivalent to `devproj`).

## Interactive TUI

Run `dp` with no arguments to open the interactive project navigator.
Filtering is **active by default** — start typing to search immediately.

### Keys

| Key | Action |
|---|---|
| Type | Filter projects (active on start) |
| ↑ / ↓ or k / j | Move selection |
| Enter | Open selected project (cd to its path) |
| d | Detail view for the selected project |
| Tab | Cycle tag filter |
| t | Manage tags |
| a | Add project |
| x | Remove project |
| g | Open in Finder |
| c | Open in VS Code |
| w | New cmux workspace |
| r | Refresh |
| s | Settings |
| ? | In-app help overlay |
| Esc | Back / clear filter |
| q | Quit |

## CLI Subcommands (non-interactive)

| Command | What it does |
|---|---|
| `dp add [path] [name] [tag]` | Add a project. `path` defaults to `$PWD`. `name` defaults to the directory basename. |
| `dp remove <name>` | Remove a project. Aliases: `rm`, `delete`, `del`. |
| `dp list` | List all projects as `name\tpath`. Alias: `ls`. |
| `dp --no-tui [name]` | Print the project path without launching the TUI. With `name`, looks up directly. Without, prints the top-frecency project. |
| `dp --no-tui --tag <tag>` | Print the top-frecency path among projects with this tag. |
| `dp help` | Print this command reference. |
| `dp --help` | Same as `dp help`. |

## Data

Projects stored in: `~/.config/devproj/projects.json`

## Dependencies

- `go` — to build the binary (`go build`)
- `jq` — for the shell wrapper's add/remove/list subcommands

## Examples

```bash
dp                              # Interactive TUI (type to search)
dp add                          # Add $PWD using its basename
dp add ~/code/api api work      # Add ~/code/api as 'api' with tag 'work'
dp list                         # List all projects
dp remove api                   # Remove 'api'
dp --no-tui api                 # Print path of 'api'
dp --no-tui --tag work          # Print top 'work'-tagged project path
dp help                         # This reference
```
