#!/usr/bin/env zsh
#
# devproj - Quick Project Navigator (Go TUI)
#
# Source this file in your ~/.zshrc:
#   source ~/path/to/devproj/shell/devproj.zsh
#

devproj() {
    local bin="$HOME/bin/devproj"
    local cfg="$HOME/.config/devproj/projects.json"

    case "${1:-}" in
        add)
            shift
            local proj_path="${1:-$PWD}"
            proj_path="${proj_path%/}"
            [[ "$proj_path" != /* ]] && proj_path="$PWD/$proj_path"
            if [[ ! -d "$proj_path" ]]; then
                echo "devproj add: not a directory: $proj_path" >&2
                return 1
            fi
            local name="${2:-${proj_path:t}}"
            local tag="${3:-}"
            command -v jq >/dev/null 2>&1 || { echo "devproj add: jq required" >&2; return 1; }
            mkdir -p "${cfg:h}"
            [[ -f "$cfg" ]] || echo '{}' > "$cfg"
            local tmp tags_json
            tmp=$(mktemp)
            if [[ -n "$tag" ]]; then
                tags_json="[\"$tag\"]"
            else
                tags_json="[]"
            fi
            jq --arg name "$name" --arg path "$proj_path" --argjson tags "$tags_json" \
               '. + {($name): {path: $path, tags: $tags, visits: 0, last_visit: (now | floor)}}' \
               "$cfg" > "$tmp" && mv "$tmp" "$cfg"
            echo "devproj: added '$name' -> $proj_path"
            return
            ;;
        remove|rm|delete|del)
            shift
            local name="${1:?devproj remove: project name required}"
            command -v jq >/dev/null 2>&1 || { echo "devproj remove: jq required" >&2; return 1; }
            [[ -f "$cfg" ]] || { echo "devproj: no projects file at $cfg" >&2; return 1; }
            if ! jq -e --arg name "$name" 'has($name)' "$cfg" >/dev/null; then
                echo "devproj: project '$name' not found" >&2
                return 1
            fi
            local tmp
            tmp=$(mktemp)
            jq --arg name "$name" 'del(.[$name])' "$cfg" > "$tmp" && mv "$tmp" "$cfg"
            echo "devproj: removed '$name'"
            return
            ;;
        list|ls)
            command -v jq >/dev/null 2>&1 || { echo "devproj list: jq required" >&2; return 1; }
            [[ -f "$cfg" ]] || { echo "devproj: no projects file at $cfg" >&2; return 1; }
            jq -r 'to_entries | sort_by(.key) | .[] | "\(.key)\t\(.value.path)"' "$cfg" | column -t -s $'\t'
            return
            ;;
        help|--help|-h|--no-tui)
            "$bin" "$@"
            return
            ;;
    esac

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
