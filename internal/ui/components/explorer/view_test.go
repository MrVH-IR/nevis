package explorer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	filesystem "nevis/internal/explorer"

	"charm.land/lipgloss/v2"
)

func TestRender(t *testing.T) {
	entries := []filesystem.Entry{
		{Name: "cmd", IsDir: true},
		{Name: "internal", IsDir: true},
		{Name: "main.go", IsDir: false},
	}

	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	got := Render(28, 20, true, currentDir, entries, 0)

	expected := []string{
		"EXPLORER",
		filepath.Base(currentDir),
		"cmd/",
		"internal/",
		"main.go",
	}

	for _, value := range expected {
		if !strings.Contains(got, value) {
			t.Errorf("rendered explorer does not contain %q, %q", value, currentDir)
		}
	}
}

func TestRenderWithDimensions(t *testing.T) {
	const (
		width  = 28
		height = 20
	)

	got := Render(width, height, true, "/home/mrvh/Personal/go/nevis", nil, 0)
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

func TestRenderDirectorySuffix(t *testing.T) {
	got := Render(28, 20, true, "/project", []filesystem.Entry{
		{Name: "src", IsDir: true},
		{Name: "main.go", IsDir: false},
	}, 0)

	if !strings.Contains(got, "src"+string(filepath.Separator)) {
		t.Fatal("directory suffix is missing")
	}

	if !strings.Contains(got, "main.go") {
		t.Fatal("file name is missing")
	}
}

func TestRenderSelectedEntry(t *testing.T) {
	entries := []filesystem.Entry{
		{Name: "..", IsDir: true},
		{Name: "cmd", IsDir: true},
		{Name: "main.go", IsDir: false},
	}

	got := Render(28, 20, true, "/project", entries, 1)

	if !strings.Contains(got, "cmd/") {
		t.Fatal("selected entry is missing")
	}

	if !strings.Contains(got, "\x1b[7m") {
		t.Fatal("selected entry does not have reverse styling")
	}
}
