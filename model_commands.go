package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
)

// loadProjectsCmd loads projects from disk and sorts by frecency.
func loadProjectsCmd(configDir string) tea.Cmd {
	return func() tea.Msg {
		path := filepath.Join(configDir, "projects.json")
		store, err := LoadProjects(path)
		if err != nil {
			return projectsLoadedMsg{err: err}
		}

		entries := SortByFrecency(store)
		tags := AllTags(store)

		return projectsLoadedMsg{
			entries: entries,
			allTags: tags,
		}
	}
}

// fetchGitBranchCmd gets the current git branch for a directory.
func fetchGitBranchCmd(path string) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("git", "-C", path, "branch", "--show-current")
		out, err := cmd.Output()
		if err != nil {
			return gitInfoMsg{err: err}
		}
		return gitInfoMsg{branch: strings.TrimSpace(string(out))}
	}
}

// fetchDirListingCmd lists the contents of a directory.
func fetchDirListingCmd(path string) tea.Cmd {
	return func() tea.Msg {
		dirEntries, err := os.ReadDir(path)
		if err != nil {
			return dirListingMsg{err: err}
		}

		names := make([]string, 0, len(dirEntries))
		for _, e := range dirEntries {
			name := e.Name()
			if e.IsDir() {
				name += "/"
			}
			names = append(names, name)
		}
		return dirListingMsg{entries: names}
	}
}

// fetchReadmeCmd reads and renders a README.md file with Glamour.
func fetchReadmeCmd(path string) tea.Cmd {
	return func() tea.Msg {
		readmePath := filepath.Join(path, "README.md")
		data, err := os.ReadFile(readmePath)
		if err != nil {
			return readmeMsg{err: err}
		}

		renderer, err := glamour.NewTermRenderer(
			glamour.WithAutoStyle(),
			glamour.WithWordWrap(80),
		)
		if err != nil {
			return readmeMsg{content: string(data)}
		}

		rendered, err := renderer.Render(string(data))
		if err != nil {
			return readmeMsg{content: string(data)}
		}

		return readmeMsg{content: rendered}
	}
}
