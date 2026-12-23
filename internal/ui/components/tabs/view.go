package tabs

import "charm.land/lipgloss/v2"

func Render(width int, height int) string {
	return lipgloss.NewStyle().Width(width).Height(height).Bold(true).Render("TABS")
}
