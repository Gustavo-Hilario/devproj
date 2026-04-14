#!/usr/bin/env bash
#
# devproj installer
# Usage: ./install.sh
#

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log_info()  { echo -e "${BLUE}[devproj]${NC} $*"; }
log_ok()    { echo -e "${GREEN}[devproj]${NC} $*"; }
log_warn()  { echo -e "${YELLOW}[devproj]${NC} $*"; }
log_error() { echo -e "${RED}[devproj]${NC} $*"; }

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo ""
echo "  ╔══════════════════════════════════════╗"
echo "  ║       devproj installer              ║"
echo "  ║   Quick Project Navigator            ║"
echo "  ╚══════════════════════════════════════╝"
echo ""

# Check dependencies
log_info "Checking dependencies..."

missing_deps=()
if ! command -v fzf &>/dev/null; then
    missing_deps+=("fzf")
fi
if ! command -v jq &>/dev/null; then
    missing_deps+=("jq")
fi

if [[ ${#missing_deps[@]} -gt 0 ]]; then
    log_error "Missing dependencies: ${missing_deps[*]}"
    log_info "Install with: brew install ${missing_deps[*]}"
    exit 1
fi
log_ok "Dependencies OK (fzf, jq)"

# Create ~/bin if it doesn't exist
if [[ ! -d "$HOME/bin" ]]; then
    log_info "Creating ~/bin directory..."
    mkdir -p "$HOME/bin"
fi

# Symlink devproj-core to ~/bin (enables live development)
log_info "Installing devproj-core to ~/bin..."
ln -sf "$SCRIPT_DIR/bin/devproj-core" "$HOME/bin/devproj-core"
chmod +x "$HOME/bin/devproj-core"
log_ok "Installed devproj-core"

# Symlink devproj-tab to ~/bin
log_info "Installing devproj-tab to ~/bin..."
ln -sf "$SCRIPT_DIR/bin/devproj-tab" "$HOME/bin/devproj-tab"
chmod +x "$HOME/bin/devproj-tab"
log_ok "Installed devproj-tab"

# Create config directory
if [[ ! -d "$HOME/.config/devproj" ]]; then
    log_info "Creating config directory..."
    mkdir -p "$HOME/.config/devproj"
    echo '{}' > "$HOME/.config/devproj/projects.json"
    log_ok "Created ~/.config/devproj/"
else
    log_ok "Config directory already exists (preserved)"
fi

# Add source line to ~/.zshrc
ZSHRC="$HOME/.zshrc"
SOURCE_LINE="[[ -f \"$SCRIPT_DIR/shell/devproj.zsh\" ]] && source \"$SCRIPT_DIR/shell/devproj.zsh\""

if [[ -f "$ZSHRC" ]]; then
    if grep -q "devproj.zsh" "$ZSHRC"; then
        log_warn "devproj already configured in ~/.zshrc"
        log_info "You may want to update the source path manually if needed"
    else
        log_info "Adding devproj to ~/.zshrc..."
        echo "" >> "$ZSHRC"
        echo "# devproj - Quick Project Navigator" >> "$ZSHRC"
        echo "$SOURCE_LINE" >> "$ZSHRC"
        log_ok "Added to ~/.zshrc"
    fi
else
    log_info "Creating ~/.zshrc..."
    echo "# devproj - Quick Project Navigator" > "$ZSHRC"
    echo "$SOURCE_LINE" >> "$ZSHRC"
    log_ok "Created ~/.zshrc"
fi

# Check if ~/bin is in PATH
if [[ ":$PATH:" != *":$HOME/bin:"* ]]; then
    log_warn "~/bin is not in your PATH"
    log_info "Add this to your ~/.zshrc: export PATH=\"\$HOME/bin:\$PATH\""
fi

echo ""
log_ok "Installation complete!"
echo ""
echo "  To start using devproj, run:"
echo "    source ~/.zshrc"
echo ""
echo "  Quick start:"
echo "    devproj add myproject    # Add current directory"
echo "    devproj                  # Interactive project search"
echo "    dp myproject             # Jump to project"
echo ""
echo "  Run 'devproj help' for more commands."
echo ""
