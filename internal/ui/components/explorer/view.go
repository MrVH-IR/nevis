package explorer

import "charm.land/lipgloss/v2"

func Render(width, height int) string {
	content := lipgloss.NewStyle().
		Bold(true).
		Render("EXPLORER") +
		"\n\nFile browser"

	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		Render(content)
}
