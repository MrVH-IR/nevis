package app

import (
	filesystem "nevis/internal/explorer"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestNewModel(t *testing.T) {
	model := newTestModel(t)

	if model.width != 0 || model.height != 0 {
		t.Errorf("initial width = %d, want 0, initial height = %d, want 0", model.width, model.height)
	}
}

func TestModelView(t *testing.T) {
	model := newTestModel(t)

	model.width = 100
	model.height = 30

	view := model.View()

	if !strings.Contains(view.Content, "Welcome to Nevis.") {
		t.Error("view does not contain welcome message")
	}
}

func TestModelUpdateWindowSize(t *testing.T) {
	model := newTestModel(t)

	update, cmd := model.Update(tea.WindowSizeMsg{
		Width:  800,
		Height: 600,
	})

	got, ok := update.(Model)
	if !ok {
		t.Errorf("got %T, want Model", update)
	}

	if got.width != 800 {
		t.Errorf("width = %d, want 120", got.width)
	}

	if got.height != 600 {
		t.Errorf("height = %d, want 40", got.height)
	}

	if cmd != nil {
		t.Errorf("unexpected command: %v", cmd)
	}
}

func TestModelViewUsesAltScreen(t *testing.T) {
	model := newTestModel(t)

	view := model.View()

	if !view.AltScreen {
		t.Error("expected AltScreen to be enabled")
	}

	if view.MouseMode != tea.MouseModeCellMotion {
		t.Fatal("expected mouse cell motion mode to be enabled")
	}
}

func TestModelUpdateTabTogglesFocus(t *testing.T) {
	model := newTestModel(t)

	updated, cmd := model.Update(
		tea.KeyPressMsg(tea.Key{
			Code: tea.KeyTab,
		}),
	)

	if cmd != nil {
		t.Fatal("expected no command")
	}

	updatedModel, ok := updated.(Model)
	if !ok {
		t.Fatal("expected updated model to be app.Model")
	}

	if updatedModel.focus != FocusExplorer {
		t.Fatalf("expected focus %v, got %v", FocusExplorer, updatedModel.focus)
	}

	updated, _ = updatedModel.Update(
		tea.KeyPressMsg(tea.Key{
			Code: tea.KeyTab,
		}),
	)

	updatedModel = updated.(Model)

	if updatedModel.focus != FocusEditor {
		t.Fatalf("expected focus %v, got %v", FocusEditor, updatedModel.focus)
	}
}

func newTestModel(t *testing.T) Model {
	t.Helper()

	model, err := NewModel()
	if err != nil {
		t.Fatal(err)
	}

	return model
}

func TestModelEnterSelectedDirectory(t *testing.T) {
	root := t.TempDir()
	subDir := filepath.Join(root, "subdir")

	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer

	for i, entry := range entries {
		if entry.Name == "subdir" {
			model.selectedIndex = i
			break
		}
	}

	updated, cmd := model.Update(
		tea.KeyPressMsg(tea.Key{
			Code: tea.KeyEnter,
		}),
	)

	if cmd != nil {
		t.Fatal("unexpected command")
	}

	got := updated.(Model)

	if got.navigator.CurrentDir() != subDir {
		t.Fatalf("current directory = %q, want %q",
			got.navigator.CurrentDir(), subDir)
	}

	if got.selectedIndex != 0 {
		t.Errorf("selected index = %d, want 0", got.selectedIndex)
	}

	if len(got.entries) != 1 || got.entries[0].Name != ".." {
		t.Errorf("unexpected entries: %+v", got.entries)
	}
}

func TestModelEnterParentDirectory(t *testing.T) {
	root := t.TempDir()
	subDir := filepath.Join(root, "subdir")

	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(subDir)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(subDir)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer
	model.selectedIndex = 0 // ".."

	updated, cmd := model.Update(
		tea.KeyPressMsg(tea.Key{
			Code: tea.KeyEnter,
		}),
	)

	if cmd != nil {
		t.Fatal("unexpected command")
	}

	got := updated.(Model)

	if got.navigator.CurrentDir() != root {
		t.Fatalf("current directory = %q, want %q",
			got.navigator.CurrentDir(), root)
	}

	if got.selectedIndex != 0 {
		t.Errorf("selected index = %d, want 0", got.selectedIndex)
	}
}

func TestModelOpenSelectedFile(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "hello.txt")
	want := []byte("Hello, Nevis!\n")

	if err := os.WriteFile(filePath, want, 0644); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer

	for i, entry := range entries {
		if entry.Name == "hello.txt" {
			model.selectedIndex = i
			break
		}
	}

	updated, cmd := model.Update(
		tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}),
	)

	if cmd != nil {
		t.Fatal("unexpected command")
	}

	got := updated.(Model)

	if got.openedFilePath != filePath {
		t.Errorf("openedFilePath = %q, want %q",
			got.openedFilePath, filePath)
	}

	if string(got.openedFileContent) != string(want) {
		t.Errorf("openedFileContent = %q, want %q",
			got.openedFileContent, want)
	}

	if !strings.Contains(got.statusMessage, "hello.txt") {
		t.Errorf("statusMessage = %q, want filename",
			got.statusMessage)
	}
}

func TestModelOpenEmptyFile(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "empty.txt")

	if err := os.WriteFile(filePath, nil, 0644); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer

	for i, entry := range entries {
		if entry.Name == "empty.txt" {
			model.selectedIndex = i
			break
		}
	}

	updated, _ := model.Update(
		tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}),
	)

	got := updated.(Model)

	if got.openedFilePath != filePath {
		t.Errorf("openedFilePath = %q, want %q",
			got.openedFilePath, filePath)
	}

	if len(got.openedFileContent) != 0 {
		t.Errorf("content length = %d, want 0",
			len(got.openedFileContent))
	}
}

func TestModelOpenDeletedFile(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "deleted.txt")

	if err := os.WriteFile(filePath, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer
	model.openedFilePath = "previous.txt"
	model.openedFileContent = []byte("previous content")

	for i, entry := range entries {
		if entry.Name == "deleted.txt" {
			model.selectedIndex = i
			break
		}
	}

	if err := os.Remove(filePath); err != nil {
		t.Fatal(err)
	}

	updated, _ := model.Update(
		tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}),
	)

	got := updated.(Model)

	if got.openedFilePath != "previous.txt" {
		t.Errorf("openedFilePath = %q, want previous.txt",
			got.openedFilePath)
	}

	if string(got.openedFileContent) != "previous content" {
		t.Errorf("openedFileContent = %q, want previous content",
			got.openedFileContent)
	}

	if got.statusMessage == "Ready" {
		t.Error("expected an error status message")
	}
}

func TestModelMouseSelectExplorerEntry(t *testing.T) {
	root := t.TempDir()

	if err := os.WriteFile(
		filepath.Join(root, "hello.txt"),
		[]byte("Hello"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer

	fileIndex := -1
	for i, entry := range entries {
		if entry.Name == "hello.txt" {
			fileIndex = i
			break
		}
	}

	if fileIndex == -1 {
		t.Fatal("hello.txt not found")
	}

	updated, cmd := model.Update(tea.MouseClickMsg{
		Button: tea.MouseLeft,
		X:      5,
		Y:      fileIndex + 2,
	})

	if cmd != nil {
		t.Fatal("unexpected command")
	}

	got := updated.(Model)

	if got.selectedIndex != fileIndex {
		t.Fatalf("selectedIndex = %d, want %d",
			got.selectedIndex, fileIndex)
	}
}

func TestModelMouseClickFocusesExplorer(t *testing.T) {
	model := newTestModel(t)

	model.focus = FocusEditor

	updated, cmd := model.Update(tea.MouseClickMsg{
		Button: tea.MouseLeft,
		X:      5,
		Y:      2,
	})

	if cmd != nil {
		t.Fatal("unexpected command")
	}

	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("expected app.Model, got %T", updated)
	}

	if got.focus != FocusExplorer {
		t.Fatalf("focus = %v, want %v", got.focus, FocusExplorer)
	}
}

func TestModelMouseDoubleClickOpensFile(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "hello.txt")
	want := []byte("Hello, Nevis!")

	if err := os.WriteFile(filePath, want, 0644); err != nil {
		t.Fatal(err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries

	fileIndex := -1
	for i, entry := range entries {
		if entry.Name == "hello.txt" {
			fileIndex = i
			break
		}
	}

	if fileIndex == -1 {
		t.Fatal("hello.txt not found")
	}

	click := tea.MouseClickMsg{
		Button: tea.MouseLeft,
		X:      5,
		Y:      fileIndex + 2,
	}

	start := time.Now()

	model.handleMouseClick(click, start)

	if model.openedFilePath != "" {
		t.Fatal("file should not open after first click")
	}

	model.handleMouseClick(click, start.Add(200*time.Millisecond))

	if model.openedFilePath != filePath {
		t.Fatalf("openedFilePath = %q, want %q",
			model.openedFilePath, filePath)
	}

	if string(model.openedFileContent) != string(want) {
		t.Fatalf("openedFileContent = %q, want %q",
			model.openedFileContent, want)
	}
}

func TestModelOpenSymlinkToFile(t *testing.T) {
	root := t.TempDir()

	targetPath := filepath.Join(root, "target.txt")
	linkPath := filepath.Join(root, "link.txt")
	want := []byte("Hello through symlink!\n")

	if err := os.WriteFile(targetPath, want, 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Skipf("symlink is not supported: %v", err)
	}

	model := newTestModel(t)

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	model.navigator = navigator
	model.entries = entries
	model.focus = FocusExplorer

	found := false

	for i, entry := range entries {
		if entry.Name == "link.txt" {
			model.selectedIndex = i
			found = true
			break
		}
	}

	if !found {
		t.Fatal("symlink entry not found")
	}

	updated, cmd := model.Update(
		tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}),
	)

	if cmd != nil {
		t.Fatal("unexpected command")
	}

	got := updated.(Model)

	if got.openedFilePath != linkPath {
		t.Errorf("opened file path = %q, want %q",
			got.openedFilePath, linkPath)
	}

	if string(got.openedFileContent) != string(want) {
		t.Errorf("opened content = %q, want %q",
			got.openedFileContent, want)
	}

	if got.statusMessage != "Opened: link.txt" {
		t.Errorf("status message = %q, want %q",
			got.statusMessage, "Opened: link.txt")
	}
}

func TestNewModelHidesHiddenFilesByDefault(t *testing.T) {
	root := t.TempDir()

	hiddenFile := filepath.Join(root, ".env")
	visibleFile := filepath.Join(root, "main.go")

	if err := os.WriteFile(hiddenFile, []byte("SECRET=value"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(visibleFile, []byte("package main"), 0644); err != nil {
		t.Fatal(err)
	}

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := os.Chdir(originalDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	}()

	model, err := NewModel()
	if err != nil {
		t.Fatal(err)
	}

	if model.showHiddenFiles {
		t.Fatal("showHiddenFiles = true, want false")
	}

	for _, entry := range model.entries {
		if entry.Name == ".env" {
			t.Error("hidden file .env should not be visible")
		}
	}

	found := false
	for _, entry := range model.entries {
		if entry.Name == "main.go" {
			found = true
			break
		}
	}

	if !found {
		t.Error("expected visible file main.go")
	}
}

func TestModelEnterDirectoryKeepsHiddenFilesHidden(t *testing.T) {
	root := t.TempDir()
	subDir := filepath.Join(root, "subdir")

	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(subDir, ".env"),
		[]byte("SECRET=value"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(subDir, "main.go"),
		[]byte("package main"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	navigator, err := filesystem.NewNavigator(root)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := filesystem.ReadDirWithOptions(
		root,
		filesystem.ReadDirOptions{ShowHidden: false},
	)
	if err != nil {
		t.Fatal(err)
	}

	model := Model{
		navigator: navigator,
		entries:   entries,
		focus:     FocusExplorer,
	}

	for i, entry := range model.entries {
		if entry.Name == "subdir" {
			model.selectedIndex = i
			break
		}
	}

	model.openSelectedDirectory()

	if model.navigator.CurrentDir() != subDir {
		t.Fatalf(
			"current directory = %q, want %q",
			model.navigator.CurrentDir(),
			subDir,
		)
	}

	for _, entry := range model.entries {
		if entry.Name == ".env" {
			t.Error("hidden file .env should not be visible after navigation")
		}
	}

	found := false
	for _, entry := range model.entries {
		if entry.Name == "main.go" {
			found = true
			break
		}
	}

	if !found {
		t.Error("expected visible file main.go after navigation")
	}
}
