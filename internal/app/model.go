package app

import (
	"fmt"
	filesystem "nevis/internal/explorer"
	"nevis/internal/storage"
	"nevis/internal/ui"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
)

type Model struct {
	width               int
	height              int
	focus               Focus
	selectedIndex       int
	navigator           *filesystem.Navigator
	entries             []filesystem.Entry
	statusMessage       string
	openedFilePath      string
	openedFileContent   []byte
	lastMouseClickAt    time.Time
	lastMouseClickIndex int
	showHiddenFiles     bool
}

const doubleClickThreshold = 400 * time.Millisecond

func NewModel() (Model, error) {
	currentDir, err := os.Getwd()
	if err != nil {
		return Model{}, fmt.Errorf("get working directory: %w", err)
	}
	navigator, err := filesystem.NewNavigator(currentDir)
	if err != nil {
		return Model{}, fmt.Errorf("initialize explorer: %w", err)
	}

	model := Model{
		focus:           FocusEditor,
		navigator:       navigator,
		showHiddenFiles: false,
		statusMessage:   "Ready",
	}
	entries, err := filesystem.ReadDirWithOptions(navigator.CurrentDir(), filesystem.ReadDirOptions{ShowHidden: model.showHiddenFiles})
	if err != nil {
		return Model{}, fmt.Errorf("read initial directory: %w", err)
	}
	return Model{
		focus:         FocusEditor,
		navigator:     navigator,
		entries:       entries,
		statusMessage: "Ready",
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
		case "up":
			if m.focus == FocusExplorer && m.selectedIndex > 0 {
				m.selectedIndex--
			}
		case "down":
			if m.focus == FocusExplorer && m.selectedIndex < len(m.entries)-1 {
				m.selectedIndex++
			}
		case "enter":
			m.openSelectedItem()
		}
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			// m.selectExplorerEntry(msg)
			m.handleMouseClick(msg, time.Now())
		}
	}

	return m, nil
}

func (m Model) View() tea.View {
	view := tea.NewView(ui.RenderLayout(
		m.width,
		m.height,
		ui.LayoutState{
			EditorFocused:   m.focus == FocusEditor,
			ExplorerFocused: m.focus == FocusExplorer,
			CurrentDir:      m.navigator.CurrentDir(),
			Entries:         m.entries,
			SelectedIndex:   m.selectedIndex,
			StatusMessage:   m.statusMessage,
		},
	))

	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion

	return view
}

func (m *Model) openSelectedDirectory() {
	if m.focus != FocusExplorer {
		return
	}

	if m.selectedIndex < 0 || m.selectedIndex >= len(m.entries) {
		return
	}

	selected := m.entries[m.selectedIndex]

	if !selected.IsDir {
		return
	}

	/*
	   Work on a temporary navigator to avoid changing the current
	   directory if reading the destination directory fails.
	*/

	nextNavigator, err := filesystem.NewNavigator(m.navigator.CurrentDir())

	if err != nil {
		m.statusMessage = err.Error()
		return
	}

	if selected.Name == ".." {
		err = nextNavigator.GoUp()
	} else {
		err = nextNavigator.Enter(selected)
	}

	if err != nil {
		m.statusMessage = err.Error()
		return
	}

	nextEntries, err := filesystem.ReadDirWithOptions(nextNavigator.CurrentDir(), filesystem.ReadDirOptions{ShowHidden: m.showHiddenFiles})
	if err != nil {
		m.statusMessage = err.Error()
		return
	}

	// Commit navigator only After everything succeeds.
	m.navigator = nextNavigator
	m.entries = nextEntries
	m.selectedIndex = 0
	m.statusMessage = "Ready"
}

func (m *Model) openSelectedItem() {
	if m.focus != FocusExplorer {
		return
	}

	if m.selectedIndex < 0 || m.selectedIndex >= len(m.entries) {
		return
	}

	selected := m.entries[m.selectedIndex]

	if selected.IsDir {
		m.openSelectedDirectory()
		return
	}

	content, err := storage.ReadFile(selected.Path)
	if err != nil {
		m.statusMessage = err.Error()
		return
	}

	m.openedFilePath = selected.Path
	m.openedFileContent = content
	m.statusMessage = "Opened: " + selected.Name
}

func (m *Model) selectExplorerEntry(msg tea.MouseClickMsg) (int, bool) {
	explorerWidth := min(28, max(18, m.width/4))

	if msg.X < 0 || msg.X >= explorerWidth {
		return -1, false
	}

	m.focus = FocusExplorer

	index := msg.Y - 2

	if index < 0 || index >= len(m.entries) {
		return -1, false
	}

	m.selectedIndex = index

	return index, true
}

func (m *Model) handleMouseClick(msg tea.MouseClickMsg, now time.Time) {
	index, ok := m.selectExplorerEntry(msg)
	if !ok {
		m.lastMouseClickAt = now
		return
	}

	elapsed := now.Sub(m.lastMouseClickAt)

	isDoubleClick := m.lastMouseClickIndex == index && !m.lastMouseClickAt.IsZero() && elapsed >= 0 && elapsed <= doubleClickThreshold

	if isDoubleClick {
		m.lastMouseClickAt = time.Time{}
		m.openSelectedItem()
		return
	}

	m.lastMouseClickAt = now
	m.lastMouseClickIndex = index
}
