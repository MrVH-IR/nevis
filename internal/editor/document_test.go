package editor

import "testing"

func TestNewDocument(t *testing.T) {
	buffer := NewBufferFromString("Hello\nNevis")
	document := NewDocument("/tmp/test.txt", buffer)

	if document.Path() != "/tmp/test.txt" {
		t.Errorf("Path() = %q, want %q", document.Path(), "/tmp/test.txt")
	}

	if document.LineCount() != 2 {
		t.Errorf("LineCount() = %d, want 2", document.LineCount())
	}

	if document.Revision() != 0 {
		t.Errorf("Revision() = %d, want 0", document.Revision())
	}

	if document.SavedRevision() != 0 {
		t.Errorf("SavedRevision() = %d, want 0", document.SavedRevision())
	}

	if document.IsDirty() {
		t.Error("new document should not be dirty")
	}
}

func TestNewDocumentWithNilBuffer(t *testing.T) {
	document := NewDocument("", nil)

	if document.LineCount() != 1 {
		t.Errorf("LineCount() = %d, want 1", document.LineCount())
	}

	line, ok := document.GetLine(0)
	if !ok {
		t.Fatal("GetLine(0) returned false")
	}

	if line != "" {
		t.Errorf("GetLine(0) = %q, want empty string", line)
	}
}

func TestDocumentGetLine(t *testing.T) {
	document := NewDocument("", NewBufferFromString("Hello\nWorld"))

	tests := []struct {
		index int
		want  string
		ok    bool
	}{
		{index: 0, want: "Hello", ok: true},
		{index: 1, want: "World", ok: true},
		{index: -1, want: "", ok: false},
		{index: 2, want: "", ok: false},
	}

	for _, tt := range tests {
		got, ok := document.GetLine(tt.index)

		if ok != tt.ok {
			t.Errorf("GetLine(%d) ok = %v, want %v", tt.index, ok, tt.ok)
		}

		if got != tt.want {
			t.Errorf("GetLine(%d) = %q, want %q", tt.index, got, tt.want)
		}
	}
}

func TestDocumentIsValidPosition(t *testing.T) {
	document := NewDocument(
		"",
		NewBufferFromString("Hello\nسلام\n"),
	)

	tests := []struct {
		name   string
		line   int
		column int
		want   bool
	}{
		{"start of first line", 0, 0, true},
		{"middle of first line", 0, 2, true},
		{"end of first line", 0, 5, true},
		{"start of second line", 1, 0, true},
		{"unicode line", 1, 4, true},
		{"end of empty third line", 2, 0, true},
		{"negative line", -1, 0, false},
		{"line out of range", 3, 0, false},
		{"negative column", 0, -1, false},
		{"column out of range", 0, 6, false},
		{"unicode column out of range", 1, 5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := document.IsValidPosition(tt.line, tt.column)

			if got != tt.want {
				t.Errorf(
					"IsValidPosition(%d, %d) = %v, want %v",
					tt.line,
					tt.column,
					got,
					tt.want,
				)
			}
		})
	}
}
