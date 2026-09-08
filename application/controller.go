package application

import (
	"fmt"
	"image"
	"time"

	"puzzle/core"
	"puzzle/session"
)

// Direction identifies a slider move direction.
type Direction int

const (
	// DirectionUp represents an upward move.
	DirectionUp Direction = iota
	// DirectionDown represents a downward move.
	DirectionDown
	// DirectionLeft represents a leftward move.
	DirectionLeft
	// DirectionRight represents a rightward move.
	DirectionRight
)

// Phase identifies the current application state.
type Phase int

const (
	// PhasePlaying indicates the game is in progress.
	PhasePlaying Phase = iota
	// PhasePaused indicates the game is currently paused.
	PhasePaused
	// PhaseChoosingImage indicates the player is selecting a new image.
	PhaseChoosingImage
	// PhaseWon indicates the player has completed the puzzle.
	PhaseWon
)

// State is the read-only rendering state exposed by the controller.
type State struct {
	Rows         int
	Cols         int
	Table        [][]int
	Tiles        []image.Image
	Image        image.Image
	Size         image.Point
	TSize        image.Point
	Mode         core.GameType
	MoveCount    int
	Elapsed      time.Duration
	Phase        Phase
	SelectedRow  int
	SelectedCol  int
	HasSelection bool
	InvalidRow   int
	InvalidCol   int
	HasInvalid   bool
}

// Controller owns gameplay operations that do not depend on a GUI toolkit.
type Controller struct {
	session *session.Session
	play    *core.Play
	phase   Phase

	selectedRow  int
	selectedCol  int
	selected     bool
	invalidRow   int
	invalidCol   int
	invalid      bool
	invalidUntil time.Time

	startedAt    time.Time
	elapsed      time.Duration
	timerStarted bool
	timerRunning bool
}

// NewController creates a controller for an existing puzzle session.
func NewController(puzzleSession *session.Session) *Controller {
	return &Controller{
		session: puzzleSession,
		play:    puzzleSession.Play(),
		phase:   PhasePlaying,
	}
}

// State returns a snapshot for frontend rendering.
func (c *Controller) State() State {
	invalid := c.invalid && time.Now().Before(c.invalidUntil)
	if c.invalid && !invalid {
		c.invalid = false
	}

	return State{
		Rows:         c.play.Rows,
		Cols:         c.play.Cols,
		Table:        cloneTable(c.play.Table),
		Tiles:        append([]image.Image(nil), c.play.Tiles...),
		Image:        c.play.Image,
		Size:         c.play.Size,
		TSize:        c.play.TSize,
		Mode:         c.play.Mode,
		MoveCount:    c.play.MoveCount,
		Elapsed:      c.Elapsed(),
		Phase:        c.phase,
		SelectedRow:  c.selectedRow,
		SelectedCol:  c.selectedCol,
		HasSelection: c.selected,
		InvalidRow:   c.invalidRow,
		InvalidCol:   c.invalidCol,
		HasInvalid:   invalid,
	}
}

// Images returns the available image paths in catalog order.
func (c *Controller) Images() []string {
	return c.session.Images()
}

// ImagePath returns the current image path.
func (c *Controller) ImagePath() string {
	return c.session.ImagePath()
}

// ImageIndex returns the current image's catalog index.
func (c *Controller) ImageIndex() int {
	return c.session.ImageIndex()
}

// ImageCount returns the number of available images.
func (c *Controller) ImageCount() int {
	return c.session.ImageCount()
}

// Phase returns the current application phase.
func (c *Controller) Phase() Phase {
	return c.phase
}

// Replay starts a fresh puzzle using the current image.
func (c *Controller) Replay() error {
	if err := c.session.Replay(); err != nil {
		return err
	}
	c.resetAfterSessionAction()
	return nil
}

// Next starts a fresh puzzle using the next cataloged image.
func (c *Controller) Next() error {
	if err := c.session.Next(); err != nil {
		return err
	}
	c.resetAfterSessionAction()
	return nil
}

// SelectImage starts a fresh puzzle using a catalog image by index.
func (c *Controller) SelectImage(index int) error {
	images := c.session.Images()
	if index < 0 || index >= len(images) {
		return fmt.Errorf("image selection out of bounds")
	}
	if err := c.session.Select(images[index]); err != nil {
		return err
	}
	c.resetAfterSessionAction()
	return nil
}

// Pause stops the timer and prevents elapsed time from advancing.
func (c *Controller) Pause() {
	if c.phase == PhasePlaying {
		c.phase = PhasePaused
	}
	c.stopTimer()
}

// Resume restarts the timer if the player has already made a move.
func (c *Controller) Resume() {
	if c.phase != PhasePaused {
		return
	}
	c.phase = PhasePlaying
	if c.timerStarted && !c.timerRunning {
		c.startedAt = time.Now()
		c.timerRunning = true
	}
}

// Move applies a keyboard or swipe move in slider mode.
func (c *Controller) Move(direction Direction) error {
	if c.phase != PhasePlaying || c.play.Mode == core.ClassicMode {
		return nil
	}

	previousCount := c.play.MoveCount
	var err error
	switch direction {
	case DirectionUp:
		err = c.play.Up()
	case DirectionDown:
		err = c.play.Down()
	case DirectionLeft:
		err = c.play.Left()
	case DirectionRight:
		err = c.play.Right()
	default:
		return fmt.Errorf("unknown move direction %d", direction)
	}
	c.RecordMove(previousCount, err)
	c.updateWinState()
	return err
}

// SelectSliderTile moves a selected tile into the empty slot.
func (c *Controller) SelectSliderTile(row, col int) error {
	if c.phase != PhasePlaying {
		return nil
	}
	previousCount := c.play.MoveCount
	err := c.play.SwapWithEmpty(row, col)
	c.RecordMove(previousCount, err)
	c.updateWinState()
	if err != nil {
		c.invalidRow = row
		c.invalidCol = col
		c.invalid = true
		c.invalidUntil = time.Now().Add(250 * time.Millisecond)
	}
	return err
}

// SwapClassicTiles swaps two tiles in classic mode.
func (c *Controller) SwapClassicTiles(srcRow, srcCol, dstRow, dstCol int) error {
	if c.phase != PhasePlaying {
		return nil
	}
	previousCount := c.play.MoveCount
	err := c.play.SwapTiles(srcRow, srcCol, dstRow, dstCol)
	c.RecordMove(previousCount, err)
	c.updateWinState()
	return err
}

// SelectClassicTile applies classic-mode selection semantics.
func (c *Controller) SelectClassicTile(row, col int) error {
	if c.phase != PhasePlaying || c.play.Mode != core.ClassicMode {
		return nil
	}
	if !c.selected {
		c.selectedRow = row
		c.selectedCol = col
		c.selected = true
		return nil
	}
	if c.selectedRow == row && c.selectedCol == col {
		c.selected = false
		return nil
	}
	err := c.SwapClassicTiles(c.selectedRow, c.selectedCol, row, col)
	if err == nil {
		c.selected = false
	}
	return err
}

// Selection returns the selected classic-mode tile, if any.
func (c *Controller) Selection() (row, col int, ok bool) {
	return c.selectedRow, c.selectedCol, c.selected
}

// InvalidSelection returns the last invalid slider tile, if feedback is active.
func (c *Controller) InvalidSelection() (row, col int, ok bool) {
	if c.invalid && !time.Now().Before(c.invalidUntil) {
		c.invalid = false
	}
	return c.invalidRow, c.invalidCol, c.invalid
}

func cloneTable(table [][]int) [][]int {
	clone := make([][]int, len(table))
	for row, values := range table {
		clone[row] = append([]int(nil), values...)
	}
	return clone
}

// OpenImagePicker enters image selection from the pause phase.
func (c *Controller) OpenImagePicker() {
	if c.phase == PhasePaused {
		c.phase = PhaseChoosingImage
	}
}

// CloseImagePicker returns from image selection to the pause phase.
func (c *Controller) CloseImagePicker() {
	if c.phase == PhaseChoosingImage {
		c.phase = PhasePaused
	}
}

// RecordMove starts the timer after a successful move.
func (c *Controller) RecordMove(previousCount int, err error) {
	if err == nil && c.play.MoveCount > previousCount && !c.timerStarted {
		c.startedAt = time.Now()
		c.timerStarted = true
		c.timerRunning = true
	}
}

// TimerStarted reports whether gameplay has begun.
func (c *Controller) TimerStarted() bool {
	return c.timerStarted
}

// Elapsed returns the current gameplay duration.
func (c *Controller) Elapsed() time.Duration {
	if c.timerRunning {
		return c.elapsed + time.Since(c.startedAt)
	}
	return c.elapsed
}

// StopTimer stops the timer, preserving the elapsed duration.
func (c *Controller) StopTimer() {
	c.stopTimer()
}

func (c *Controller) stopTimer() {
	if c.timerRunning {
		c.elapsed = c.Elapsed()
		c.timerRunning = false
	}
}

func (c *Controller) resetAfterSessionAction() {
	c.play = c.session.Play()
	c.phase = PhasePlaying
	c.selected = false
	c.invalid = false
	c.invalidUntil = time.Time{}
	c.startedAt = time.Time{}
	c.elapsed = 0
	c.timerStarted = false
	c.timerRunning = false
}

func (c *Controller) updateWinState() {
	if c.play.IsWin() {
		c.stopTimer()
		c.phase = PhaseWon
	}
}
