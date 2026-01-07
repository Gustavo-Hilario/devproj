# Project: devproj

## Base Instructions
See [CLAUDE-BASE.md](./CLAUDE-BASE.md) for general AI guidelines and coding standards.

## Project Purpose
Quick Project Navigator for macOS terminal. Jump to development projects instantly with fuzzy search, tags, and frecency sorting.

## Tech Stack & Dependencies
- **Languages**: Bash (core logic), Zsh (shell integration)
- **Dependencies**: fzf (fuzzy finder), jq (JSON processor)
- **Platform**: macOS with Zsh

## Architecture

### File Structure
```
bin/devproj-core     # Core bash script (~614 lines) - all business logic
shell/devproj.zsh    # Zsh shell integration (~148 lines) - cd, iTerm, completions
install.sh           # Installer - symlinks core, sources shell file
uninstall.sh         # Uninstaller
```

### Design Pattern
- **Core script** (`devproj-core`): Outputs paths to stdout, logs to stderr. Never changes directory.
- **Shell wrapper** (`devproj.zsh`): Handles `cd`, iTerm tab customization, and anything requiring shell context.
- **Data storage**: `~/.config/devproj/projects.json`

### Key Commands
| Command | Description |
|---------|-------------|
| `devproj` / `dp` | Interactive fzf selection |
| `devproj <name>` | Jump to named project |
| `devproj @<tag>` | Filter by tag |
| `devproj add [name] [path] [--tag t1,t2]` | Add project |
| `devproj list` | List all projects |
| `devproj code [name]` | Open in VS Code |
| `devproj iterm [name]` | Open in new iTerm window |

## Development Guidelines
- **Installation uses symlinks**: Changes to `bin/devproj-core` apply immediately
- **Shell file is sourced from repo**: Changes to `shell/devproj.zsh` apply after `source ~/.zshrc`
- **Strict mode**: Core script uses `set -euo pipefail` - handle empty arrays carefully
- **Empty array pattern**: Use `if [[ ${#array[@]} -gt 0 ]]` before expanding `${array[@]}`

## Testing
```bash
# Test installation
./install.sh

# Verify symlink
ls -la ~/bin/devproj-core

# Reload shell
source ~/.zshrc

# Test commands
dp add testproject
dp list
dp testproject
dp remove testproject
```

## Known Patterns
- Frecency = visits × recency_factor (decays over time)
- iTerm tab colors are MD5 hash of project name (consistent per project)
- Project names: alphanumeric, underscore, dash, dot only
