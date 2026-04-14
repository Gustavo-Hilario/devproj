package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Project represents a saved project in the navigator.
type Project struct {
	Path      string   `json:"path"`
	Tags      []string `json:"tags"`
	Visits    int      `json:"visits"`
	LastVisit int64    `json:"last_visit"`
}

// ProjectStore maps project names to their data.
type ProjectStore map[string]Project

// ProjectEntry is a project with its name and computed frecency score.
type ProjectEntry struct {
	Name    string
	Project Project
	Score   float64
}

// DefaultConfigDir returns the default configuration directory.
func DefaultConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "devproj")
}

// DefaultProjectsPath returns the default projects.json path.
func DefaultProjectsPath() string {
	return filepath.Join(DefaultConfigDir(), "projects.json")
}

// LoadProjects reads projects from a JSON file.
// Handles both current format (object) and old format (bare string path).
func LoadProjects(path string) (ProjectStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return make(ProjectStore), nil
		}
		return nil, fmt.Errorf("reading projects: %w", err)
	}

	// Parse into raw messages to detect old vs new format per entry
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing projects JSON: %w", err)
	}

	store := make(ProjectStore, len(raw))
	now := time.Now().Unix()

	for name, val := range raw {
		// Try new format first (object)
		var proj Project
		if err := json.Unmarshal(val, &proj); err == nil && proj.Path != "" {
			if proj.Tags == nil {
				proj.Tags = []string{}
			}
			store[name] = proj
			continue
		}

		// Fall back to old format (bare string path)
		var pathStr string
		if err := json.Unmarshal(val, &pathStr); err == nil && pathStr != "" {
			store[name] = Project{
				Path:      pathStr,
				Tags:      []string{},
				Visits:    0,
				LastVisit: now,
			}
			continue
		}

		return nil, fmt.Errorf("invalid entry for project %q", name)
	}

	return store, nil
}

// SaveProjects writes the project store to a JSON file.
func SaveProjects(path string, store ProjectStore) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling projects: %w", err)
	}

	return os.WriteFile(path, data, 0600)
}

// CalcFrecency computes a frecency score based on visit count and recency.
// Score = visits × recency_factor where recency_factor decays over time.
func CalcFrecency(visits int, lastVisit int64) float64 {
	now := time.Now().Unix()
	ageHours := float64(now-lastVisit) / 3600.0

	var factor float64
	switch {
	case ageHours < 1:
		factor = 4.0
	case ageHours < 24:
		factor = 2.0
	case ageHours < 168: // 1 week
		factor = 1.0
	case ageHours < 720: // 1 month
		factor = 0.5
	default:
		factor = 0.25
	}

	return float64(visits) * factor
}

// RecordVisit increments the visit count and updates the timestamp for a project.
func RecordVisit(store ProjectStore, name string) {
	proj, ok := store[name]
	if !ok {
		return
	}
	proj.Visits++
	proj.LastVisit = time.Now().Unix()
	store[name] = proj
}

// SortByFrecency returns all projects sorted by frecency score (descending).
func SortByFrecency(store ProjectStore) []ProjectEntry {
	entries := make([]ProjectEntry, 0, len(store))
	for name, proj := range store {
		entries = append(entries, ProjectEntry{
			Name:    name,
			Project: proj,
			Score:   CalcFrecency(proj.Visits, proj.LastVisit),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Score > entries[j].Score
	})

	return entries
}

// AllTags returns a sorted, deduplicated list of all tags across all projects.
func AllTags(store ProjectStore) []string {
	seen := make(map[string]bool)
	for _, proj := range store {
		for _, tag := range proj.Tags {
			seen[tag] = true
		}
	}

	tags := make([]string, 0, len(seen))
	for tag := range seen {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	return tags
}
