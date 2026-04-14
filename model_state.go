package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// viewMode determines which screen the TUI is showing.
type viewMode int

const (
	viewList viewMode = iota
	viewDetail
	viewTagManager
	viewAddProject
	viewRemoveConfirm
	viewSettings
	viewHelp
)

// projectDelegate is a custom list.ItemDelegate that renders pre-styled
// strings directly, preserving embedded ANSI color codes.
type projectDelegate struct{}

func (d projectDelegate) Height() int                               { return 3 }
func (d projectDelegate) Spacing() int                              { return 0 }
func (d projectDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d projectDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	pi, ok := item.(projectItem)
	if !ok {
		return
	}

	selected := index == m.Index()

	// Line 1: frecency dot + project name (bold, prominent)
	indicator := FrecencyIndicator(pi.score)
	name := titleStyle.Render(pi.name)

	// Line 2: path + tags + timestamp (metadata)
	path := pi.project.Path
	if home, err := homeDir(); err == nil && strings.HasPrefix(path, home) {
		path = "~" + path[len(home):]
	}
	var metaParts []string
	metaParts = append(metaParts, accentStyle.Render(path))
	for _, tag := range pi.project.Tags {
		metaParts = append(metaParts, TagPill(tag))
	}
	metaParts = append(metaParts, dimStyle.Render(relativeTime(pi.project.LastVisit)))
	meta := strings.Join(metaParts, "  ")

	if selected {
		bar := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorPrimary)).
			Render("│")
		fmt.Fprintf(w, " %s %s %s\n %s   %s\n %s", bar, indicator, name, bar, meta, bar)
	} else {
		fmt.Fprintf(w, "   %s %s\n     %s\n", indicator, name, meta)
	}
}

// projectItem implements list.Item for the Bubble Tea list component.
type projectItem struct {
	name    string
	project Project
	score   float64
}

func (i projectItem) Title() string {
	return i.name
}

func (i projectItem) Description() string {
	return i.project.Path
}

func (i projectItem) FilterValue() string {
	return i.name + " " + strings.Join(i.project.Tags, " ")
}

// relativeTime formats a unix timestamp as a human-readable relative time.
func relativeTime(unix int64) string {
	if unix == 0 {
		return "never"
	}

	d := time.Since(time.Unix(unix, 0))
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dw ago", int(d.Hours()/(24*7)))
	default:
		return fmt.Sprintf("%dmo ago", int(d.Hours()/(24*30)))
	}
}

// homeDir returns the user's home directory.
func homeDir() (string, error) {
	return os.UserHomeDir()
}

// Message types for async operations.
type projectsLoadedMsg struct {
	entries []ProjectEntry
	allTags []string
	err     error
}

type gitInfoMsg struct {
	branch string
	err    error
}

type dirListingMsg struct {
	entries []string
	err     error
}

type readmeMsg struct {
	content string
	err     error
}

// toListItems converts project entries to list items.
func toListItems(entries []ProjectEntry) []list.Item {
	items := make([]list.Item, len(entries))
	for i, e := range entries {
		items[i] = projectItem{
			name:    e.Name,
			project: e.Project,
			score:   e.Score,
		}
	}
	return items
}
