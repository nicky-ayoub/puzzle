// Package stdout provides a standard output interface for the puzzle game.
// It allows the player to interact with the game through the terminal,
// rendering the game table and handling user input for moves.
package stdout

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"puzzle/catalog"
	"puzzle/config"
	"puzzle/core"
)

var keyMapping = map[string]string{
	"up":    "w",
	"left":  "a",
	"down":  "s",
	"right": "d",
	"quit":  "q",
}

// Stdout represents the standard output interface for the puzzle game, allowing interaction through the terminal.
type Stdout struct {
	Play *core.Play
}

// NewStdout creates a new Stdout instance with the default board size (5x5) and image "one".
func NewStdout() *Stdout {
	p, err := newDefaultPlay(config.DefaultRows, config.DefaultCols)
	if err != nil {
		panic(err)
	}
	return &Stdout{Play: p}
}

// NewStdoutWithSize creates a new Stdout instance with the specified board size and image "one".
func NewStdoutWithSize(rows, cols int) (*Stdout, error) {
	p, err := newDefaultPlay(rows, cols)
	if err != nil {
		return nil, err
	}
	return &Stdout{Play: p}, nil
}

func newDefaultPlay(rows, cols int) (*core.Play, error) {
	images, err := catalog.Load(config.DefaultImageDir)
	if err != nil {
		return nil, err
	}
	imagePath, err := images.First()
	if err != nil {
		return nil, err
	}
	return core.NewPlayWithSize(imagePath, rows, cols)
}

// Render starts the game loop, rendering the game table and handling user input until the player wins or quits.
func (s *Stdout) Render() {
	k := ""
	w := false

	for !w && !isQuit(k) {
		s.printTable()

		k = getMove()
		err := s.move(k)
		if err != nil {
			fmt.Println(err)
		}

		w = s.Play.IsWin()
	}

	if w {
		fmt.Println("You win!")
	}
}

// move processes the player's move based on the input key and updates the game state accordingly.
func (s *Stdout) move(k string) error {
	switch k {
	case keyMapping["up"]:
		return s.Play.Up()
	case keyMapping["left"]:
		return s.Play.Left()
	case keyMapping["down"]:
		return s.Play.Down()
	case keyMapping["right"]:
		return s.Play.Right()
	case keyMapping["quit"]:
		return nil
	default:
		return fmt.Errorf("Invalid key. Play again")
	}
}

// printTable renders the current state of the game table to the terminal
func (s *Stdout) printTable() {
	for _, row := range s.Play.Table {
		for _, col := range row {
			fmt.Printf("%d ", col)
		}
		fmt.Printf("\n")
	}
}

func isQuit(k string) bool {
	return keyMapping["quit"] == k
}

func getMove() string {
	reader := bufio.NewReader(os.Stdin)
	t, _ := reader.ReadString('\n')
	return strings.TrimSuffix(t, "\n")
}
