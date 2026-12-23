package app

import "testing"

func TestFocusToggle(t *testing.T) {
	tests := []struct {
		name string
		from Focus
		want Focus
	}{
		{
			name: "editor to explorer",
			from: FocusEditor,
			want: FocusExplorer,
		},
		{
			name: "explorer to editor",
			from: FocusExplorer,
			want: FocusEditor,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.Toggle(); got != tt.want {
				t.Errorf("Toggle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewModelInitialFocus(t *testing.T) {
	model, err := NewModel()
	if err != nil {
		t.Fatal(err)
	}
	if model.focus != FocusEditor {
		t.Errorf("initial focus = %v, want %v", model.focus, FocusEditor)
	}
}
