// Package catalog discovers and orders puzzle image files for game frontends.
package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Catalog contains the supported image paths in deterministic order.
type Catalog struct {
	images []string
}

// Load discovers top-level PNG and JPEG files in directory.
func Load(directory string) (*Catalog, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("failed to read image directory %q: %w", directory, err)
	}

	images := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		extension := strings.ToLower(filepath.Ext(entry.Name()))
		if extension != ".png" && extension != ".jpg" && extension != ".jpeg" {
			continue
		}
		path, err := filepath.Abs(filepath.Join(directory, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("failed to resolve image path %q: %w", entry.Name(), err)
		}
		images = append(images, filepath.Clean(path))
	}
	sort.Strings(images)
	return &Catalog{images: images}, nil
}

// Images returns a copy of the catalog's image paths.
func (c *Catalog) Images() []string {
	return append([]string(nil), c.images...)
}

// First returns the first image in the catalog.
func (c *Catalog) First() (string, error) {
	if len(c.images) == 0 {
		return "", fmt.Errorf("no supported images available")
	}
	return c.images[0], nil
}

// Index returns the exact full-path index of path, or -1 when it is not cataloged.
func (c *Catalog) Index(path string) int {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return -1
	}
	absolutePath = filepath.Clean(absolutePath)
	for index, imagePath := range c.images {
		if absolutePath == imagePath {
			return index
		}
	}
	return -1
}

// Next returns the image after path, wrapping to the first image.
func (c *Catalog) Next(path string) (string, error) {
	if len(c.images) == 0 {
		return "", fmt.Errorf("no images available for next image")
	}
	index := c.Index(path) + 1
	if index < 0 || index >= len(c.images) {
		index = 0
	}
	return c.images[index], nil
}
