package explorer

import (
	"fmt"
	"os"
	"path/filepath"
)

type Navigator struct {
	currentDir string
}

func NewNavigator(path string) (*Navigator, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve directory path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("access directory %q: %w", absPath, err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", absPath)
	}

	return &Navigator{currentDir: absPath}, nil
}

func (n *Navigator) CurrentDir() string {
	return n.currentDir
}

func (n *Navigator) Enter(entry Entry) error {
	if !entry.IsDir {
		return fmt.Errorf("%q is not a directory", entry.Path)
	}

	absPath, err := filepath.Abs(entry.Path)
	if err != nil {
		return fmt.Errorf("resolve directory path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("access directory %q: %w", absPath, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", absPath)
	}

	n.currentDir = absPath
	return nil
}

func (n *Navigator) GoUp() error {
	parentDir := filepath.Dir(n.currentDir)

	if parentDir == n.currentDir {
		return nil
	}

	info, err := os.Stat(n.currentDir)
	if err != nil {
		return fmt.Errorf("access directory %q: %w", n.currentDir, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", n.currentDir)
	}

	n.currentDir = parentDir
	return nil
}
