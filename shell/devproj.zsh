#!/usr/bin/env zsh
#
# devproj - Quick Project Navigator
# https://github.com/yourusername/devproj
#
# Source this file in your ~/.zshrc:
#   source ~/path/to/devproj/shell/devproj.zsh
#

# iTerm tab customization helper
_devproj_set_iterm_tab() {
    local name="$1"

    # Set tab title to project name
    printf '\e]1;%s\a' "$name"

    # Generate consistent color from project name hash
    # Same project always gets the same color
    local hash=$(echo -n "$name" | md5 | cut -c1-6)
    local r=$((16#${hash:0:2}))
    local g=$((16#${hash:2:2}))
    local b=$((16#${hash:4:2}))

    # Set tab color
    printf '\e]6;1;bg;red;brightness;%d\a' "$r"
    printf '\e]6;1;bg;green;brightness;%d\a' "$g"
    printf '\e]6;1;bg;blue;brightness;%d\a' "$b"
}

# Main devproj function
devproj() {
    local core_script="$HOME/bin/devproj-core"

    case "${1:-}" in
        add|remove|tag|untag|help|--help|-h)
            # Commands that don't need special handling
            "$core_script" "$@"
            ;;
        list)
            # List supports optional @tag filter
            if [[ "${2:-}" == @* ]]; then
                "$core_script" list "${2#@}"
            else
                "$core_script" list "${2:-}"
            fi
            ;;
        code)
            # Open in VS Code
            local selected_path
            if [[ -n "${2:-}" ]]; then
                selected_path=$("$core_script" code "$2")
            else
                selected_path=$("$core_script" code)
            fi
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                code "$selected_path"
                echo "Opened in VS Code: $selected_path"
            fi
            ;;
        iterm)
            # Open in new iTerm window
            local selected_path
            if [[ -n "${2:-}" ]]; then
                selected_path=$("$core_script" iterm "$2")
            else
                selected_path=$("$core_script" iterm)
            fi
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                osascript -e "
                    tell application \"iTerm\"
                        activate
                        create window with default profile
                        tell current session of current window
                            write text \"cd $(printf %q "$selected_path")\"
                        end tell
                    end tell
                "
                echo "Opened in iTerm: $selected_path"
            fi
            ;;
        "")
            # Interactive mode - fuzzy search all projects
            local selected_path
            selected_path=$("$core_script" select)
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                cd "$selected_path" || return 1
                # Set iTerm tab title and color
                local proj_name
                proj_name=$("$core_script" find-by-path "$selected_path" 2>/dev/null)
                [[ -n "$proj_name" ]] && _devproj_set_iterm_tab "$proj_name"
                echo "Changed to: $selected_path"
            elif [[ -n "$selected_path" ]]; then
                echo "Error: Directory does not exist: $selected_path" >&2
                return 1
            fi
            ;;
        @*)
            # Tag filter: devproj @work
            local tag="${1#@}"
            local selected_path
            selected_path=$("$core_script" select "$tag")
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                cd "$selected_path" || return 1
                # Set iTerm tab title and color
                local proj_name
                proj_name=$("$core_script" find-by-path "$selected_path" 2>/dev/null)
                [[ -n "$proj_name" ]] && _devproj_set_iterm_tab "$proj_name"
                echo "Changed to: $selected_path"
            elif [[ -n "$selected_path" ]]; then
                echo "Error: Directory does not exist: $selected_path" >&2
                return 1
            fi
            ;;
        *)
            # Direct project name lookup
            local proj_name="$1"
            local selected_path
            selected_path=$("$core_script" get "$proj_name" 2>/dev/null)
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                cd "$selected_path" || return 1
                # Set iTerm tab title and color
                _devproj_set_iterm_tab "$proj_name"
                echo "Changed to: $selected_path"
            elif [[ -n "$selected_path" ]]; then
                echo "Error: Directory does not exist: $selected_path" >&2
                return 1
            else
                echo "Error: Project '$1' not found. Run 'devproj list' to see available projects." >&2
                return 1
            fi
            ;;
    esac
}

# Short alias
alias dp="devproj"

# Tab completion for devproj
_devproj_completions() {
    local projects_file="$HOME/.config/devproj/projects.json"
    if [[ -f "$projects_file" ]]; then
        local projects
        projects=($(jq -r 'keys[]' "$projects_file" 2>/dev/null))
        compadd -a projects
    fi
}
compdef _devproj_completions devproj
