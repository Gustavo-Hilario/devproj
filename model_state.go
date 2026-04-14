package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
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

// projectItem implements list.Item for the Bubble Tea list component.
type projectItem struct {
	name    string
	project Project
	score   float64
}

func (i projectItem) Title() string {
	indicator := FrecencyIndicator(i.score)
	name := titleStyle.Render(i.name)
	ts := dimStyle.Render(relativeTime(i.project.LastVisit))

	// Tag pills inline with title for visual richness
	var tagStr string
	if len(i.project.Tags) > 0 {
		var pills []string
		for _, tag := range i.project.Tags {
			pills = append(pills, TagPill(tag))
		}
		tagStr = " " + strings.Join(pills, " ")
	}

	return fmt.Sprintf("%s %s%s  %s", indicator, name, tagStr, ts)
}

func (i projectItem) Description() string {
	// Path (dimmed, home-relative)
	path := i.project.Path
	if home, err := homeDir(); err == nil && strings.HasPrefix(path, home) {
		path = "~" + path[len(home):]
	}

	return accentStyle.Render(path)
}

func (i projectItem) FilterValue() string {
	return i.name + " " + i.project.Path + " " + strings.Join(i.project.Tags, " ")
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
