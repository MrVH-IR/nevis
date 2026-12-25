package explorer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func ReadDir(path string) ([]Entry, error) {
	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read directory: %w", err)
	}

	entries := make([]Entry, 0, len(dirEntries)+1)

	for _, entry := range dirEntries {
		entries = append(entries, Entry{
			Name:  entry.Name(),
			Path:  filepath.Join(path, entry.Name()),
			IsDir: entry.IsDir(),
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
		Path:  filepath.Join(path),
		IsDir: true,
	}

	return append([]Entry{parent}, entries...), nil
}
