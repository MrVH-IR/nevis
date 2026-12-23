package explorer

import "charm.land/lipgloss/v2"

func Render(width, height int, focused bool) string {
	title := lipgloss.NewStyle().
		Bold(focused).
		Render("EXPLORER")

	content := title + "\n\nFile browser"

	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		Render(content)
}
