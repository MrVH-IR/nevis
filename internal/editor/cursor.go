package editor

// Cursor represents a logical position inside a document.
// Line and column positions are zero-based.
type Cursor struct {
	line            int
	column          int
	preferredColumn int
}

// NewCursor creates a cursor at the beginning of a document.
func NewCursor() Cursor {
	return Cursor{}
}

// Position returns the cursor's current line and column.
func (c Cursor) Position() (line, col int) {
	return c.line, c.column
}

// SetPosition updates the cursor position.
// Negative positions are rejected.
func (c *Cursor) SetPosition(line, column int) bool {
	if line < 0 || column < 0 {
		return false
	}

	c.line = line
	c.column = column
	c.preferredColumn = column

	return true
}

// SetPositionInDocument updates the cursor position if it is valid
// within the given document.
func (c *Cursor) SetPositionInDocument(
	document *Document,
	line, column int,
) bool {
	if document == nil || !document.IsValidPosition(line, column) {
		return false
	}

	return c.SetPosition(line, column)
}

// MoveLeft moves the cursor one logical position to the left.
// It crosses to the previous line when necessary.
// Returns false if the cursor cannot move.
func (c *Cursor) MoveLeft(document *Document) bool {
	if document == nil || !document.IsValidPosition(c.line, c.column) {
		return false
	}

	if c.column > 0 {
		c.column--
		return true
	}

	if c.line == 0 {
		return false
	}

	previousLine, ok := document.GetLine(c.line - 1)
	if !ok {
		return false
	}

	c.line--
	c.column = len([]rune(previousLine))
	c.preferredColumn = c.column

	return true
}

// MoveRight moves the cursor one logical position to the right.
// It crosses to the next line when necessary.
// Returns false if the cursor cannot move.
func (c *Cursor) MoveRight(document *Document) bool {
	if document == nil || !document.IsValidPosition(c.line, c.column) {
		return false
	}

	currentLine, ok := document.GetLine(c.line)
	if !ok {
		return false
	}

	if c.column < len([]rune(currentLine)) {
		c.column++
		return true
	}

	if c.line >= document.LineCount()-1 {
		return false
	}

	c.line++
	c.column = 0
	c.preferredColumn = c.column

	return true
}

// MoveUp moves the cursor one line up while preserving its preferred column.
func (c *Cursor) MoveUp(document *Document) bool {
	if document == nil || !document.IsValidPosition(c.line, c.column) {
		return false
	}

	if c.line == 0 {
		return false
	}

	targetLine := c.line - 1
	line, ok := document.GetLine(targetLine)
	if !ok {
		return false
	}

	c.line = targetLine
	c.column = min(c.preferredColumn, len([]rune(line)))

	return true
}

// MoveDown moves the cursor one line down while preserving its preferred column.
func (c *Cursor) MoveDown(document *Document) bool {
	if document == nil || !document.IsValidPosition(c.line, c.column) {
		return false
	}

	if c.line >= document.LineCount()-1 {
		return false
	}

	targetLine := c.line + 1
	line, ok := document.GetLine(targetLine)
	if !ok {
		return false
	}

	c.line = targetLine
	c.column = min(c.preferredColumn, len([]rune(line)))

	return true
}
