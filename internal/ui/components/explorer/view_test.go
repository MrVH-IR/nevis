package explorer

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestRender(t *testing.T) {
	got := Render(28, 20, true)

	expected := []string{
		"EXPLORER",
		"File browser",
	}

	for _, value := range expected {
		if !strings.Contains(got, value) {
			t.Errorf("rendered explorer does not contain %q", value)
		}
	}
}

func TestRenderWithDimensions(t *testing.T) {
	const (
		width  = 28
		height = 20
	)

	got := Render(width, height, true)
	lines := strings.Split(got, "\n")

	if len(lines) < height {
		t.Errorf("rendered height = %d, want at least %d", len(lines), height)
	}

	for i, line := range lines {
		if lineWidth := lipgloss.Width(line); lineWidth > width {
			t.Errorf("line %d width = %d, exceeds %d", i, lineWidth, width)
		}
	}
}
