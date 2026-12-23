package app

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNewModel(t *testing.T) {
	model := NewModel()

	if model.width != 0 || model.height != 0 {
		t.Errorf("initial width = %d, want 0, initial height = %d, want 0", model.width, model.height)
	}
}

func TestModelUpdateWindowSize(t *testing.T) {
	model := NewModel()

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
	model := NewModel()

	view := model.View()

	if !view.AltScreen {
		t.Error("expected AltScreen to be enabled")
	}
}
