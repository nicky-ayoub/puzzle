// Package session manages the engine-independent lifecycle of a puzzle game.
package session

import (
	"fmt"
	"path/filepath"

	"puzzle/assetloader"
	"puzzle/catalog"
	"puzzle/core"
)

// Session owns the current puzzle and the image catalog used for replay and cycling.
type Session struct {
	play      *core.Play
	catalog   *catalog.Catalog
	imagePath string
	rows      int
	cols      int
	mode      core.GameType
}

// New creates a session for the selected image and image directory.
func New(imagePath, imageDir string, rows, cols int, mode core.GameType) (*Session, error) {
	catalog, err := catalog.Load(imageDir)
	if err != nil {
		return nil, err
	}
	if imagePath == "" {
		imagePath, err = catalog.First()
		if err != nil {
			return nil, err
		}
	}
	absolutePath, err := filepath.Abs(imagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve image path %q: %w", imagePath, err)
	}
	play, err := newPlay(filepath.Clean(absolutePath), rows, cols, mode)
	if err != nil {
		return nil, err
	}
	return &Session{play: play, catalog: catalog, imagePath: filepath.Clean(absolutePath), rows: rows, cols: cols, mode: mode}, nil
}

// Play returns the current puzzle state.
func (s *Session) Play() *core.Play {
	return s.play
}

// ImagePath returns the full path of the current image.
func (s *Session) ImagePath() string {
	return s.imagePath
}

// ImageIndex returns the current image's index in the catalog.
func (s *Session) ImageIndex() int {
	return s.catalog.Index(s.imagePath)
}

// ImageCount returns the number of images in the catalog.
func (s *Session) ImageCount() int {
	return len(s.catalog.Images())
}

// Images returns the available image paths in catalog order.
func (s *Session) Images() []string {
	return s.catalog.Images()
}

// Select starts a fresh puzzle using a cataloged image.
func (s *Session) Select(path string) error {
	if s.catalog.Index(path) < 0 {
		return fmt.Errorf("image %q is not in the catalog", path)
	}
	return s.start(path)
}

// Replay starts a fresh puzzle using the current image.
func (s *Session) Replay() error {
	return s.start(s.imagePath)
}

// SetBoardSize starts a fresh puzzle with the current image and game mode at the requested size.
func (s *Session) SetBoardSize(rows, cols int) error {
	play, err := newPlay(s.imagePath, rows, cols, s.mode)
	if err != nil {
		return err
	}
	s.rows = rows
	s.cols = cols
	s.play = play
	return nil
}

// Next starts a fresh puzzle using the next cataloged image.
func (s *Session) Next() error {
	path, err := s.catalog.Next(s.imagePath)
	if err != nil {
		return err
	}
	return s.start(path)
}

func (s *Session) start(path string) error {
	play, err := newPlay(path, s.rows, s.cols, s.mode)
	if err != nil {
		return err
	}
	s.play = play
	s.imagePath = path
	return nil
}

func newPlay(path string, rows, cols int, mode core.GameType) (*core.Play, error) {
	imageSet, err := assetloader.Load(path, rows, cols)
	if err != nil {
		return nil, err
	}
	return core.NewPlay(assetloader.ImageSet{
		Image: imageSet.Image,
		Tiles: imageSet.Tiles,
		Size:  imageSet.Size,
		TSize: imageSet.TSize,
	}, rows, cols, mode)
}
