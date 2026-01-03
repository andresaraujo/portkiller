package ui

import (
	"portkiller/internal/scanner"

	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors
	colorPrimary   = lipgloss.Color("#7C3AED") // Purple
	colorSecondary = lipgloss.Color("#6366F1") // Indigo
	colorSuccess   = lipgloss.Color("#10B981") // Green
	colorWarning   = lipgloss.Color("#F59E0B") // Amber
	colorError     = lipgloss.Color("#EF4444") // Red
	colorMuted     = lipgloss.Color("#6B7280") // Gray
	colorWhite     = lipgloss.Color("#FFFFFF")
	colorBlack     = lipgloss.Color("#000000")

	// Process type colors
	colorWeb    = lipgloss.Color("#3B82F6") // Blue
	colorDB     = lipgloss.Color("#8B5CF6") // Purple
	colorDev    = lipgloss.Color("#F59E0B") // Yellow/Amber
	colorSystem = lipgloss.Color("#6B7280") // Gray

	// Styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorSecondary).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorMuted)

	selectedStyle = lipgloss.NewStyle().
			Background(colorPrimary).
			Foreground(colorWhite).
			Bold(true)

	normalRowStyle = lipgloss.NewStyle()

	altRowStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#1F2937"))

	footerStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorMuted)

	statusStyle = lipgloss.NewStyle().
			Foreground(colorSuccess)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorError)

	searchStyle = lipgloss.NewStyle().
			Foreground(colorWarning)

	confirmStyle = lipgloss.NewStyle().
			Foreground(colorWarning).
			Bold(true)
)

// TypeBadge returns a styled badge for a process type
func TypeBadge(pt scanner.ProcessType) string {
	var color lipgloss.Color
	switch pt {
	case scanner.ProcessTypeWeb:
		color = colorWeb
	case scanner.ProcessTypeDatabase:
		color = colorDB
	case scanner.ProcessTypeDev:
		color = colorDev
	case scanner.ProcessTypeSystem:
		color = colorSystem
	default:
		color = colorMuted
	}

	style := lipgloss.NewStyle().
		Foreground(color).
		Bold(true)

	return style.Render("[" + pt.String() + "]")
}
