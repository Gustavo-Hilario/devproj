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
	colorDanger  = "#EF4444" // red — remove, error
	colorDim     = "#888888" // gray — secondary text
	colorDark    = "#444444" // dark gray — borders, inactive
)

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

// HashColor generates a consistent hex color from a string (for tag pills).
func HashColor(name string) string {
	hash := md5.Sum([]byte(name))
	return fmt.Sprintf("#%02x%02x%02x", hash[0], hash[1], hash[2])
}

// TagPill renders a tag name as a styled pill with a consistent color.
func TagPill(tag string) string {
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(HashColor(tag)))
	return style.Render("[" + tag + "]")
}

// FrecencyIndicator renders a visual frecency heat block.
func FrecencyIndicator(score float64) string {
	var color string
	switch {
	case score >= 20:
		color = colorSuccess // hot
	case score >= 5:
		color = colorWarning // warm
	case score >= 1:
		color = colorAccent // cool
	default:
		color = colorDark // cold
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render("██")
}
