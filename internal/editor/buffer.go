package editor

import "strings"

type Buffer struct {
	lines [][]rune
}

func NewBuffer() *Buffer {
	return &Buffer{
		lines: [][]rune{{}},
	}
}

func (b *Buffer) LineCount() int {
	return len(b.lines)
}

// GetLine Returns the Content of a Line, True indicates The requested Line Exists
func (b *Buffer) GetLine(index int) (string, bool) {
	if index < 0 || index >= len(b.lines) {
		return "", false
	}

	return string(b.lines[index]), true
}

// NewBufferFromString creates a buffer from multiline text.
func NewBufferFromString(content string) *Buffer {
	lines := strings.Split(content, "\n")

	bufferLines := make([][]rune, len(lines))

	for i, line := range lines {
		bufferLines[i] = []rune(line)
	}

	return &Buffer{
		lines: bufferLines,
	}
}
