#!/usr/bin/env bash
#
# devproj uninstaller
# Usage: ./uninstall.sh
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

echo ""
echo "  ╔══════════════════════════════════════╗"
echo "  ║       devproj uninstaller            ║"
echo "  ╚══════════════════════════════════════╝"
echo ""

# Remove devproj-core from ~/bin
if [[ -f "$HOME/bin/devproj-core" ]]; then
    log_info "Removing devproj-core from ~/bin..."
    rm "$HOME/bin/devproj-core"
    log_ok "Removed devproj-core"
else
    log_warn "devproj-core not found in ~/bin"
fi

# Remove source line from ~/.zshrc
ZSHRC="$HOME/.zshrc"
if [[ -f "$ZSHRC" ]]; then
    if grep -q "devproj.zsh" "$ZSHRC"; then
        log_info "Removing devproj from ~/.zshrc..."
        # Create backup
        cp "$ZSHRC" "$ZSHRC.backup"
        # Remove devproj lines
        grep -v "devproj.zsh" "$ZSHRC" | grep -v "# devproj - Quick Project Navigator" > "$ZSHRC.tmp"
        mv "$ZSHRC.tmp" "$ZSHRC"
        log_ok "Removed from ~/.zshrc (backup: ~/.zshrc.backup)"
    else
        log_warn "devproj not found in ~/.zshrc"
    fi
fi

# Ask about config directory
echo ""
read -p "Remove config directory (~/.config/devproj)? This will delete your saved projects. [y/N] " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Yy]$ ]]; then
    if [[ -d "$HOME/.config/devproj" ]]; then
        rm -rf "$HOME/.config/devproj"
        log_ok "Removed ~/.config/devproj"
    fi
else
    log_info "Kept ~/.config/devproj (your projects are preserved)"
fi

echo ""
log_ok "Uninstall complete!"
echo ""
echo "  Run 'source ~/.zshrc' to apply changes."
echo ""
