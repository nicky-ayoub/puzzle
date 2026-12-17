package session

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"puzzle/core"
)

func TestReplayAndNextReplaceCurrentPlay(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"one.png", "two.png"} {
		file, err := os.Create(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 30, 30))); err != nil {
			file.Close()
			t.Fatal(err)
		}
		file.Close()
	}

	current := filepath.Join(directory, "one.png")
	game, err := New(current, directory, 3, 3, core.ClassicMode)
	if err != nil {
		t.Fatal(err)
	}
	if err := game.Next(); err != nil {
		t.Fatal(err)
	}
	if filepath.Base(game.ImagePath()) != "two.png" {
		t.Fatalf("ImagePath() = %q, want two.png", game.ImagePath())
	}
	if err := game.Replay(); err != nil {
		t.Fatal(err)
	}
	if filepath.Base(game.ImagePath()) != "two.png" {
		t.Fatalf("Replay changed image to %q", game.ImagePath())
	}
}

func TestNewUsesFirstCatalogImageWhenPathIsEmpty(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"z.png", "a.png"} {
		file, err := os.Create(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 30, 30))); err != nil {
			file.Close()
			t.Fatal(err)
		}
		file.Close()
	}

	game, err := New("", directory, 3, 3, core.ClassicMode)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(game.ImagePath()) != "a.png" {
		t.Fatalf("ImagePath() = %q, want a.png", game.ImagePath())
	}
}

func TestSelectStartsFreshPuzzleFromCatalog(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"one.png", "two.png"} {
		file, err := os.Create(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 30, 30))); err != nil {
			file.Close()
			t.Fatal(err)
		}
		file.Close()
	}

	game, err := New(filepath.Join(directory, "one.png"), directory, 3, 3, core.SliderMode)
	if err != nil {
		t.Fatal(err)
	}
	if err := game.Select(filepath.Join(directory, "two.png")); err != nil {
		t.Fatal(err)
	}
	if filepath.Base(game.ImagePath()) != "two.png" {
		t.Fatalf("ImagePath() = %q, want two.png", game.ImagePath())
	}
	if game.Play().MoveCount != 0 {
		t.Fatalf("MoveCount() = %d, want 0", game.Play().MoveCount)
	}

	if err := game.Select(filepath.Join(directory, "missing.png")); err == nil {
		t.Fatal("Select() accepted an image outside the catalog")
	}
}

func TestRotateModeSurvivesSessionActions(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"one.png", "two.png"} {
		file, err := os.Create(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 30, 30))); err != nil {
			file.Close()
			t.Fatal(err)
		}
		file.Close()
	}

	game, err := New(filepath.Join(directory, "one.png"), directory, 3, 3, core.RotateMode)
	if err != nil {
		t.Fatal(err)
	}
	if game.Play().Mode != core.RotateMode || len(game.Play().Rotations) != 3 {
		t.Fatalf("New() rotate state = mode %q, rotations %dx%d",
			game.Play().Mode, len(game.Play().Rotations), len(game.Play().Rotations[0]))
	}

	if err := game.SetBoardSize(4, 4); err != nil {
		t.Fatal(err)
	}
	if game.Play().Mode != core.RotateMode || len(game.Play().Rotations) != 4 {
		t.Fatalf("SetBoardSize rotate state = mode %q, rotations %dx%d",
			game.Play().Mode, len(game.Play().Rotations), len(game.Play().Rotations[0]))
	}

	if err := game.Next(); err != nil {
		t.Fatal(err)
	}
	if game.Play().Mode != core.RotateMode || len(game.Play().Rotations) != 4 {
		t.Fatalf("Next rotate state = mode %q, rotations %dx%d",
			game.Play().Mode, len(game.Play().Rotations), len(game.Play().Rotations[0]))
	}
}
