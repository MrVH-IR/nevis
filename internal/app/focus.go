package app

type Focus uint8

const (
	FocusEditor Focus = iota
	FocusExplorer
)

func (f Focus) Toggle() Focus {

	switch f {
	case FocusEditor:
		return FocusExplorer
	default:
		return FocusEditor
	}
}
