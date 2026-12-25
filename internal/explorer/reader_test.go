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
