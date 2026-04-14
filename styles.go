package main

import (
	"crypto/md5"
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// Color palette — Charmbracelet design language
const (
	colorPrimary = "#7C3AED" // purple — titles, active elements
	colorAccent  = "#06B6D4" // cyan — paths, links
	colorSuccess = "#22C55E" // green — selected, active
	colorWarning = "#EAB308" // yellow — attention
	colorOrange  = "#F97316" // orange — medium priority
	colorDanger  = "#EF4444" // red — remove, error
	colorBlue    = "#3B82F6" // blue — info
	colorDim     = "#888888" // gray — secondary text
	colorDark    = "#444444" // dark gray — borders, inactive
)

// Curated bright tag colors (readable on dark backgrounds)
var tagColors = []string{
	"#F472B6", // pink
	"#60A5FA", // blue
	"#34D399", // emerald
	"#FBBF24", // amber
	"#A78BFA", // violet
	"#FB923C", // orange
	"#2DD4BF", // teal
	"#F87171", // red
	"#818CF8", // indigo
	"#4ADE80", // green
}

// Module-level Lip Gloss styles
var (
	appStyle = lipgloss.NewStyle().Padding(0, 1)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(colorPrimary))

	pathStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorDim))

	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAccent))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorSuccess))

	warningStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorWarning))

	dangerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorDanger))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorDim))

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorDim)).
			Padding(0, 1)

	modalBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color(colorPrimary)).
				Padding(1, 2)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorDim))
)

// HashColor generates a consistent hex color from a string.
// Uses a curated bright palette for readability on dark backgrounds.
func HashColor(name string) string {
	hash := md5.Sum([]byte(name))
	idx := int(hash[0]) % len(tagColors)
	return tagColors[idx]
}

// TagPill renders a tag name as a styled colored pill.
func TagPill(tag string) string {
	color := HashColor(tag)
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(color))
	return style.Render("[" + tag + "]")
}

// FrecencyIndicator renders a visual frecency heat bar.
func FrecencyIndicator(score float64) string {
	var color string
	var icon string
	switch {
	case score >= 20:
		color = colorSuccess
		icon = "●"
	case score >= 5:
		color = colorWarning
		icon = "●"
	case score >= 1:
		color = colorBlue
		icon = "●"
	default:
		color = colorDark
		icon = "○"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(icon)
}

// TermHashColor generates a hex color from a project name (for cmux status pill).
// Uses full MD5 hash for unique terminal colors.
func TermHashColor(name string) string {
	hash := md5.Sum([]byte(name))
	return fmt.Sprintf("#%02x%02x%02x", hash[0], hash[1], hash[2])
}
