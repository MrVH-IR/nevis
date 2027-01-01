package editor

// Document Represents An Editable Text Document
type Document struct {
	path          string
	buffer        *Buffer
	revision      uint64
	savedRevision uint64
}

func NewDocument(path string, buffer *Buffer) *Document {
	if buffer == nil {
		buffer = NewBuffer()
	}

	return &Document{
		path:          path,
		buffer:        buffer,
		revision:      0,
		savedRevision: 0,
	}
}

// Path returns the document's file path.
func (d *Document) Path() string {
	return d.path
}

// LineCount returns the number of lines in the document.
func (d *Document) LineCount() int {
	return d.buffer.LineCount()
}

// GetLine returns the content of a line.
func (d *Document) GetLine(index int) (string, bool) {
	return d.buffer.GetLine(index)
}

// Revision returns the current document revision.
func (d *Document) Revision() uint64 {
	return d.revision
}

// SavedRevision returns the last saved document revision.
func (d *Document) SavedRevision() uint64 {
	return d.savedRevision
}

// IsDirty reports whether the document has unsaved changes.
func (d *Document) IsDirty() bool {
	return d.revision != d.savedRevision
}

// IsValidPosition reports whether the given logical position
// is within the document boundaries.
func (d *Document) IsValidPosition(line, column int) bool {
	if line < 0 || line >= d.LineCount() {
		return false
	}

	content, ok := d.GetLine(line)
	if !ok {
		return false
	}

	return column >= 0 && column <= len([]rune(content))
}
