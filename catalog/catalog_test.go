package catalog

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadDiscoversTopLevelImagesInOrder(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"z.png", "a.jpg", "b.jpeg", "ignore.txt", filepath.Join("nested", "hidden.png")} {
		if err := os.WriteFile(filepath.Join(directory, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	images, err := Load(directory)
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{
		filepath.Join(directory, "a.jpg"),
		filepath.Join(directory, "b.jpeg"),
		filepath.Join(directory, "z.png"),
	}
	for index := range expected {
		absolutePath, err := filepath.Abs(expected[index])
		if err != nil {
			t.Fatal(err)
		}
		expected[index] = filepath.Clean(absolutePath)
	}
	if !reflect.DeepEqual(images.Images(), expected) {
		t.Fatalf("Images() = %v, want %v", images.Images(), expected)
	}
}

func TestNextUsesFullPathIdentity(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"photo.png", "photo.jpg", "other.png"} {
		if err := os.WriteFile(filepath.Join(directory, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	images, err := Load(directory)
	if err != nil {
		t.Fatal(err)
	}
	pngIndex := images.Index(filepath.Join(directory, "photo.png"))
	jpgIndex := images.Index(filepath.Join(directory, "photo.jpg"))
	if pngIndex == jpgIndex {
		t.Fatalf("photo.png and photo.jpg have the same index: %d", pngIndex)
	}
	next, err := images.Next(filepath.Join(directory, "photo.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(next) != "photo.png" {
		t.Fatalf("Next() = %q, want photo.png", next)
	}
}
