// Package application provides the core gameplay logic for the puzzle game.
package application

import (
	"fmt"
	"time"

	"puzzle/core"
	"puzzle/scores"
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
	// PhaseChoosingInitialImage indicates the player is selecting the first puzzle image.
	PhaseChoosingInitialImage
	// PhaseWon indicates the player has completed the puzzle.
	PhaseWon
)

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

	timer                playTimer
	showReferencePreview bool
	scoreStore           ScoreStore
	bestMoveCount        int
	bestElapsed          time.Duration
	isPersonalBest       bool
	persistenceError     string
}

// NewController creates a controller for an existing puzzle session.
func NewController(puzzleSession *session.Session) *Controller {
	store, err := scores.Default()
	if err != nil {
		store = nil
		storeError := fmt.Sprintf("personal best storage unavailable: %v", err)
		controller := NewControllerWithStore(puzzleSession, store)
		controller.persistenceError = storeError
		return controller
	}
	return NewControllerWithStore(puzzleSession, store)
}

// NewControllerWithStore creates a controller with an explicit local score store.
func NewControllerWithStore(puzzleSession *session.Session, scoreStore ScoreStore) *Controller {
	controller := &Controller{
		session:    puzzleSession,
		play:       puzzleSession.Play(),
		phase:      PhasePlaying,
		scoreStore: scoreStore,
	}
	controller.loadBestResult()
	return controller
}

// State returns a snapshot for frontend rendering.
func (c *Controller) State() State {
	return NewState(c)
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

// SetBoardSize starts a fresh puzzle at the requested size while paused.
func (c *Controller) SetBoardSize(rows, cols int) error {
	if c.phase != PhasePaused {
		return fmt.Errorf("board size can only be changed while paused")
	}
	if err := c.session.SetBoardSize(rows, cols); err != nil {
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
	c.selected = false
	c.stopTimer()
}

// Resume restarts the timer if the player has already made a move.
func (c *Controller) Resume() {
	if c.phase != PhasePaused {
		return
	}
	c.phase = PhasePlaying
	c.timer.Resume(time.Now())
}

// Move applies a keyboard or swipe move in slider mode.
func (c *Controller) Move(direction Direction) error {
	if c.phase != PhasePlaying ||
		c.play.Mode == core.ClassicMode ||
		c.play.Mode == core.RotateMode {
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
	if err != nil {
		c.markInvalid(c.play.EmptyRow, c.play.EmptyCol)
	}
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
		c.markInvalid(row, col)
	}
	return err
}

// RotateTile rotates a tile clockwise by 90 degrees in rotate mode.
func (c *Controller) RotateTile(row, col int) error {
	if c.phase != PhasePlaying || c.play.Mode != core.RotateMode {
		return nil
	}
	previousCount := c.play.MoveCount
	err := c.play.RotateTile(row, col)
	c.RecordMove(previousCount, err)
	c.updateWinState()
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
	return c.invalidRow, c.invalidCol, c.invalid
}

// RefreshTransientState expires transient feedback at or before now.
// It returns true when controller state changed.
func (c *Controller) RefreshTransientState(now time.Time) bool {
	if c.invalid && !now.Before(c.invalidUntil) {
		c.invalid = false
		c.invalidRow = 0
		c.invalidCol = 0
		c.invalidUntil = time.Time{}
		return true
	}
	return false
}

func (c *Controller) markInvalid(row, col int) {
	c.invalidRow = row
	c.invalidCol = col
	c.invalid = true
	c.invalidUntil = time.Now().Add(250 * time.Millisecond)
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

// OpenInitialImagePicker enters image selection before the first puzzle starts.
func (c *Controller) OpenInitialImagePicker() {
	c.phase = PhaseChoosingInitialImage
	c.stopTimer()
}

// CloseImagePicker returns from image selection to the pause phase.
func (c *Controller) CloseImagePicker() {
	switch c.phase {
	case PhaseChoosingImage:
		c.phase = PhasePaused
	case PhaseChoosingInitialImage:
		return
	}
}

// RecordMove starts the timer after a successful move.
func (c *Controller) RecordMove(previousCount int, err error) {
	if err == nil && c.play.MoveCount > previousCount {
		c.timer.Start(time.Now())
	}
}

// TimerStarted reports whether gameplay has begun.
func (c *Controller) TimerStarted() bool {
	return c.timer.Started()
}

// ToggleReferencePreview toggles the completed-image reference while playing.
func (c *Controller) ToggleReferencePreview() {
	if c.phase == PhasePlaying {
		c.showReferencePreview = !c.showReferencePreview
	}
}

// ShowReferencePreview reports whether the reference image should be visible.
func (c *Controller) ShowReferencePreview() bool {
	return c.phase == PhasePlaying && c.showReferencePreview
}

// Elapsed returns the current gameplay duration.
func (c *Controller) Elapsed() time.Duration {
	return c.timer.Elapsed(time.Now())
}

// StopTimer stops the timer, preserving the elapsed duration.
func (c *Controller) StopTimer() {
	c.stopTimer()
}

func (c *Controller) stopTimer() {
	c.timer.Pause(time.Now())
}

func (c *Controller) resetAfterSessionAction() {
	c.play = c.session.Play()
	c.phase = PhasePlaying
	c.selected = false
	c.invalid = false
	c.invalidUntil = time.Time{}
	c.showReferencePreview = false
	c.isPersonalBest = false
	c.timer.Reset()
	c.loadBestResult()
}

func (c *Controller) updateWinState() {
	if c.play.IsWin() {
		c.stopTimer()
		c.phase = PhaseWon
		c.selected = false
		c.recordResult()
	}
}

func (c *Controller) loadBestResult() {
	c.bestMoveCount = 0
	c.bestElapsed = 0
	if c.scoreStore == nil {
		return
	}
	result, ok, err := c.scoreStore.Get(c.session.ImagePath(), string(c.play.Mode), c.play.Rows, c.play.Cols)
	if err != nil {
		c.persistenceError = fmt.Sprintf("personal best load failed: %v", err)
		return
	}
	c.persistenceError = ""
	if !ok {
		return
	}
	c.bestMoveCount = result.Moves
	c.bestElapsed = result.Elapsed
}

func (c *Controller) recordResult() {
	c.isPersonalBest = false
	if c.scoreStore == nil {
		return
	}
	result, personalBest, err := c.scoreStore.Update(
		c.session.ImagePath(),
		string(c.play.Mode),
		c.play.Rows,
		c.play.Cols,
		c.play.MoveCount,
		c.Elapsed(),
	)
	if err != nil {
		c.persistenceError = fmt.Sprintf("personal best save failed: %v", err)
		return
	}
	c.persistenceError = ""
	c.bestMoveCount = result.Moves
	c.bestElapsed = result.Elapsed
	c.isPersonalBest = personalBest
}
