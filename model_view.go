package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the current view mode.
func (m Model) View() string {
	switch m.view {
	case viewDetail:
		return m.viewDetail()
	case viewTagManager:
		return m.viewTagManager()
	case viewAddProject:
		return m.viewAddProject()
	case viewRemoveConfirm:
		return m.viewRemoveConfirm()
	case viewSettings:
		return m.viewSettings()
	default:
		return m.viewList()
	}
}

// viewList renders the main project list with status bar.
func (m Model) viewList() string {
	content := m.list.View()

	// Empty state
	if len(m.entries) == 0 {
		hint := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorWarning)).
			Padding(1, 2).
			Render("No projects yet. Press 'a' to add one, or run: devproj --no-tui add <name> <path>")
		content = hint
	}

	// Status bar
	status := m.buildStatusLine()
	statusLine := statusBarStyle.Render(status)

	// Help hint
	hint := helpStyle.Render("  / search · ? help · q quit")

	base := appStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left, content, statusLine, hint),
	)

	// Help overlay
	if m.showHelp {
		m.help.ShowAll = true
		helpContent := m.help.View(m.keys)
		helpBox := modalBorderStyle.
			Width(50).
			Render(titleStyle.Render("Keybindings") + "\n\n" + helpContent + "\n\n" + dimStyle.Render("Press ? to close"))
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, helpBox)
	}

	return base
}

// viewDetail renders the project detail panel.
func (m Model) viewDetail() string {
	var sections []string

	// Header
	header := titleStyle.Render(m.detailName)
	sections = append(sections, header)
	sections = append(sections, strings.Repeat("─", min(m.width-4, 60)))

	// Metadata
	meta := []string{
		fmt.Sprintf("   %s %s", dimStyle.Render("Path:"), m.detailProject.Path),
		fmt.Sprintf("   %s %s", dimStyle.Render("Tags:"), formatTags(m.detailProject.Tags)),
		fmt.Sprintf(" %s %d", dimStyle.Render("Visits:"), m.detailProject.Visits),
		fmt.Sprintf("   %s %s", dimStyle.Render("Last:"), relativeTime(m.detailProject.LastVisit)),
	}
	sections = append(sections, strings.Join(meta, "\n"))

	// Git branch
	if m.detailBranch != "" {
		sections = append(sections, "")
		sections = append(sections, dimStyle.Render("GIT"))
		sections = append(sections, strings.Repeat("─", 30))
		sections = append(sections, fmt.Sprintf("  Branch: %s", successStyle.Render(m.detailBranch)))
	}

	// Directory listing
	if len(m.detailFiles) > 0 {
		sections = append(sections, "")
		sections = append(sections, dimStyle.Render("FILES"))
		sections = append(sections, strings.Repeat("─", 30))
		maxFiles := 20
		for i, f := range m.detailFiles {
			if i >= maxFiles {
				sections = append(sections, dimStyle.Render(fmt.Sprintf("  ... and %d more", len(m.detailFiles)-maxFiles)))
				break
			}
			sections = append(sections, "  "+f)
		}
	}

	// README preview
	if m.detailReadme != "" {
		sections = append(sections, "")
		sections = append(sections, dimStyle.Render("README"))
		sections = append(sections, strings.Repeat("─", 30))
		sections = append(sections, m.detailReadme)
	}

	m.detailViewport.SetContent(strings.Join(sections, "\n"))

	// Status bar
	status := statusBarStyle.Render("d/esc:back  j/k:scroll  g:open")
	pct := statusBarStyle.Render(fmt.Sprintf("%d%%", int(m.detailViewport.ScrollPercent()*100)))

	return appStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			m.detailViewport.View(),
			lipgloss.JoinHorizontal(lipgloss.Top, status, "  ", pct),
		),
	)
}

// viewTagManager renders the tag management modal.
func (m Model) viewTagManager() string {
	var lines []string
	lines = append(lines, titleStyle.Render("Tags: "+m.tagProject))
	lines = append(lines, "")

	// Current tags
	proj := m.store[m.tagProject]
	if len(proj.Tags) == 0 {
		lines = append(lines, dimStyle.Render("  No tags"))
	} else {
		for i, tag := range proj.Tags {
			lines = append(lines, fmt.Sprintf("  %d. %s  %s", i+1, TagPill(tag), dimStyle.Render("(press number to remove)")))
		}
	}

	lines = append(lines, "")
	lines = append(lines, "  "+m.tagInput.View())
	lines = append(lines, "")
	lines = append(lines, dimStyle.Render("  enter: add tag · 1-9: remove tag · esc: close"))

	box := modalBorderStyle.Width(50).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// viewAddProject renders the add project form.
func (m Model) viewAddProject() string {
	// Placeholder — Task 14 will implement with Huh form
	box := modalBorderStyle.Width(50).Render(
		titleStyle.Render("Add Project") + "\n\n" +
			dimStyle.Render("Coming soon — use: devproj --no-tui add <name> <path>") + "\n\n" +
			dimStyle.Render("esc: close"),
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// viewRemoveConfirm renders the removal confirmation dialog.
func (m Model) viewRemoveConfirm() string {
	proj := m.store[m.removeProject]
	box := modalBorderStyle.Width(50).Render(
		dangerStyle.Render("Remove project?") + "\n\n" +
			"  " + titleStyle.Render(m.removeProject) + "\n" +
			"  " + pathStyle.Render(proj.Path) + "\n\n" +
			"  " + dimStyle.Render("y: confirm · n/esc: cancel"),
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// viewSettings renders the settings form.
func (m Model) viewSettings() string {
	// Placeholder — Task 17 will implement with Huh form
	box := modalBorderStyle.Width(50).Render(
		titleStyle.Render("Settings") + "\n\n" +
			dimStyle.Render("Coming soon") + "\n\n" +
			dimStyle.Render("esc: close"),
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// buildStatusLine creates the status bar content.
func (m Model) buildStatusLine() string {
	var parts []string

	count := len(m.list.Items())
	total := len(m.entries)
	if count != total {
		parts = append(parts, fmt.Sprintf("%d/%d projects", count, total))
	} else {
		parts = append(parts, fmt.Sprintf("%d projects", total))
	}

	if m.tagFilter != "" {
		parts = append(parts, accentStyle.Render("@"+m.tagFilter))
	}

	if m.statusMsg != "" && m.statusMsg != m.buildBaseStatus() {
		parts = append(parts, m.statusMsg)
	}

	return strings.Join(parts, " · ")
}

func (m Model) buildBaseStatus() string {
	count := len(m.list.Items())
	total := len(m.entries)
	if count != total {
		return fmt.Sprintf("%d/%d projects", count, total)
	}
	return fmt.Sprintf("%d projects", total)
}

// formatTags renders tags as colored pills.
func formatTags(tags []string) string {
	if len(tags) == 0 {
		return dimStyle.Render("none")
	}
	var pills []string
	for _, tag := range tags {
		pills = append(pills, TagPill(tag))
	}
	return strings.Join(pills, " ")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
