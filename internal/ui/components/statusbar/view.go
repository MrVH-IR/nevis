package statusbar

import "charm.land/lipgloss/v2"

func Render(width int, bold bool) string {
	return lipgloss.NewStyle().Width(width).Bold(bold).Render(" Nevis | Ready")
}
