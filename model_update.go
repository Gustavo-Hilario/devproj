package main

import (
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// Update handles all messages and dispatches to view-specific handlers.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width-2, msg.Height-4)
		m.detailViewport.Width = msg.Width - 4
		m.detailViewport.Height = msg.Height - 3
		return m, nil

	case tea.KeyMsg:
		// When list is filtering, let it handle all keys
		if m.view == viewList && m.list.FilterState() == list.Filtering {
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd
		}

		switch m.view {
		case viewDetail:
			return m.updateDetail(msg)
		case viewTagManager:
			return m.updateTagManager(msg)
		case viewAddProject:
			return m.updateAddProject(msg)
		case viewRemoveConfirm:
			return m.updateRemoveConfirm(msg)
		case viewSettings:
			return m.updateSettings(msg)
		default:
			return m.updateList(msg)
		}

	case projectsLoadedMsg:
		if msg.err != nil {
			m.statusMsg = "Error loading projects: " + msg.err.Error()
			return m, nil
		}
		m.entries = msg.entries
		m.allTags = msg.allTags

		// Rebuild store from entries
		m.store = make(ProjectStore, len(msg.entries))
		for _, e := range msg.entries {
			m.store[e.Name] = e.Project
		}

		m.list.SetItems(toListItems(msg.entries))
		m.statusMsg = m.buildStatusLine()
		if m.firstLoad {
			m.firstLoad = false
			return m, func() tea.Msg {
				return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}}
			}
		}
		return m, nil

	case gitInfoMsg:
		if msg.err == nil {
			m.detailBranch = msg.branch
		}
		return m, nil

	case dirListingMsg:
		if msg.err == nil {
			m.detailFiles = msg.entries
		}
		return m, nil

	case readmeMsg:
		if msg.err == nil {
			m.detailReadme = msg.content
		}
		return m, nil
	}

	// Pass through to list for navigation
	if m.view == viewList {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	return m, nil
}

// updateList handles key events in the main list view.
func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		// Select project
		item, ok := m.list.SelectedItem().(projectItem)
		if !ok {
			return m, nil
		}
		RecordVisit(m.store, item.name)
		SaveProjects(filepath.Join(m.configDir, "projects.json"), m.store)
		RenameForProject(item.name, item.project.Path)
		m.selectedPath = item.project.Path
		return m, tea.Quit

	case "d":
		// Detail view
		item, ok := m.list.SelectedItem().(projectItem)
		if !ok {
			return m, nil
		}
		m.view = viewDetail
		m.detailName = item.name
		m.detailProject = item.project
		m.detailBranch = ""
		m.detailFiles = nil
		m.detailReadme = ""
		return m, tea.Batch(
			fetchGitBranchCmd(item.project.Path),
			fetchDirListingCmd(item.project.Path),
			fetchReadmeCmd(item.project.Path),
		)

	case "t":
		// Tag management
		item, ok := m.list.SelectedItem().(projectItem)
		if !ok {
			return m, nil
		}
		m.view = viewTagManager
		m.tagProject = item.name
		m.tagInput.Reset()
		m.tagInput.Focus()
		return m, m.tagInput.Focus()

	case "a":
		m.view = viewAddProject
		return m, nil

	case "x":
		// Remove project
		item, ok := m.list.SelectedItem().(projectItem)
		if !ok {
			return m, nil
		}
		m.view = viewRemoveConfirm
		m.removeProject = item.name
		return m, nil

	case "g":
		// Open in Finder
		item, ok := m.list.SelectedItem().(projectItem)
		if ok {
			exec.Command("open", item.project.Path).Start()
			m.statusMsg = "Opened in Finder: " + item.name
		}
		return m, nil

	case "c":
		// Open in VS Code
		item, ok := m.list.SelectedItem().(projectItem)
		if ok {
			exec.Command("code", item.project.Path).Start()
			m.statusMsg = "Opened in VS Code: " + item.name
		}
		return m, nil

	case "w":
		// Open in new cmux workspace
		item, ok := m.list.SelectedItem().(projectItem)
		if ok {
			exec.Command("cmux", "new-workspace", "--cwd", item.project.Path).Run()
			RenameForProject(item.name, item.project.Path)
			m.statusMsg = "Opened cmux workspace: " + item.name
		}
		return m, nil

	case "r":
		// Refresh projects from disk
		m.statusMsg = "Refreshing..."
		return m, loadProjectsCmd(m.configDir)

	case "s":
		m.view = viewSettings
		return m, nil

	case "?":
		m.showHelp = !m.showHelp
		return m, nil

	case "tab":
		// Cycle tag filter
		return m.cycleTagFilter()

	case "q":
		return m, tea.Quit
	}

	// Pass through to list for j/k, arrows, / filter
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// updateDetail handles key events in the detail view.
func (m Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "d", "esc":
		m.view = viewList
		return m, nil
	case "g":
		// Open in Finder
		exec.Command("open", m.detailProject.Path).Start()
		return m, nil
	case "?":
		m.showHelp = !m.showHelp
		return m, nil
	}

	// Pass through for viewport scrolling
	var cmd tea.Cmd
	m.detailViewport, cmd = m.detailViewport.Update(msg)
	return m, cmd
}

// updateTagManager handles key events in the tag management modal.
func (m Model) updateTagManager(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.view = viewList
		return m, nil
	case "enter":
		// Add tag
		tag := m.tagInput.Value()
		if tag != "" {
			proj := m.store[m.tagProject]
			proj.Tags = append(proj.Tags, tag)
			m.store[m.tagProject] = proj
			SaveProjects(filepath.Join(m.configDir, "projects.json"), m.store)
			m.tagInput.Reset()
			return m, loadProjectsCmd(m.configDir)
		}
		return m, nil
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		// Remove tag by index
		idx, _ := strconv.Atoi(msg.String())
		idx-- // 1-based to 0-based
		proj := m.store[m.tagProject]
		if idx < len(proj.Tags) {
			proj.Tags = append(proj.Tags[:idx], proj.Tags[idx+1:]...)
			m.store[m.tagProject] = proj
			SaveProjects(filepath.Join(m.configDir, "projects.json"), m.store)
			return m, loadProjectsCmd(m.configDir)
		}
		return m, nil
	}

	// Pass through to text input
	var cmd tea.Cmd
	m.tagInput, cmd = m.tagInput.Update(msg)
	return m, cmd
}

// updateAddProject handles key events in the add project modal.
func (m Model) updateAddProject(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "esc" {
		m.view = viewList
	}
	return m, nil
}

// updateRemoveConfirm handles key events in the remove confirmation dialog.
func (m Model) updateRemoveConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		delete(m.store, m.removeProject)
		SaveProjects(filepath.Join(m.configDir, "projects.json"), m.store)
		m.view = viewList
		return m, loadProjectsCmd(m.configDir)
	case "n", "esc":
		m.view = viewList
	}
	return m, nil
}

// updateSettings handles key events in the settings view.
func (m Model) updateSettings(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "esc" {
		m.view = viewList
	}
	return m, nil
}

// cycleTagFilter cycles through tag filters.
func (m Model) cycleTagFilter() (tea.Model, tea.Cmd) {
	if len(m.allTags) == 0 {
		return m, nil
	}

	m.tagFilterIdx++
	if m.tagFilterIdx > len(m.allTags) {
		m.tagFilterIdx = 0
	}

	if m.tagFilterIdx == 0 {
		// Show all
		m.tagFilter = ""
		m.list.SetItems(toListItems(m.entries))
	} else {
		// Filter by tag
		m.tagFilter = m.allTags[m.tagFilterIdx-1]
		var filtered []ProjectEntry
		for _, e := range m.entries {
			for _, tag := range e.Project.Tags {
				if tag == m.tagFilter {
					filtered = append(filtered, e)
					break
				}
			}
		}
		m.list.SetItems(toListItems(filtered))
	}

	m.statusMsg = m.buildStatusLine()
	return m, nil
}
