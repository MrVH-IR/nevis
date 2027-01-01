package editor

import "testing"

func TestNewCursor(t *testing.T) {
	cursor := NewCursor()

	line, column := cursor.Position()

	if line != 0 {
		t.Errorf("line = %d, want 0", line)
	}

	if column != 0 {
		t.Errorf("column = %d, want 0", column)
	}
}

func TestCursorPosition(t *testing.T) {
	cursor := Cursor{
		line:   2,
		column: 5,
	}

	line, column := cursor.Position()

	if line != 2 {
		t.Errorf("line = %d, want 2", line)
	}

	if column != 5 {
		t.Errorf("column = %d, want 5", column)
	}
}

func TestCursorSetPosition(t *testing.T) {
	cursor := NewCursor()

	if !cursor.SetPosition(2, 5) {
		t.Fatal("SetPosition(2, 5) returned false")
	}

	line, column := cursor.Position()

	if line != 2 || column != 5 {
		t.Fatalf("Position() = (%d, %d), want (2, 5)", line, column)
	}
}

func TestCursorSetPositionRejectsNegativeValues(t *testing.T) {
	tests := []struct {
		name   string
		line   int
		column int
	}{
		{
			name:   "negative line",
			line:   -1,
			column: 0,
		},
		{
			name:   "negative column",
			line:   0,
			column: -1,
		},
		{
			name:   "both negative",
			line:   -1,
			column: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cursor := NewCursor()

			if cursor.SetPosition(tt.line, tt.column) {
				t.Fatal("SetPosition() returned true, want false")
			}

			line, column := cursor.Position()

			if line != 0 || column != 0 {
				t.Fatalf(
					"Position() = (%d, %d), want (0, 0)",
					line,
					column,
				)
			}
		})
	}
}

func TestCursorSetPositionInDocument(t *testing.T) {
	document := NewDocument("", NewBufferFromString("Hello\nسلام"))
	cursor := NewCursor()

	if !cursor.SetPositionInDocument(document, 1, 4) {
		t.Fatal("SetPositionInDocument() returned false for valid position")
	}

	line, column := cursor.Position()

	if line != 1 || column != 4 {
		t.Fatalf("Position() = (%d, %d), want (1, 4)", line, column)
	}
}

func TestCursorSetPositionInDocumentRejectsInvalidPosition(t *testing.T) {
	document := NewDocument("", NewBufferFromString("Hello\nWorld"))

	cursor := NewCursor()
	cursor.SetPosition(0, 2)

	tests := []struct {
		name   string
		doc    *Document
		line   int
		column int
	}{
		{"negative line", document, -1, 0},
		{"line out of range", document, 2, 0},
		{"negative column", document, 0, -1},
		{"column out of range", document, 0, 6},
		{"nil document", nil, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if cursor.SetPositionInDocument(tt.doc, tt.line, tt.column) {
				t.Fatal("SetPositionInDocument() returned true, want false")
			}

			line, column := cursor.Position()

			if line != 0 || column != 2 {
				t.Fatalf(
					"Position() = (%d, %d), want (0, 2)",
					line,
					column,
				)
			}
		})
	}
}

func TestCursorMoveLeft(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		startLine int
		startCol  int
		wantLine  int
		wantCol   int
		wantMoved bool
	}{
		{"move within line", "Hello", 0, 3, 0, 2, true},
		{"cross to previous line", "Hello\nWorld", 1, 0, 0, 5, true},
		{"start of document", "Hello", 0, 0, 0, 0, false},
		{"unicode", "سلام", 0, 4, 0, 3, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := NewDocument("", NewBufferFromString(tt.content))
			cursor := NewCursor()
			cursor.SetPositionInDocument(document, tt.startLine, tt.startCol)

			gotMoved := cursor.MoveLeft(document)
			line, column := cursor.Position()

			if gotMoved != tt.wantMoved {
				t.Errorf("MoveLeft() = %v, want %v", gotMoved, tt.wantMoved)
			}

			if line != tt.wantLine || column != tt.wantCol {
				t.Errorf(
					"Position() = (%d, %d), want (%d, %d)",
					line, column, tt.wantLine, tt.wantCol,
				)
			}
		})
	}
}

func TestCursorMoveRight(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		startLine int
		startCol  int
		wantLine  int
		wantCol   int
		wantMoved bool
	}{
		{"move within line", "Hello", 0, 2, 0, 3, true},
		{"cross to next line", "Hello\nWorld", 0, 5, 1, 0, true},
		{"end of document", "Hello", 0, 5, 0, 5, false},
		{"unicode", "سلام", 0, 2, 0, 3, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := NewDocument("", NewBufferFromString(tt.content))
			cursor := NewCursor()
			cursor.SetPositionInDocument(document, tt.startLine, tt.startCol)

			gotMoved := cursor.MoveRight(document)
			line, column := cursor.Position()

			if gotMoved != tt.wantMoved {
				t.Errorf("MoveRight() = %v, want %v", gotMoved, tt.wantMoved)
			}

			if line != tt.wantLine || column != tt.wantCol {
				t.Errorf(
					"Position() = (%d, %d), want (%d, %d)",
					line, column, tt.wantLine, tt.wantCol,
				)
			}
		})
	}
}

func TestCursorMovementRejectsInvalidDocumentPosition(t *testing.T) {
	document := NewDocument("", NewBufferFromString("Hello"))
	cursor := NewCursor()

	cursor.SetPosition(0, 10)

	if cursor.MoveLeft(document) {
		t.Fatal("MoveLeft() should reject invalid position")
	}

	line, column := cursor.Position()
	if line != 0 || column != 10 {
		t.Fatalf("Position() = (%d, %d), want (0, 10)", line, column)
	}

	if cursor.MoveRight(nil) {
		t.Fatal("MoveRight(nil) should return false")
	}
}

func TestCursorPreferredColumn(t *testing.T) {
	cursor := NewCursor()

	cursor.SetPosition(2, 7)

	if cursor.preferredColumn != 7 {
		t.Fatalf(
			"preferredColumn = %d, want 7",
			cursor.preferredColumn,
		)
	}

	cursor.SetPosition(1, 3)

	if cursor.preferredColumn != 3 {
		t.Fatalf(
			"preferredColumn = %d, want 3",
			cursor.preferredColumn,
		)
	}
}

func TestCursorMoveDownPreservesPreferredColumn(t *testing.T) {
	document := NewDocument(
		"",
		NewBufferFromString("abcdefghij\nabc\nabcdefghij"),
	)

	cursor := NewCursor()
	cursor.SetPositionInDocument(document, 0, 8)

	if !cursor.MoveDown(document) {
		t.Fatal("first MoveDown() returned false")
	}

	line, column := cursor.Position()
	if line != 1 || column != 3 {
		t.Fatalf("Position() = (%d, %d), want (1, 3)", line, column)
	}

	if !cursor.MoveDown(document) {
		t.Fatal("second MoveDown() returned false")
	}

	line, column = cursor.Position()
	if line != 2 || column != 8 {
		t.Fatalf("Position() = (%d, %d), want (2, 8)", line, column)
	}
}

func TestCursorMoveUpPreservesPreferredColumn(t *testing.T) {
	document := NewDocument(
		"",
		NewBufferFromString("abcdefghij\nabc\nabcdefghij"),
	)

	cursor := NewCursor()
	cursor.SetPositionInDocument(document, 2, 8)

	if !cursor.MoveUp(document) {
		t.Fatal("first MoveUp() returned false")
	}

	line, column := cursor.Position()
	if line != 1 || column != 3 {
		t.Fatalf("Position() = (%d, %d), want (1, 3)", line, column)
	}

	if !cursor.MoveUp(document) {
		t.Fatal("second MoveUp() returned false")
	}

	line, column = cursor.Position()
	if line != 0 || column != 8 {
		t.Fatalf("Position() = (%d, %d), want (0, 8)", line, column)
	}
}

func TestCursorVerticalMovementBoundaries(t *testing.T) {
	document := NewDocument("", NewBufferFromString("Hello\nWorld"))
	cursor := NewCursor()

	if cursor.MoveUp(document) {
		t.Fatal("MoveUp() should fail at first line")
	}

	cursor.SetPositionInDocument(document, 1, 5)

	if cursor.MoveDown(document) {
		t.Fatal("MoveDown() should fail at last line")
	}
}
