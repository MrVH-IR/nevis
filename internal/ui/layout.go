package ui

import (
	filesystem "nevis/internal/explorer"
	"strings"

	editorView "nevis/internal/ui/components/editor"
	explorerView "nevis/internal/ui/components/explorer"
	statusView "nevis/internal/ui/components/statusbar"
	tabsView "nevis/internal/ui/components/tabs"

	"charm.land/lipgloss/v2"
)

const (
	minimumTerminalWidth  = 40
	minimumTerminalHeight = 8
)

const (
	terminalSizeTooSmallMessage = "Nevis\nTerminal size is too small..."
	terminalSizeWaitingMessage  = "Nevis\nWaiting for terminal size..."
	welcomeMessage              = "Welcome to Nevis."
)

func RenderLayout(width, height int, editorFocused bool, explorerFocused bool, currentDir string, entries []filesystem.Entry) string {
	if width <= 0 || height <= 0 {
		return terminalSizeWaitingMessage
	}

	if width < minimumTerminalWidth || height < minimumTerminalHeight {
		return terminalSizeTooSmallMessage
	}

	explorerWidth := min(28, max(18, width/4))
	editorWidth := width - explorerWidth - 1

	bodyHeight := height - 1
	editorHeight := bodyHeight - 2

	explorer := explorerView.Render(explorerWidth, bodyHeight, explorerFocused, currentDir, entries)

	divider := strings.Repeat("│\n", bodyHeight-1) + "│"

	tabs := tabsView.Render(editorWidth, 1)

	horizontalDivider := lipgloss.NewStyle().
		Width(editorWidth).
		Render(strings.Repeat("─", editorWidth))

	editor := editorView.Render(editorWidth, editorHeight, welcomeMessage, editorFocused)

	editorArea := lipgloss.JoinVertical(
		lipgloss.Left,
		tabs,
		horizontalDivider,
		editor,
	)

	mainArea := lipgloss.JoinHorizontal(
		lipgloss.Top,
		explorer,
		divider,
		editorArea,
	)

	statusBar := statusView.Render(width)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		mainArea,
		statusBar,
	)
}
