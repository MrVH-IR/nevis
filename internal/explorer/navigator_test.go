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

func TestEnterSymlinkToDirectory(t *testing.T) {
	tempDir := t.TempDir()

	targetDir := filepath.Join(tempDir, "target")
	if err := os.Mkdir(targetDir, 0755); err != nil {
		t.Fatal(err)
	}

	linkPath := filepath.Join(tempDir, "directory-link")
	if err := os.Symlink(targetDir, linkPath); err != nil {
		t.Skipf("symlink is not supported: %v", err)
	}

	navigator, err := NewNavigator(tempDir)
	if err != nil {
		t.Fatal(err)
	}

	entry := Entry{
		Name:      "directory-link",
		Path:      linkPath,
		IsDir:     true,
		IsSymlink: true,
	}

	if err := navigator.Enter(entry); err != nil {
		t.Fatalf("expected to enter symlink directory: %v", err)
	}

	if navigator.CurrentDir() != linkPath {
		t.Errorf("expected current directory %q, got %q",
			linkPath, navigator.CurrentDir())
	}

	if err := navigator.GoUp(); err != nil {
		t.Fatalf("expected to go up from symlink directory: %v", err)
	}

	if navigator.CurrentDir() != tempDir {
		t.Errorf("expected parent directory %q, got %q",
			tempDir, navigator.CurrentDir())
	}
}

func TestEnterBrokenSymlink(t *testing.T) {
	tempDir := t.TempDir()

	linkPath := filepath.Join(tempDir, "broken-link")
	if err := os.Symlink(filepath.Join(tempDir, "missing"), linkPath); err != nil {
		t.Skipf("symlink is not supported: %v", err)
	}

	navigator, err := NewNavigator(tempDir)
	if err != nil {
		t.Fatal(err)
	}

	entry := Entry{
		Name:      "broken-link",
		Path:      linkPath,
		IsDir:     false,
		IsSymlink: true,
	}

	if err := navigator.Enter(entry); err == nil {
		t.Fatal("expected error when entering broken symlink")
	}

	if navigator.CurrentDir() != tempDir {
		t.Errorf("navigator directory changed unexpectedly: got %q",
			navigator.CurrentDir())
	}
}
