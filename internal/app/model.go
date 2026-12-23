package app

import (
	"fmt"
	filesystem "nevis/internal/explorer"
	"nevis/internal/ui"
	"os"

	tea "charm.land/bubbletea/v2"
)

type Model struct {
	width     int
	height    int
	focus     Focus
	navigator *filesystem.Navigator
	entries   []filesystem.Entry
}

func NewModel() (Model, error) {
	currentDir, err := os.Getwd()
	if err != nil {
		return Model{}, fmt.Errorf("get working directory: %w", err)
	}
	navigator, err := filesystem.NewNavigator(currentDir)
	if err != nil {
		return Model{}, fmt.Errorf("initialize explorer: %w", err)
	}

	entries, err := filesystem.ReadDir(navigator.CurrentDir())
	if err != nil {
		return Model{}, fmt.Errorf("read initial directory: %w", err)
	}
	return Model{
		focus:     FocusEditor,
		navigator: navigator,
		entries:   entries,
	}, nil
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
	view := tea.NewView(ui.RenderLayout(
		m.width,
		m.height,
		m.focus == FocusEditor,
		m.focus == FocusExplorer,
		m.navigator.CurrentDir(),
		m.entries,
	))

	view.AltScreen = true

	return view
}
