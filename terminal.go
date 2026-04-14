package main

import (
	"crypto/md5"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// TerminalType represents the detected terminal environment.
type TerminalType string

const (
	TermCmux    TerminalType = "cmux"
	TermITerm   TerminalType = "iterm"
	TermGeneric TerminalType = "generic"
)

// DetectTerminal identifies the current terminal environment.
func DetectTerminal() TerminalType {
	if os.Getenv("CMUX_WORKSPACE_ID") != "" {
		return TermCmux
	}
	if os.Getenv("TERM_PROGRAM") == "iTerm.app" {
		return TermITerm
	}
	return TermGeneric
}

// RenameForProject updates the terminal tab/workspace for the selected project.
// This runs after the TUI exits but before the path is printed.
func RenameForProject(name, path string) {
	switch DetectTerminal() {
	case TermCmux:
		renameCmux(name)
	case TermITerm:
		renameITerm(name)
	case TermGeneric:
		renameGeneric(name)
	}
}

// renameCmux handles cmux workspace/tab renaming with surface count check.
func renameCmux(name string) {
	surfaceCount := countCmuxSurfaces()
	color := termHashColor(name)

	if surfaceCount <= 1 {
		// Fresh workspace: rename workspace + set status pill
		exec.Command("cmux", "rename-workspace", name).Run()
		exec.Command("cmux", "set-status", "project", name, "--color", color).Run()
	} else {
		// Existing workspace with tabs: only rename current tab
		surfaceID := os.Getenv("CMUX_SURFACE_ID")
		if surfaceID != "" {
			exec.Command("cmux", "rename-tab", "--surface", surfaceID, name).Run()
		}
	}
}

// countCmuxSurfaces returns the number of surfaces in the current pane.
func countCmuxSurfaces() int {
	out, err := exec.Command("cmux", "list-pane-surfaces").Output()
	if err != nil {
		return 0
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return len(lines)
}

// renameITerm sets the iTerm tab title and color via OSC escape sequences.
func renameITerm(name string) {
	// Set tab title
	fmt.Fprintf(os.Stderr, "\033]1;%s\a", name)

	// Generate consistent color from name hash
	hash := md5.Sum([]byte(name))
	r, g, b := int(hash[0]), int(hash[1]), int(hash[2])

	fmt.Fprintf(os.Stderr, "\033]6;1;bg;red;brightness;%d\a", r)
	fmt.Fprintf(os.Stderr, "\033]6;1;bg;green;brightness;%d\a", g)
	fmt.Fprintf(os.Stderr, "\033]6;1;bg;blue;brightness;%d\a", b)
}

// renameGeneric sets the terminal title via standard OSC sequence.
func renameGeneric(name string) {
	fmt.Fprintf(os.Stderr, "\033]0;%s\a", name)
}

// termHashColor generates a hex color from a project name (for cmux status pill).
func termHashColor(name string) string {
	hash := md5.Sum([]byte(name))
	return "#" + fmt.Sprintf("%02x%02x%02x", hash[0], hash[1], hash[2])
}

// countCmuxSurfacesStr returns the surface count as a string (for testing).
func countCmuxSurfacesStr() string {
	return strconv.Itoa(countCmuxSurfaces())
}
