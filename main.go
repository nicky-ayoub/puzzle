// Package main provides the entry point for the puzzle game application, handling command-line arguments and initializing the game UI.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"puzzle/core"
	"puzzle/view/ui"
)

func resolveBoardSize() (string, string, int, int, string, string, error) {
	imagePath := flag.String("image", "assets/one.png", "path to the image file")
	imageDir := flag.String("image-dir", "assets", "folder containing images for Next image")
	rows := flag.Int("rows", 5, "board rows (3..15)")
	cols := flag.Int("cols", 5, "board cols (3..15)")
	size := flag.Int("size", 0, "square board size (3..15) - overrides rows and cols when > 0")
	gameType := flag.String("game", "slider", "game type: slider or classic")
	scaleMode := flag.String("scale", "fit", "image scaling: fit, width, height, or none")
	flag.Parse()

	if *size > 0 {
		*rows = *size
		*cols = *size
	}

	if v := os.Getenv("PUZZLE_ROWS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return "", "", 0, 0, "", "", fmt.Errorf("PUZZLE_ROWS must be an integer: %w", err)
		}
		*rows = n
	}
	if v := os.Getenv("PUZZLE_COLS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return "", "", 0, 0, "", "", fmt.Errorf("PUZZLE_COLS must be an integer: %w", err)
		}
		*cols = n
	}
	if v := os.Getenv("PUZZLE_SIZE"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return "", "", 0, 0, "", "", fmt.Errorf("PUZZLE_SIZE must be an integer: %w", err)
		}
		*rows = n
		*cols = n
	}
	if v := os.Getenv("PUZZLE_GAME"); v != "" {
		*gameType = v
	}
	if v := os.Getenv("PUZZLE_SCALE"); v != "" {
		*scaleMode = v
	}
	if v := os.Getenv("PUZZLE_IMAGE_DIR"); v != "" {
		*imageDir = v
	}

	return *imagePath, *imageDir, *rows, *cols, *gameType, *scaleMode, nil
}

func main() {
	imagePath, imageDir, rows, cols, gameType, scaleMode, err := resolveBoardSize()
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid board size: %v\n", err)
		os.Exit(1)
	}

	mode, err := core.NormalizeGameType(gameType)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid game type: %v\n", err)
		os.Exit(1)
	}

	u, err := ui.NewUIWithGameAndScaleAndImageDir(imagePath, rows, cols, mode, scaleMode, imageDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize puzzle: %v\n", err)
		os.Exit(1)
	}
	u.Render()
}
