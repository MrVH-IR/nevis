package explorer

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadDir(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, "src"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(filepath.Join(root, "tests"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Nevis"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if got[0].Name != ".." {
		t.Fatalf("expected parent entry first, got %q", got[0].Name)
	}

	if !got[0].IsDir {
		t.Error("expected parent entry to be a directory")
	}
}

func TestDirsBeforeFiles(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, "src"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "main.go"), nil, 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if entries[0].Name != ".." {
		t.Fatalf("expected parent entry first, got %q", entries[0].Name)
	}

	if !entries[1].IsDir {
		t.Error("expected directory to appear before file")
	}

	if entries[2].IsDir {
		t.Error("expected file after directory")
	}
}

func TestReadDirSortsEntriesByName(t *testing.T) {
	root := t.TempDir()

	for _, name := range []string{"z.go", "a.go", "m.go"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}

	entries, err := ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"a.go", "m.go", "z.go"}

	var got []string
	for _, entry := range entries {
		if entry.Name == ".." {
			continue
		}

		got = append(got, entry.Name)
	}

	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestReadEmptyDir(t *testing.T) {
	root := t.TempDir()

	entries, err := ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected only parent entry, got %d entries", len(entries))
	}

	if entries[0].Name != ".." {
		t.Fatalf("expected parent entry, got %q", entries[0].Name)
	}
}

func TestReadDirInvalidPath(t *testing.T) {
	_, err := ReadDir(filepath.Join(t.TempDir(), "nonexistent"))

	if err == nil {
		t.Fatal("expected error for nonexistent directory")
	}

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}
}

func TestReadDirParentEntryPath(t *testing.T) {
	dir := t.TempDir()

	entries, err := ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	want := filepath.Dir(dir)

	if entries[0].Name != ".." {
		t.Fatalf("first entry = %q, want ..", entries[0].Name)
	}

	if entries[0].Path != want {
		t.Errorf("parent path = %q, want %q", entries[0].Path, want)
	}
}

func TestReadDirWithOptionsHidesHiddenEntries(t *testing.T) {
	root := t.TempDir()

	for _, name := range []string{".env", ".config", "main.go"} {
		path := filepath.Join(root, name)

		if name == ".config" {
			if err := os.Mkdir(path, 0755); err != nil {
				t.Fatal(err)
			}
			continue
		}

		if err := os.WriteFile(path, nil, 0644); err != nil {
			t.Fatal(err)
		}
	}

	entries, err := ReadDirWithOptions(root, ReadDirOptions{
		ShowHidden: false,
	})
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"..", "main.go"}

	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name)
	}

	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestReadDirWithOptionsShowsHiddenEntries(t *testing.T) {
	root := t.TempDir()

	for _, name := range []string{".env", "main.go"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}

	entries, err := ReadDirWithOptions(root, ReadDirOptions{
		ShowHidden: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"..", ".env", "main.go"}

	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name)
	}

	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestReadDirSymlinkToDirectory(t *testing.T) {
	tempDir := t.TempDir()

	targetDir := filepath.Join(tempDir, "target")
	if err := os.Mkdir(targetDir, 0755); err != nil {
		t.Fatal(err)
	}

	linkPath := filepath.Join(tempDir, "directory-link")
	if err := os.Symlink(targetDir, linkPath); err != nil {
		t.Skipf("symlink is not supported: %v", err)
	}

	entries, err := ReadDir(tempDir)
	if err != nil {
		t.Fatal(err)
	}

	var found bool

	for _, entry := range entries {
		if entry.Name != "directory-link" {
			continue
		}

		found = true

		if !entry.IsSymlink {
			t.Error("expected symlink entry")
		}

		if !entry.IsDir {
			t.Error("expected symlink to directory to be marked as directory")
		}
	}

	if !found {
		t.Fatal("symlink entry not found")
	}
}

func TestReadDirBrokenSymlink(t *testing.T) {
	tempDir := t.TempDir()

	linkPath := filepath.Join(tempDir, "broken-link")
	if err := os.Symlink(filepath.Join(tempDir, "missing"), linkPath); err != nil {
		t.Skipf("symlink is not supported: %v", err)
	}

	entries, err := ReadDir(tempDir)
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if entry.Name != "broken-link" {
			continue
		}

		if !entry.IsSymlink {
			t.Error("expected broken symlink to be marked as symlink")
		}

		if entry.IsDir {
			t.Error("expected broken symlink not to be marked as directory")
		}

		return
	}

	t.Fatal("broken symlink entry not found")
}

func TestReadDirSymlinkToFile(t *testing.T) {
	tempDir := t.TempDir()

	targetFile := filepath.Join(tempDir, "target.txt")
	if err := os.WriteFile(targetFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	linkPath := filepath.Join(tempDir, "file-link")
	if err := os.Symlink(targetFile, linkPath); err != nil {
		t.Skipf("symlink is not supported: %v", err)
	}

	entries, err := ReadDir(tempDir)
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if entry.Name != "file-link" {
			continue
		}

		if !entry.IsSymlink {
			t.Error("expected symlink entry")
		}

		if entry.IsDir {
			t.Error("expected symlink to file not to be marked as directory")
		}

		if entry.Path != linkPath {
			t.Errorf("expected path %q, got %q", linkPath, entry.Path)
		}

		return
	}

	t.Fatal("symlink entry not found")
}
