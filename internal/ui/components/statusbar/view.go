package statusbar

import "charm.land/lipgloss/v2"

func Render(width int) string {
	return lipgloss.NewStyle().Width(width).Bold(true).Render(" Nevis | Ready")
}
