#!/usr/bin/env zsh
#
# devproj - Quick Project Navigator
#
# Source this file in your ~/.zshrc:
#   source ~/path/to/devproj/shell/devproj.zsh
#

# Main devproj function
devproj() {
    local core_script="$HOME/bin/devproj-core"
    local tab_script="$HOME/bin/devproj-tab"

    case "${1:-}" in
        add|remove|tag|untag|help|--help|-h)
            "$core_script" "$@"
            ;;
        list)
            if [[ "${2:-}" == @* ]]; then
                "$core_script" list "${2#@}"
            else
                "$core_script" list "${2:-}"
            fi
            ;;
        code)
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
        cmux)
            local proj_name="${2:-}"
            local selected_path
            if [[ -n "$proj_name" ]]; then
                selected_path=$("$core_script" get "$proj_name" 2>/dev/null)
            else
                selected_path=$("$core_script" select)
                proj_name=$("$core_script" find-by-path "$selected_path" 2>/dev/null)
            fi
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                local display_name="${proj_name:-$(basename "$selected_path")}"
                cmux new-workspace --cwd "$selected_path"
                sleep 0.3
                "$tab_script" "$display_name" "$selected_path"
                echo "Opened in cmux: $selected_path"
            elif [[ -n "$selected_path" ]]; then
                echo "Error: Directory does not exist: $selected_path" >&2
                return 1
            fi
            ;;
        "")
            local selected_path
            selected_path=$("$core_script" select)
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                cd "$selected_path" || return 1
                local proj_name
                proj_name=$("$core_script" find-by-path "$selected_path" 2>/dev/null)
                [[ -n "$proj_name" ]] && "$tab_script" "$proj_name" "$selected_path"
                echo "Changed to: $selected_path"
            elif [[ -n "$selected_path" ]]; then
                echo "Error: Directory does not exist: $selected_path" >&2
                return 1
            fi
            ;;
        @*)
            local tag="${1#@}"
            local selected_path
            selected_path=$("$core_script" select "$tag")
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                cd "$selected_path" || return 1
                local proj_name
                proj_name=$("$core_script" find-by-path "$selected_path" 2>/dev/null)
                [[ -n "$proj_name" ]] && "$tab_script" "$proj_name" "$selected_path"
                echo "Changed to: $selected_path"
            elif [[ -n "$selected_path" ]]; then
                echo "Error: Directory does not exist: $selected_path" >&2
                return 1
            fi
            ;;
        *)
            local proj_name="$1"
            local selected_path
            selected_path=$("$core_script" get "$proj_name" 2>/dev/null)
            if [[ -n "$selected_path" && -d "$selected_path" ]]; then
                cd "$selected_path" || return 1
                "$tab_script" "$proj_name" "$selected_path"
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
