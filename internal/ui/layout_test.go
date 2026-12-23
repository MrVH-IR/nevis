package ui

import (
	filesystem "nevis/internal/explorer"
	"os"
	"strings"
	"testing"
)

func TestRenderLayout(t *testing.T) {
	entries := []filesystem.Entry{
		{Name: "cmd", IsDir: true},
		{Name: "internal", IsDir: true},
		{Name: "main.go", IsDir: false},
	}

	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	got := RenderLayout(120, 40, true, true, currentDir, entries)

	expected := []string{
		"EXPLORER",
		"TABS",
		"EDITOR",
		"Welcome to Nevis.",
		"Nevis | Ready",
	}

	for _, value := range expected {
		if !strings.Contains(got, value) {
			t.Errorf("layout does not contain %q", value)
		}
	}
}

func TestRenderLayoutWithoutTerminalSize(t *testing.T) {
	entries := []filesystem.Entry{
		{Name: "cmd", IsDir: true},
		{Name: "internal", IsDir: true},
		{Name: "main.go", IsDir: false},
	}

	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	got := RenderLayout(0, 0, true, true, currentDir, entries)

	if !strings.Contains(got, "Waiting for terminal size") {
		t.Errorf("unexpected layout: %q", got)
	}
}

func TestRenderLayoutWithSmallTerminal(t *testing.T) {
	entries := []filesystem.Entry{
		{Name: "cmd", IsDir: true},
		{Name: "internal", IsDir: true},
		{Name: "main.go", IsDir: false},
	}

	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	got := RenderLayout(30, 5, true, true, currentDir, entries)

	if got != terminalSizeTooSmallMessage {
		t.Errorf("got %q, want %q", got, terminalSizeTooSmallMessage)
	}
}

func TestRenderLayoutEditorContentIsSeparated(t *testing.T) {
	entries := []filesystem.Entry{
		{Name: "cmd", IsDir: true},
		{Name: "internal", IsDir: true},
		{Name: "main.go", IsDir: false},
	}

	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	got := RenderLayout(120, 40, true, true, currentDir, entries)
	lines := strings.Split(got, "\n")

	editorLine := -1
	contentLine := -1

	for i, line := range lines {
		if strings.Contains(line, "EDITOR") {
			editorLine = i
		}

		if strings.Contains(line, "Welcome to Nevis.") {
			contentLine = i
		}
	}

	if editorLine == -1 {
		t.Fatal("EDITOR title not found in layout")
	}

	if contentLine == -1 {
		t.Fatal("editor content not found in layout")
	}

	if contentLine <= editorLine {
		t.Errorf(
			"editor content should appear after the title: title line=%d, content line=%d",
			editorLine,
			contentLine,
		)
	}
}

func renderTestLayout(width, height int) string {
	return RenderLayout(
		width,
		height,
		true,
		true,
		"/home/user/project",
		nil,
	)
}
