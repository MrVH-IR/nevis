package editor

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	got := Render(80, 20, "Welcome to Nevis.", true)

	expected := []string{
		"EDITOR",
		"Welcome to Nevis.",
	}

	for _, value := range expected {
		if !strings.Contains(got, value) {
			t.Errorf("rendered editor does not contain %q", value)
		}
	}
}

func TestRenderContentIsSeparatedFromTitle(t *testing.T) {
	got := Render(80, 20, "Welcome to Nevis.", true)
	lines := strings.Split(got, "\n")

	titleLine := -1
	contentLine := -1

	for i, line := range lines {
		if strings.Contains(line, "EDITOR") {
			titleLine = i
		}

		if strings.Contains(line, "Welcome to Nevis.") {
			contentLine = i
		}
	}

	if titleLine == -1 || contentLine == -1 {
		t.Fatalf("editor title or content not found:\n%s", got)
	}

	if contentLine <= titleLine {
		t.Errorf(
			"content should appear after title: title=%d, content=%d",
			titleLine,
			contentLine,
		)
	}
}
