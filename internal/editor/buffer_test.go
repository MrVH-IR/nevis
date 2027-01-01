package editor

import "testing"

func TestNewBuffer(t *testing.T) {
	buffer := NewBuffer()

	if buffer == nil {
		t.Fatal("NewBuffer() returned nil")
	}

	if got := buffer.LineCount(); got != 1 {
		t.Fatalf("LineCount() = %d, want 1", got)
	}

	line, ok := buffer.GetLine(0)
	if !ok {
		t.Fatal("GetLine(0) returned false")
	}

	if line != "" {
		t.Errorf("GetLine(0) = %q, want empty string", line)
	}
}

func TestGetLineInvalidIndex(t *testing.T) {
	buffer := NewBuffer()

	tests := []struct {
		name  string
		index int
	}{
		{
			name:  "negative index",
			index: -1,
		},
		{
			name:  "out of range",
			index: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line, ok := buffer.GetLine(tt.index)

			if ok {
				t.Errorf("GetLine(%d) returned true, want false", tt.index)
			}

			if line != "" {
				t.Errorf("GetLine(%d) = %q, want empty string", tt.index, line)
			}
		})
	}
}

func TestNewBufferFromString(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "empty content",
			content: "",
			want:    []string{""},
		},
		{
			name:    "single line",
			content: "Hello Nevis",
			want:    []string{"Hello Nevis"},
		},
		{
			name:    "multiple lines",
			content: "Hello\nWorld",
			want:    []string{"Hello", "World"},
		},
		{
			name:    "empty lines",
			content: "Hello\n\nWorld",
			want:    []string{"Hello", "", "World"},
		},
		{
			name:    "trailing newline",
			content: "Hello\n",
			want:    []string{"Hello", ""},
		},
		{
			name:    "unicode content",
			content: "سلام\n世界\n🚀",
			want:    []string{"سلام", "世界", "🚀"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := NewBufferFromString(tt.content)

			if got := buffer.LineCount(); got != len(tt.want) {
				t.Fatalf("LineCount() = %d, want %d", got, len(tt.want))
			}

			for i, want := range tt.want {
				got, ok := buffer.GetLine(i)

				if !ok {
					t.Fatalf("GetLine(%d) returned false", i)
				}

				if got != want {
					t.Errorf("GetLine(%d) = %q, want %q", i, got, want)
				}
			}
		})
	}
}
