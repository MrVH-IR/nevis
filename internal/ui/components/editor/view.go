package editor

import "charm.land/lipgloss/v2"

func Render(width int, height int, content string) string {
	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		Render(lipgloss.NewStyle().Bold(true).Render("EDITOR") + "\n\n" + content)
}
