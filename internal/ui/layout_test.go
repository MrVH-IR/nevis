package ui

import (
	"strings"
	"testing"
)

func TestRenderLayout(t *testing.T) {
	got := RenderLayout(120, 40, true, true)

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
	got := RenderLayout(0, 0, true, true)

	if !strings.Contains(got, "Waiting for terminal size") {
		t.Errorf("unexpected layout: %q", got)
	}
}

func TestRenderLayoutWithSmallTerminal(t *testing.T) {
	got := RenderLayout(30, 5, true, true)

	if got != terminalSizeTooSmallMessage {
		t.Errorf("got %q, want %q", got, terminalSizeTooSmallMessage)
	}
}

func TestRenderLayoutEditorContentIsSeparated(t *testing.T) {
	got := RenderLayout(120, 40, true, true)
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
