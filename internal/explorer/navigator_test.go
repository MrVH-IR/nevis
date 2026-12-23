package explorer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewNavigator(t *testing.T) {
	root := t.TempDir()

	navigator, err := NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}

	if navigator.CurrentDir() != absRoot {
		t.Fatalf("expected %q, got %q", absRoot, navigator.CurrentDir())
	}
}

func TestNewNavigatorRejectsFile(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "main.go")

	if err := os.WriteFile(file, nil, 0644); err != nil {
		t.Fatal(err)
	}

	_, err := NewNavigator(file)
	if err == nil {
		t.Fatal("expected error for file path")
	}
}

func TestEnterDirectory(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "src")

	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}

	navigator, err := NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	err = navigator.Enter(Entry{
		Name:  "src",
		Path:  child,
		IsDir: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	absChild, err := filepath.Abs(child)
	if err != nil {
		t.Fatal(err)
	}

	if navigator.CurrentDir() != absChild {
		t.Fatalf("expected %q, got %q", absChild, navigator.CurrentDir())
	}
}

func TestEnterRejectsFile(t *testing.T) {
	root := t.TempDir()

	navigator, err := NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	err = navigator.Enter(Entry{
		Name:  "main.go",
		Path:  filepath.Join(root, "main.go"),
		IsDir: false,
	})

	if err == nil {
		t.Fatal("expected error when entering a file")
	}

	if navigator.CurrentDir() != root {
		t.Fatalf("current directory changed unexpectedly: %q", navigator.CurrentDir())
	}
}

func TestGoUp(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "src")

	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}

	navigator, err := NewNavigator(child)
	if err != nil {
		t.Fatal(err)
	}

	if err := navigator.GoUp(); err != nil {
		t.Fatal(err)
	}

	if navigator.CurrentDir() != root {
		t.Fatalf("expected %q, got %q", root, navigator.CurrentDir())
	}
}

func TestGoUpAtFilesystemRoot(t *testing.T) {
	root := string(os.PathSeparator)

	navigator, err := NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	if err := navigator.GoUp(); err != nil {
		t.Fatal(err)
	}

	if navigator.CurrentDir() != root {
		t.Fatalf("expected %q, got %q", root, navigator.CurrentDir())
	}
}
