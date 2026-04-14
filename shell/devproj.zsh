#!/usr/bin/env zsh
#
# devproj - Quick Project Navigator (Go TUI)
#
# Source this file in your ~/.zshrc:
#   source ~/path/to/devproj/shell/devproj.zsh
#

devproj() {
    local bin="$HOME/bin/devproj"

    if [[ "${1:-}" == "--no-tui" || "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
        # Pass through flags directly
        "$bin" "$@"
        return
    fi

    # Interactive TUI: run binary, cd to its output
    local selected_path
    selected_path=$("$bin" "$@")
    if [[ -n "$selected_path" && -d "$selected_path" ]]; then
        cd "$selected_path" || return 1
    fi
}

alias dp="devproj"

# Tab completion
_devproj_completions() {
    local projects_file="$HOME/.config/devproj/projects.json"
    if [[ -f "$projects_file" ]]; then
        local projects
        projects=($(jq -r 'keys[]' "$projects_file" 2>/dev/null))
        compadd -a projects
    fi
}
compdef _devproj_completions devproj
