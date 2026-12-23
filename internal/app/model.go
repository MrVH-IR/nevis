package app

import (
	"nevis/internal/ui"

	tea "charm.land/bubbletea/v2"
)

type Model struct {
	width  int
	height int
	focus  Focus
}

func NewModel() Model {
	return Model{focus: FocusEditor}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab", "shift+tab":
			m.focus = m.focus.Toggle()
		}
	}

	return m, nil
}

func (m Model) View() tea.View {
	view := tea.NewView(ui.RenderLayout(m.width, m.height, m.focus == FocusEditor, m.focus == FocusExplorer))

	view.AltScreen = true

	return view
}
