package application

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"puzzle/core"
	"puzzle/session"
)

func controllerTestSession(t *testing.T) *session.Session {
	t.Helper()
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
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}

	puzzleSession, err := session.New(filepath.Join(directory, "one.png"), directory, 3, 3, core.ClassicMode)
	if err != nil {
		t.Fatal(err)
	}
	return puzzleSession
}

func TestControllerMoveStartsAndPausesTimer(t *testing.T) {
	controller := NewController(controllerTestSession(t))

	if err := controller.SwapClassicTiles(0, 0, 0, 1); err != nil {
		t.Fatal(err)
	}
	if !controller.TimerStarted() {
		t.Fatal("valid move did not start timer")
	}

	controller.Pause()
	pausedElapsed := controller.Elapsed()
	if pausedElapsed < 0 {
		t.Fatalf("Elapsed() = %s, want non-negative duration", pausedElapsed)
	}
	controller.Resume()
	if controller.Elapsed() < pausedElapsed {
		t.Fatalf("Elapsed() = %s, want at least paused duration %s", controller.Elapsed(), pausedElapsed)
	}
}

func TestControllerSessionActionsResetPlayAndTimer(t *testing.T) {
	controller := NewController(controllerTestSession(t))
	if err := controller.SwapClassicTiles(0, 0, 0, 1); err != nil {
		t.Fatal(err)
	}

	if err := controller.Replay(); err != nil {
		t.Fatal(err)
	}
	if controller.State().MoveCount != 0 {
		t.Fatalf("Replay() MoveCount = %d, want 0", controller.State().MoveCount)
	}
	if controller.TimerStarted() {
		t.Fatal("Replay() left timer started")
	}

	if err := controller.Next(); err != nil {
		t.Fatal(err)
	}
	if filepath.Base(controller.ImagePath()) != "two.png" {
		t.Fatalf("Next() image = %q, want two.png", controller.ImagePath())
	}

	if err := controller.SelectImage(-1); err == nil {
		t.Fatal("SelectImage(-1) accepted an invalid index")
	}
}

func TestControllerSetBoardSizeRequiresPauseAndStartsFreshPlay(t *testing.T) {
	controller := NewController(controllerTestSession(t))
	if err := controller.SetBoardSize(4, 4); err == nil {
		t.Fatal("SetBoardSize succeeded while playing")
	}

	if err := controller.SwapClassicTiles(0, 0, 0, 1); err != nil {
		t.Fatal(err)
	}
	controller.Pause()

	if err := controller.SetBoardSize(2, 2); err == nil {
		t.Fatal("SetBoardSize accepted an invalid size")
	}
	if state := controller.State(); state.Rows != 3 || state.Cols != 3 || state.Phase != PhasePaused {
		t.Fatalf("invalid SetBoardSize changed state: rows=%d cols=%d phase=%v", state.Rows, state.Cols, state.Phase)
	}

	if err := controller.SetBoardSize(4, 4); err != nil {
		t.Fatal(err)
	}
	state := controller.State()
	if state.Rows != 4 || state.Cols != 4 {
		t.Fatalf("SetBoardSize dimensions = %dx%d, want 4x4", state.Rows, state.Cols)
	}
	if state.Mode != core.ClassicMode {
		t.Fatalf("SetBoardSize mode = %q, want %q", state.Mode, core.ClassicMode)
	}
	if state.MoveCount != 0 || state.Phase != PhasePlaying || controller.TimerStarted() {
		t.Fatalf("SetBoardSize did not start a fresh play: moves=%d phase=%v timerStarted=%t",
			state.MoveCount, state.Phase, controller.TimerStarted())
	}
	if filepath.Base(controller.ImagePath()) != "one.png" {
		t.Fatalf("SetBoardSize changed image to %q", controller.ImagePath())
	}
}

func TestControllerOwnsClassicSelectionAndPausePhase(t *testing.T) {
	controller := NewController(controllerTestSession(t))

	if err := controller.SelectClassicTile(0, 0); err != nil {
		t.Fatal(err)
	}
	if _, _, selected := controller.Selection(); !selected {
		t.Fatal("SelectClassicTile did not retain selection")
	}

	controller.Pause()
	if controller.Phase() != PhasePaused {
		t.Fatalf("Phase() = %v, want paused", controller.Phase())
	}
	controller.OpenImagePicker()
	if controller.Phase() != PhaseChoosingImage {
		t.Fatalf("Phase() = %v, want choosing image", controller.Phase())
	}
	controller.CloseImagePicker()
	controller.Resume()
	if controller.Phase() != PhasePlaying {
		t.Fatalf("Phase() = %v, want playing", controller.Phase())
	}
}

func TestControllerStateCopiesBoard(t *testing.T) {
	controller := NewController(controllerTestSession(t))
	state := controller.State()
	original := state.Table[0][0]
	state.Table[0][0] = original + 100

	if controller.State().Table[0][0] != original {
		t.Fatal("State() exposed mutable controller board state")
	}
}
