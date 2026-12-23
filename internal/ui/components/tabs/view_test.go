package tabs

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestRender(t *testing.T) {
	got := Render(40, 1, true)

	if !strings.Contains(got, "TABS") {
		t.Fatal("rendered tabs does not contain TABS")
	}
}

func TestRenderDimensions(t *testing.T) {
	const (
		width  = 40
		height = 1
	)

	got := Render(width, height, true)

	if lipgloss.Width(got) > width {
		t.Errorf("rendered width = %d, exceeds %d", lipgloss.Width(got), width)
	}

	if lipgloss.Height(got) != height {
		t.Errorf("rendered height = %d, want %d", lipgloss.Height(got), height)
	}
}
