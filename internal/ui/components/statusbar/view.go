package statusbar

import "charm.land/lipgloss/v2"

func Render(width int, message string) string {
	if message == "" {
		message = "Ready"
	}
	content := "Nevis | " + message
	return lipgloss.NewStyle().Width(width).Bold(true).Render(content)
}
