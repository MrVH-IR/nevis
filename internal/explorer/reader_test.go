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

	if len(got) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(got))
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

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	if !entries[0].IsDir {
		t.Error("expected directory to appear before file")
	}

	if entries[1].IsDir {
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

	if len(entries) != 0 {
		t.Fatalf("expected empty directory, got %d entries", len(entries))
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
