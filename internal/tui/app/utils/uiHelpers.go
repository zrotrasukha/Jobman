package utils

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

func RenderCard(state, msg string, width int) string {
	var title string
	var borderColor color.Color
	switch state {
	case "success":
		title = "✓ Success"
		borderColor = lipgloss.ANSIColor(32)
	case "error":
		title = "✗ Error"
		borderColor = lipgloss.ANSIColor(31)
	default:
		title = "⏳ Working"
		borderColor = lipgloss.ANSIColor(36)
	}

	cardWidth := 60
	if width > 0 && width < cardWidth+4 {
		cardWidth = width - 4
	}

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(borderColor)

	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(1, 2).
		Width(width)

	content := titleStyle.Render(title) + "\n\n" + msg
	return cardStyle.Render(content) + "\n"
}
