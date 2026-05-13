package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

//go:embed COMMANDS.md
var commandsHelp string

func main() {
	// `dp help` (subcommand form) — print embedded reference and exit before flag parsing.
	if len(os.Args) > 1 && os.Args[1] == "help" {
		fmt.Fprint(os.Stderr, commandsHelp)
		return
	}

	// The shell shim captures stdout with $(), so Lip Gloss detects stdout
	// as non-TTY and disables colors. Point it at stderr (the real terminal).
	lipgloss.SetDefaultRenderer(lipgloss.NewRenderer(os.Stderr))

	// Custom usage so `--help`/`-h` print the full COMMANDS.md reference.
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, commandsHelp)
	}

	noTUI := flag.Bool("no-tui", false, "Print path without interactive TUI")
	tagFlag := flag.String("tag", "", "Filter by tag")
	flag.Parse()

	configDir := DefaultConfigDir()
	projectsPath := filepath.Join(configDir, "projects.json")

	// --no-tui mode: print path and exit
	if *noTUI {
		store, err := LoadProjects(projectsPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		name := flag.Arg(0)
		if name != "" {
			// Direct lookup by name
			proj, ok := store[name]
			if !ok {
				fmt.Fprintf(os.Stderr, "Project %q not found\n", name)
				os.Exit(1)
			}
			RecordVisit(store, name)
			SaveProjects(projectsPath, store)
			fmt.Println(proj.Path)
			return
		}

		// No name: sort by frecency, optionally filter by tag, print first
		entries := SortByFrecency(store)
		if *tagFlag != "" {
			var filtered []ProjectEntry
			for _, e := range entries {
				for _, t := range e.Project.Tags {
					if t == *tagFlag {
						filtered = append(filtered, e)
						break
					}
				}
			}
			entries = filtered
		}

		if len(entries) == 0 {
			fmt.Fprintln(os.Stderr, "No projects found")
			os.Exit(1)
		}

		RecordVisit(store, entries[0].Name)
		SaveProjects(projectsPath, store)
		fmt.Println(entries[0].Project.Path)
		return
	}

	// Interactive TUI mode
	m := NewModel(configDir)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithOutput(os.Stderr))

	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Print selected path to stdout (shell shim reads this to cd)
	if fm, ok := finalModel.(Model); ok && fm.selectedPath != "" {
		fmt.Println(fm.selectedPath)
	}
}
