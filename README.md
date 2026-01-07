# devproj

Quick Project Navigator for macOS terminal. Jump to your development projects instantly with fuzzy search, tags, and frecency sorting.

## Features

- **Fuzzy search** - Find projects instantly with fzf
- **Frecency sorting** - Most used and recent projects appear first
- **Tags** - Organize projects with tags like `@work`, `@personal`
- **iTerm integration** - Auto-sets tab title and color per project
- **VS Code integration** - Open projects directly in VS Code
- **Tab completion** - Complete project names in zsh

## Requirements

- macOS with Zsh
- [fzf](https://github.com/junegunn/fzf) - Fuzzy finder
- [jq](https://stedolan.github.io/jq/) - JSON processor

Install dependencies:
```bash
brew install fzf jq
```

## Installation

```bash
git clone https://github.com/yourusername/devproj.git ~/Development/devproj
cd ~/Development/devproj
./install.sh
source ~/.zshrc
```

## Uninstallation

```bash
cd ~/Development/devproj
./uninstall.sh
```

## Usage

### Adding Projects

```bash
# Add current directory
devproj add myproject

# Add with path
devproj add myproject /path/to/project

# Add with tags
devproj add myproject /path/to/project work tools
```

### Navigation

```bash
# Interactive fuzzy search (all projects)
devproj

# Jump directly to a project
devproj myproject

# Filter by tag
devproj @work

# Short alias
dp
dp myproject
dp @work
```

### Managing Tags

```bash
# Add tags to existing project
devproj tag myproject work important

# Remove tags
devproj untag myproject important
```

### Editor Integration

```bash
# Open in VS Code (interactive)
devproj code

# Open specific project in VS Code
devproj code myproject

# Open in new iTerm window (interactive)
devproj iterm

# Open specific project in iTerm
devproj iterm myproject
```

### Listing Projects

```bash
# List all projects
devproj list

# List projects with specific tag
devproj list @work
```

### Removing Projects

```bash
devproj remove myproject
```

## Command Reference

| Command | Description |
|---------|-------------|
| `devproj` | Interactive project search |
| `devproj <name>` | Jump to project |
| `devproj @<tag>` | Filter by tag, then select |
| `devproj add <name> [path] [tags...]` | Add project |
| `devproj remove <name>` | Remove project |
| `devproj list [@tag]` | List all projects or by tag |
| `devproj tag <name> <tags...>` | Add tags to project |
| `devproj untag <name> <tags...>` | Remove tags from project |
| `devproj code [name]` | Open in VS Code |
| `devproj iterm [name]` | Open in new iTerm window |
| `devproj help` | Show help |
| `dp` | Alias for `devproj` |

## Data Storage

Projects are stored in `~/.config/devproj/projects.json`:

```json
{
  "myproject": {
    "path": "/Users/you/Development/myproject",
    "tags": ["work", "python"],
    "visits": 42,
    "last_visit": 1704067200
  }
}
```

## iTerm2 Configuration

For the best experience with devproj, configure iTerm2 as follows:

### Tab Title (Recommended)

To show the project name in the tab title:

1. Open **iTerm2 > Preferences > Profiles > General**
2. Find the **Title** dropdown
3. Change it to **"Session Name"**

This allows devproj to set the tab title to the project name when you navigate to a project.

### Tab Colors

devproj **automatically sets the tab background color** when you navigate to a project. Each project gets a consistent color based on its name (same project = same color every time). This feature works out of the box with no configuration needed.

### Bold Tab Titles (Optional)

iTerm2 supports basic HTML formatting in tab titles. To enable:

1. Open **iTerm2 > Preferences > Appearance > Tabs**
2. Check **"Support basic HTML tags in tab titles"**

This will make project names appear in **bold** in the tab title.

### Disable Auto Title (oh-my-zsh users)

If you use oh-my-zsh and the tab title keeps resetting, add this to your `~/.zshrc` (before oh-my-zsh is loaded):

```bash
DISABLE_AUTO_TITLE="true"
```

## License

MIT
