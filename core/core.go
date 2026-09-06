// Package core provides the core logic and data structures for the puzzle game.
package core

import (
	"fmt"
	"image"

	// Register JPEGimage formats
	_ "image/jpeg"
	// Register PNG image format
	_ "image/png"
	"math/rand"
	"os"
	"path/filepath"
	"strings"

	"puzzle/config"

	"github.com/golangFame/imageslicer"
)

const (
	minBoardSize = 3
	maxBoardSize = 15
)

// GameType represents the type of puzzle game, either slider or classic.
type GameType string

const (
	// SliderMode represents the sliding puzzle game mode.
	SliderMode GameType = "slider"
	// ClassicMode represents the classic puzzle game mode.
	ClassicMode GameType = "classic"
)

// NormalizeGameType converts a string representation of the game mode into a GameType value.
func NormalizeGameType(mode string) (GameType, error) {
	switch mode {
	case string(SliderMode), "":
		return SliderMode, nil
	case string(ClassicMode):
		return ClassicMode, nil
	default:
		return "", fmt.Errorf("unsupported game type %q: expected slider or classic", mode)
	}
}

// DefaultSolvedTable generates a solved table for the sliding puzzle game mode.
func DefaultSolvedTable(rows, cols int) [][]int {
	board := make([][]int, rows)
	value := 1
	for i := 0; i < rows; i++ {
		board[i] = make([]int, cols)
		for j := 0; j < cols; j++ {
			if i == rows-1 && j == cols-1 {
				board[i][j] = 0
				continue
			}
			board[i][j] = value
			value++
		}
	}
	return board
}

// DefaultClassicTable generates a solved table for the classic puzzle game mode.
func DefaultClassicTable(rows, cols int) [][]int {
	board := make([][]int, rows)
	value := 1
	for i := 0; i < rows; i++ {
		board[i] = make([]int, cols)
		for j := 0; j < cols; j++ {
			board[i][j] = value
			value++
		}
	}
	return board
}

func normalizeBoardSize(n int) (int, error) {
	if n < minBoardSize || n > maxBoardSize {
		return 0, fmt.Errorf("board size must be between %d and %d", minBoardSize, maxBoardSize)
	}
	return n, nil
}

// Play represents the state of a puzzle game, including the board, image, and game mode.
type Play struct {
	Rows      int
	Cols      int
	Table     [][]int
	Tiles     []image.Image
	Image     image.Image
	Size      image.Point
	TSize     image.Point
	EmptyRow  int
	EmptyCol  int
	Mode      GameType
	MoveCount int
}

func resolveImagePath(name string) string {
	if name == "" {
		return config.DefaultImagePath
	}
	if strings.Contains(name, "/") || filepath.Ext(name) != "" {
		return name
	}
	if _, err := os.Stat(name); err == nil {
		return name
	}
	if _, err := os.Stat("assets/" + name + ".png"); err == nil {
		return "assets/" + name + ".png"
	}
	return "assets/" + name
}

func genAssets(name string, rows, cols int) (img image.Image, tiles []image.Image, size, tsize image.Point, err error) {
	fname := resolveImagePath(name)
	img, err = imageslicer.GetImageFromPath(fname)
	if err != nil {
		return nil, nil, image.Point{}, image.Point{}, err
	}
	size = img.Bounds().Size()

	grid := imageslicer.Grid{uint(rows), uint(cols)}
	tiles = imageslicer.Slice(img, grid)
	if len(tiles) == 0 {
		return nil, nil, image.Point{}, image.Point{}, fmt.Errorf("no tiles generated for image %s", name)
	}

	tileSize := tiles[0].Bounds().Size()

	return img, tiles, size, tileSize, nil
}

// NewPlay creates a new Play instance with the default board size (minimum board size) and the specified image.
func NewPlay(s string) *Play {
	p, err := NewPlayWithSize(s, minBoardSize, minBoardSize)
	if err != nil {
		panic(err)
	}
	return p
}

// NewPlayWithSize creates a new Play instance with the specified board size and the specified image.
func NewPlayWithSize(imagePath string, rows, cols int) (*Play, error) {
	return NewPlayWithMode(imagePath, rows, cols, SliderMode)
}

// NewPlayWithMode creates a new Play instance with the specified board size, image, and game mode.
func NewPlayWithMode(imagePath string, rows, cols int, mode GameType) (*Play, error) {
	mode, err := NormalizeGameType(string(mode))
	if err != nil {
		return nil, err
	}
	rows, err = normalizeBoardSize(rows)
	if err != nil {
		return nil, err
	}
	cols, err = normalizeBoardSize(cols)
	if err != nil {
		return nil, err
	}

	var t [][]int
	var x, y int
	if mode == ClassicMode {
		t = generateClassicTable(rows, cols)
		x = -1
		y = -1
	} else {
		t, x, y = generateRandomTable(rows, cols)
	}
	img, tio, size, tsize, err := genAssets(imagePath, rows, cols)
	if err != nil {
		return nil, err
	}
	return &Play{
		Rows:     rows,
		Cols:     cols,
		Table:    t,
		Image:    img,
		Tiles:    tio,
		Size:     size,
		TSize:    tsize,
		EmptyRow: x,
		EmptyCol: y,
		Mode:     mode,
	}, nil
}

// HasEmptySlot checks if the play has an empty slot on the board.
func (p *Play) HasEmptySlot() bool {
	if p == nil || p.EmptyRow < 0 || p.EmptyCol < 0 || p.EmptyRow >= p.Rows || p.EmptyCol >= p.Cols {
		return false
	}
	return p.Table[p.EmptyRow][p.EmptyCol] == 0
}

// IsWin checks if the current board state is a winning state.
func (p *Play) IsWin() bool {
	return isSolvedBoard(p.Table, p.Mode)
}

// SwapTiles swaps the tiles at the specified source and destination positions.
func (p *Play) SwapTiles(srcRow, srcCol, dstRow, dstCol int) error {
	if srcRow < 0 || srcRow >= p.Rows || srcCol < 0 || srcCol >= p.Cols {
		return fmt.Errorf("source tile position out of bounds")
	}
	if dstRow < 0 || dstRow >= p.Rows || dstCol < 0 || dstCol >= p.Cols {
		return fmt.Errorf("destination tile position out of bounds")
	}
	if srcRow == dstRow && srcCol == dstCol {
		return nil
	}

	p.Table[srcRow][srcCol], p.Table[dstRow][dstCol] = p.Table[dstRow][dstCol], p.Table[srcRow][srcCol]
	if p.Table[srcRow][srcCol] == 0 {
		p.EmptyRow, p.EmptyCol = srcRow, srcCol
	}
	if p.Table[dstRow][dstCol] == 0 {
		p.EmptyRow, p.EmptyCol = dstRow, dstCol
	}
	p.MoveCount++
	return nil
}

// SwapWithEmpty swaps the tile at the specified position with the empty slot.
func (p *Play) SwapWithEmpty(row, col int) error {
	if row < 0 || row >= p.Rows || col < 0 || col >= p.Cols {
		return fmt.Errorf("tile position out of bounds")
	}
	if p.Table[row][col] == 0 {
		return fmt.Errorf("tile is already empty")
	}
	if !isAdjacent(p.EmptyRow, p.EmptyCol, row, col) {
		return fmt.Errorf("tile must be adjacent to the empty slot")
	}

	p.Table[p.EmptyRow][p.EmptyCol], p.Table[row][col] = p.Table[row][col], p.Table[p.EmptyRow][p.EmptyCol]
	p.EmptyRow, p.EmptyCol = row, col
	p.MoveCount++
	return nil
}

// Up moves the empty slot up by one position, swapping it with the adjacent tile.
func (p *Play) Up() error {
	if p.EmptyRow == 0 {
		return fmt.Errorf("can't move up")
	}

	p.Table[p.EmptyRow][p.EmptyCol], p.Table[p.EmptyRow-1][p.EmptyCol] = p.Table[p.EmptyRow-1][p.EmptyCol], p.Table[p.EmptyRow][p.EmptyCol]
	p.EmptyRow = p.EmptyRow - 1
	p.MoveCount++

	return nil
}

// Down moves the empty slot down by one position, swapping it with the adjacent tile.
func (p *Play) Down() error {
	if p.EmptyRow == p.Rows-1 {
		return fmt.Errorf("can't move down")
	}

	p.Table[p.EmptyRow][p.EmptyCol], p.Table[p.EmptyRow+1][p.EmptyCol] = p.Table[p.EmptyRow+1][p.EmptyCol], p.Table[p.EmptyRow][p.EmptyCol]
	p.EmptyRow = p.EmptyRow + 1
	p.MoveCount++

	return nil
}

// Left moves the empty slot left by one position, swapping it with the adjacent tile.
func (p *Play) Left() error {
	if p.EmptyCol == 0 {
		return fmt.Errorf("can't move left")
	}

	p.Table[p.EmptyRow][p.EmptyCol], p.Table[p.EmptyRow][p.EmptyCol-1] = p.Table[p.EmptyRow][p.EmptyCol-1], p.Table[p.EmptyRow][p.EmptyCol]
	p.EmptyCol = p.EmptyCol - 1
	p.MoveCount++

	return nil
}

// Right moves the empty slot right by one position, swapping it with the adjacent tile.
func (p *Play) Right() error {
	if p.EmptyCol == p.Cols-1 {
		return fmt.Errorf("can't move right")
	}

	p.Table[p.EmptyRow][p.EmptyCol], p.Table[p.EmptyRow][p.EmptyCol+1] = p.Table[p.EmptyRow][p.EmptyCol+1], p.Table[p.EmptyRow][p.EmptyCol]
	p.EmptyCol = p.EmptyCol + 1

	return nil
}

func generateClassicTable(rows, cols int) [][]int {
	t := DefaultClassicTable(rows, cols)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			x := rand.Intn(rows)
			y := rand.Intn(cols)
			t[i][j], t[x][y] = t[x][y], t[i][j]
		}
	}
	return t
}

func generateRandomTable(rows, cols int) ([][]int, int, int) {
	t := DefaultSolvedTable(rows, cols)
	xEmpty := rows - 1
	yEmpty := cols - 1

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			x := rand.Intn(rows)
			y := rand.Intn(cols)
			t[i][j], t[x][y] = t[x][y], t[i][j]
			if t[i][j] == 0 {
				xEmpty = i
				yEmpty = j
			}
			if t[x][y] == 0 {
				xEmpty = x
				yEmpty = y
			}
		}
	}

	if !solvablePuzzle(t) {
		t[rows-1][cols-1], t[rows-1][cols-2] = t[rows-1][cols-2], t[rows-1][cols-1]
		if t[rows-1][cols-1] == 0 {
			xEmpty = rows - 1
			yEmpty = cols - 1
		}
		if t[rows-1][cols-2] == 0 {
			xEmpty = rows - 1
			yEmpty = cols - 2
		}
	}

	return t, xEmpty, yEmpty
}

func solvablePuzzle(t [][]int) bool {
	values := make([]int, 0, len(t)*len(t[0]))
	for _, row := range t {
		for _, value := range row {
			if value != 0 {
				values = append(values, value)
			}
		}
	}

	inversions := 0
	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] > values[j] {
				inversions++
			}
		}
	}

	rows := len(t)
	cols := len(t[0])
	if cols%2 == 1 {
		return inversions%2 == 0
	}

	blankRowFromBottom := rows - indexOfZero(t)/cols
	return (blankRowFromBottom%2 == 0) == (inversions%2 == 1)
}

func indexOfZero(t [][]int) int {
	for i, row := range t {
		for j, value := range row {
			if value == 0 {
				return i*len(row) + j
			}
		}
	}
	return -1
}

func isSolvedBoard(t [][]int, mode GameType) bool {
	var goal [][]int
	if mode == ClassicMode {
		goal = DefaultClassicTable(len(t), len(t[0]))
	} else {
		goal = DefaultSolvedTable(len(t), len(t[0]))
	}
	for i := range t {
		for j := range t[i] {
			if t[i][j] != goal[i][j] {
				return false
			}
		}
	}
	return true
}

func isAdjacent(r1, c1, r2, c2 int) bool {
	return (r1 == r2 && (c1 == c2-1 || c1 == c2+1)) || (c1 == c2 && (r1 == r2-1 || r1 == r2+1))
}
