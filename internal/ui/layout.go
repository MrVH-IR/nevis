package ui

import (
	"strings"

	filesystem "nevis/internal/explorer"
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

type LayoutState struct {
	EditorFocused   bool
	ExplorerFocused bool
	CurrentDir      string
	Entries         []filesystem.Entry
	SelectedIndex   int
	StatusMessage   string
}

func RenderLayout(width, height int, state LayoutState) string {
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

	explorer := explorerView.Render(
		explorerWidth,
		bodyHeight,
		state.ExplorerFocused,
		state.CurrentDir,
		state.Entries,
		state.SelectedIndex,
	)

	divider := strings.Repeat("│\n", bodyHeight-1) + "│"

	editorArea := renderEditorArea(
		editorWidth,
		editorHeight,
		state.EditorFocused,
	)

	mainArea := lipgloss.JoinHorizontal(
		lipgloss.Top,
		explorer,
		divider,
		editorArea,
	)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		mainArea,
		statusView.Render(width, state.StatusMessage),
	)
}

func renderEditorArea(width, height int, focused bool) string {
	tabs := tabsView.Render(width, 1)

	divider := lipgloss.NewStyle().
		Width(width).
		Render(strings.Repeat("─", width))

	editor := editorView.Render(
		width,
		height,
		welcomeMessage,
		focused,
	)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		tabs,
		divider,
		editor,
	)
}
