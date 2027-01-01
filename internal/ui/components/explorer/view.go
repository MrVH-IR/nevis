package explorer

import (
	filesystem "nevis/internal/explorer"
	"path/filepath"

	"charm.land/lipgloss/v2"
)

func Render(width, height int, focused bool, currentDir string, entries []filesystem.Entry, selectedIndex int) string {
	title := lipgloss.NewStyle().
		Bold(focused).
		Render("EXPLORER")

	dir := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		Render(currentDir)

	lines := []string{
		title,
		dir,
	}

	for i, entry := range entries {
		name := entry.Name

		if entry.IsDir {
			name += string(filepath.Separator)
		}

		if focused && i == selectedIndex {
			name = lipgloss.NewStyle().Reverse(true).Render(name)
		}

		lines = append(lines, name)
	}

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		MaxHeight(height).
		Render(content)
}
