package explorer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ReadDirOptions struct {
	ShowHidden bool
}

func ReadDir(path string) ([]Entry, error) {
	return ReadDirWithOptions(path, ReadDirOptions{
		ShowHidden: true,
	})
}

func ReadDirWithOptions(path string, options ReadDirOptions) ([]Entry, error) {
	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read directory: %w", err)
	}

	entries := make([]Entry, 0, len(dirEntries)+1)

	for _, entry := range dirEntries {
		name := entry.Name()

		if !options.ShowHidden && strings.HasPrefix(name, ".") {
			continue
		}

		entryPath := filepath.Join(path, name)
		isSymlink := entry.Type()&os.ModeSymlink != 0
		isDir := entry.IsDir()

		if isSymlink {
			info, err := os.Stat(entryPath)
			if err == nil {
				isDir = info.IsDir()
			}
		}

		entries = append(entries, Entry{
			Name:      name,
			Path:      entryPath,
			IsDir:     isDir,
			IsSymlink: isSymlink,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}

		return entries[i].Name < entries[j].Name
	})

	parent := Entry{
		Name:  "..",
		Path:  filepath.Dir(path),
		IsDir: true,
	}

	return append([]Entry{parent}, entries...), nil
}
