package main

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
}

// NewModel creates and initializes the TUI model.
func NewModel(configDir string) Model {
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = true
	delegate.SetHeight(2)
	delegate.SetSpacing(0)

	// Customize delegate styles to preserve inline ANSI colors from Title()/Description()
	delegate.Styles.NormalTitle = lipgloss.NewStyle().Padding(0, 0, 0, 2)
	delegate.Styles.NormalDesc = lipgloss.NewStyle().Padding(0, 0, 0, 2)
	delegate.Styles.SelectedTitle = lipgloss.NewStyle().
		Padding(0, 0, 0, 1).
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(lipgloss.Color(colorPrimary))
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().
		Padding(0, 0, 0, 1).
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(lipgloss.Color(colorPrimary))
	delegate.Styles.DimmedTitle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorDark)).
		Padding(0, 0, 0, 2)
	delegate.Styles.DimmedDesc = lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorDark)).
		Padding(0, 0, 0, 2)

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
	}
}

// Init loads projects on startup.
func (m Model) Init() tea.Cmd {
	return loadProjectsCmd(m.configDir)
}
