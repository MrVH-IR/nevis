package editor

import "charm.land/lipgloss/v2"

func Render(width int, height int, content string, focused bool) string {
	title := lipgloss.NewStyle().
		Bold(focused).
		Render("EDITOR")
	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		Render(title + "\n\n" + content)
}
