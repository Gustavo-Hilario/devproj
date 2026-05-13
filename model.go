package main

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

// Model is the main Bubble Tea model for the devproj TUI.
type Model struct {
	// Data
	store   ProjectStore
	entries []ProjectEntry
	allTags []string

	// UI components
	list           list.Model
	detailViewport viewport.Model
	help           help.Model
	tagInput       textinput.Model

	// State
	view         viewMode
	keys         keyMap
	width        int
	height       int
	statusMsg    string
	selectedPath string
	configDir    string

	// Filtering
	tagFilter    string
	tagFilterIdx int

	// Detail view
	detailName    string
	detailProject Project
	detailBranch  string
	detailFiles   []string
	detailReadme  string

	// Modals
	showHelp      bool
	tagProject    string
	removeProject string

	// Settings
	// (placeholder for Task 17)

	// True until the first projectsLoadedMsg has been processed; used to
	// auto-activate the filter input on startup so the user can type to search
	// without first pressing '/'.
	firstLoad bool
}

// NewModel creates and initializes the TUI model.
func NewModel(configDir string) Model {
	delegate := projectDelegate{}
	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "devproj"
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = titleStyle.Padding(0, 0, 1, 0)

	h := help.New()
	h.ShortSeparator = " · "

	vp := viewport.New(80, 20)

	ti := textinput.New()
	ti.Placeholder = "new tag..."

	return Model{
		list:           l,
		detailViewport: vp,
		help:           h,
		tagInput:       ti,
		keys:           defaultKeyMap(),
		view:           viewList,
		configDir:      configDir,
		firstLoad:      true,
	}
}

// Init loads projects on startup.
func (m Model) Init() tea.Cmd {
	return loadProjectsCmd(m.configDir)
}
