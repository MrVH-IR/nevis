package app

import (
	filesystem "nevis/internal/explorer"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNewModel(t *testing.T) {
	model := newTestModel(t)

	if model.width != 0 || model.height != 0 {
		t.Errorf("initial width = %d, want 0, initial height = %d, want 0", model.width, model.height)
	}
}

func TestModelView(t *testing.T) {
	model := newTestModel(t)

	model.width = 100
	model.height = 30

	view := model.View()

	if !strings.Contains(view.Content, "Welcome to Nevis.") {
		t.Error("view does not contain welcome message")
	}
}

func TestModelUpdateWindowSize(t *testing.T) {
	model := newTestModel(t)

	update, cmd := model.Update(tea.WindowSizeMsg{
		Width:  800,
		Height: 600,
	})

	got, ok := update.(Model)
	if !ok {
		t.Errorf("got %T, want Model", update)
	}

	if got.width != 800 {
		t.Errorf("width = %d, want 120", got.width)
	}

	if got.height != 600 {
		t.Errorf("height = %d, want 40", got.height)
	}

	if cmd != nil {
		t.Errorf("unexpected command: %v", cmd)
	}
}

func TestModelViewUsesAltScreen(t *testing.T) {
	model := newTestModel(t)

	view := model.View()

	if !view.AltScreen {
		t.Error("expected AltScreen to be enabled")
	}
}

func TestModelUpdateTabTogglesFocus(t *testing.T) {
	model := newTestModel(t)

	updated, cmd := model.Update(
		tea.KeyPressMsg(tea.Key{
			Code: tea.KeyTab,
		}),
	)

	if cmd != nil {
		t.Fatal("expected no command")
	}

	updatedModel, ok := updated.(Model)
	if !ok {
		t.Fatal("expected updated model to be app.Model")
	}

	if updatedModel.focus != FocusExplorer {
		t.Fatalf("expected focus %v, got %v", FocusExplorer, updatedModel.focus)
	}

	updated, _ = updatedModel.Update(
		tea.KeyPressMsg(tea.Key{
			Code: tea.KeyTab,
		}),
	)

	updatedModel = updated.(Model)

	if updatedModel.focus != FocusEditor {
		t.Fatalf("expected focus %v, got %v", FocusEditor, updatedModel.focus)
	}
}

func newTestModel(t *testing.T) Model {
	t.Helper()

	model, err := NewModel()
	if err != nil {
		t.Fatal(err)
	}

	return model
}

func TestModelEnterSelectedDirectory(t *testing.T) {
	root := t.TempDir()
	subDir := filepath.Join(root, "subdir")

	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer

	for i, entry := range entries {
		if entry.Name == "subdir" {
			model.selectedIndex = i
			break
		}
	}

	updated, cmd := model.Update(
		tea.KeyPressMsg(tea.Key{
			Code: tea.KeyEnter,
		}),
	)

	if cmd != nil {
		t.Fatal("unexpected command")
	}

	got := updated.(Model)

	if got.navigator.CurrentDir() != subDir {
		t.Fatalf("current directory = %q, want %q",
			got.navigator.CurrentDir(), subDir)
	}

	if got.selectedIndex != 0 {
		t.Errorf("selected index = %d, want 0", got.selectedIndex)
	}

	if len(got.entries) != 1 || got.entries[0].Name != ".." {
		t.Errorf("unexpected entries: %+v", got.entries)
	}
}

func TestModelEnterParentDirectory(t *testing.T) {
	root := t.TempDir()
	subDir := filepath.Join(root, "subdir")

	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(subDir)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(subDir)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer
	model.selectedIndex = 0 // ".."

	updated, cmd := model.Update(
		tea.KeyPressMsg(tea.Key{
			Code: tea.KeyEnter,
		}),
	)

	if cmd != nil {
		t.Fatal("unexpected command")
	}

	got := updated.(Model)

	if got.navigator.CurrentDir() != root {
		t.Fatalf("current directory = %q, want %q",
			got.navigator.CurrentDir(), root)
	}

	if got.selectedIndex != 0 {
		t.Errorf("selected index = %d, want 0", got.selectedIndex)
	}
}
