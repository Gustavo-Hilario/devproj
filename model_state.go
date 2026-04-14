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

func (d projectDelegate) Height() int                               { return 5 }
func (d projectDelegate) Spacing() int                              { return 0 }
func (d projectDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d projectDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	pi, ok := item.(projectItem)
	if !ok {
		return
	}

	selected := index == m.Index()

	// Name in a bordered box
	borderColor := colorDark
	if selected {
		borderColor = colorPrimary
	}
	nameBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(borderColor)).
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Padding(0, 1).
		Render(pi.name)

	indicator := FrecencyIndicator(pi.score)

	// Metadata line: path + tags + timestamp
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

	// Render the bordered box (3 lines) + metadata (1 line) + spacing (1 line)
	// The box renders as 3 lines, so we split it and prepend the indicator on the first line
	boxLines := strings.Split(nameBox, "\n")

	if len(boxLines) >= 3 {
		fmt.Fprintf(w, " %s %s\n   %s\n   %s\n     %s\n", indicator, boxLines[0], boxLines[1], boxLines[2], meta)
	} else {
		// Fallback if box doesn't render as expected
		fmt.Fprintf(w, " %s %s\n     %s\n", indicator, pi.name, meta)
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
