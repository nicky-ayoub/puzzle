package application

import (
	"image"
	"time"

	"puzzle/core"
)

// State is the read-only rendering state exposed by the controller.
type State struct {
	Rows                 int
	Cols                 int
	Table                [][]int
	Rotations            [][]int
	Tiles                []image.Image
	Image                image.Image
	Size                 image.Point
	TSize                image.Point
	Mode                 core.GameType
	MoveCount            int
	Elapsed              time.Duration
	Phase                Phase
	SelectedRow          int
	SelectedCol          int
	HasSelection         bool
	InvalidRow           int
	InvalidCol           int
	HasInvalid           bool
	InvalidUntil         time.Time
	ShowReferencePreview bool
	SelectionPrompt      string
	BestMoveCount        int
	BestElapsed          time.Duration
	IsPersonalBest       bool
	PersistenceError     string
}

// NewState returns a snapshot for frontend rendering.
func NewState(c *Controller) State {
	now := time.Now()
	invalid := c.invalid && now.Before(c.invalidUntil)
	invalidUntil := time.Time{}
	if invalid {
		invalidUntil = c.invalidUntil
	}

	return State{
		Rows:                 c.play.Rows,
		Cols:                 c.play.Cols,
		Table:                cloneTable(c.play.Table),
		Rotations:            cloneTable(c.play.Rotations),
		Tiles:                append([]image.Image(nil), c.play.Tiles...),
		Image:                c.play.Image,
		Size:                 c.play.Size,
		TSize:                c.play.TSize,
		Mode:                 c.play.Mode,
		MoveCount:            c.play.MoveCount,
		Elapsed:              c.Elapsed(),
		Phase:                c.phase,
		SelectedRow:          c.selectedRow,
		SelectedCol:          c.selectedCol,
		HasSelection:         c.selected,
		InvalidRow:           c.invalidRow,
		InvalidCol:           c.invalidCol,
		HasInvalid:           invalid,
		InvalidUntil:         invalidUntil,
		ShowReferencePreview: c.ShowReferencePreview(),
		SelectionPrompt:      c.selectionPrompt(),
		BestMoveCount:        c.bestMoveCount,
		BestElapsed:          c.bestElapsed,
		IsPersonalBest:       c.isPersonalBest,
		PersistenceError:     c.persistenceError,
	}
}

func (c *Controller) selectionPrompt() string {
	if c.phase == PhasePlaying && c.play.Mode == core.ClassicMode && c.selected {
		return "Select another tile to swap"
	}
	return ""
}
