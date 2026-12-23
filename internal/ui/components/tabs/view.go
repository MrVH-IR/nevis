package tabs

import "charm.land/lipgloss/v2"

func Render(width int, height int, bold bool) string {
	return lipgloss.NewStyle().Width(width).Height(height).Bold(bold).Render("TABS")
}
