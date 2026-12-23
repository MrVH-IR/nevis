package statusbar

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestRender(t *testing.T) {
	got := Render(80, true)

	if !strings.Contains(got, "Nevis | Ready") {
		t.Fatal("rendered status bar does not contain expected content")
	}
}

func TestRenderWidth(t *testing.T) {
	const width = 80

	got := Render(width, true)

	if lipgloss.Width(got) != width {
		t.Errorf("rendered width = %d, want %d", lipgloss.Width(got), width)
	}
}
