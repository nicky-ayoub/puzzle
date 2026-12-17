package application

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"puzzle/core"
	"puzzle/scores"
	"puzzle/session"
)

func controllerTestSessionWithMode(t *testing.T, mode core.GameType) *session.Session {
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

	puzzleSession, err := session.New(filepath.Join(directory, "one.png"), directory, 3, 3, mode)
	if err != nil {
		t.Fatal(err)
	}
	return puzzleSession
}

func controllerTestSession(t *testing.T) *session.Session {
	return controllerTestSessionWithMode(t, core.ClassicMode)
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

func TestControllerInitialImagePickerStartsFreshPuzzle(t *testing.T) {
	controller := NewController(controllerTestSession(t))

	controller.OpenInitialImagePicker()
	if controller.Phase() != PhaseChoosingInitialImage {
		t.Fatalf("Phase() = %v, want choosing initial image", controller.Phase())
	}
	controller.CloseImagePicker()
	if controller.Phase() != PhaseChoosingInitialImage {
		t.Fatalf("CloseImagePicker changed initial phase to %v", controller.Phase())
	}
	if err := controller.SelectImage(1); err != nil {
		t.Fatal(err)
	}
	if controller.Phase() != PhasePlaying {
		t.Fatalf("Phase() = %v, want playing", controller.Phase())
	}
	if filepath.Base(controller.ImagePath()) != "two.png" {
		t.Fatalf("SelectImage during initial picker = %q, want two.png", controller.ImagePath())
	}
	if controller.TimerStarted() {
		t.Fatal("starting a puzzle left timer started")
	}
}

func TestControllerReferencePreviewToggle(t *testing.T) {
	controller := NewController(controllerTestSession(t))

	if controller.ShowReferencePreview() {
		t.Fatal("reference preview started visible")
	}
	controller.ToggleReferencePreview()
	if !controller.State().ShowReferencePreview {
		t.Fatal("ToggleReferencePreview did not show the preview")
	}
	controller.Pause()
	if controller.ShowReferencePreview() {
		t.Fatal("reference preview remained visible while paused")
	}
	controller.ToggleReferencePreview()
	controller.Resume()
	if !controller.ShowReferencePreview() {
		t.Fatal("Resume did not restore the active reference preview")
	}
	controller.ToggleReferencePreview()
	if err := controller.Next(); err != nil {
		t.Fatal(err)
	}
	if controller.ShowReferencePreview() {
		t.Fatal("Next left reference preview visible")
	}
}

func TestControllerKeyboardMoveOutOfBoundsShowsInvalidFeedback(t *testing.T) {
	controller := NewController(controllerTestSessionWithMode(t, core.SliderMode))
	var invalidRow, invalidCol int
	var invalid bool
	for attempts := 0; attempts < 3; attempts++ {
		err := controller.Move(DirectionUp)
		if err != nil {
			invalidRow, invalidCol, invalid = controller.InvalidSelection()
			break
		}
	}
	if !invalid {
		t.Fatal("out-of-bounds move did not set invalid feedback")
	}

	state := controller.State()
	if state.Table[invalidRow][invalidCol] != 0 {
		t.Fatalf("invalid feedback = (%d,%d), want empty slot",
			invalidRow, invalidCol)
	}
}

func TestControllerClassicSameTileSelectionCancels(t *testing.T) {
	controller := NewController(controllerTestSession(t))

	if err := controller.SelectClassicTile(0, 0); err != nil {
		t.Fatal(err)
	}

	if err := controller.SelectClassicTile(0, 0); err != nil {
		t.Fatal(err)
	}
	if _, _, selected := controller.Selection(); selected {
		t.Fatal("selecting the same classic tile did not cancel selection")
	}
	if _, _, invalid := controller.InvalidSelection(); invalid {
		t.Fatal("cancelling a classic selection was reported as invalid")
	}
}

func TestControllerRotateTileUpdatesStateTimerAndWin(t *testing.T) {
	controller := NewController(controllerTestSessionWithMode(t, core.RotateMode))

	if err := controller.Move(DirectionUp); err != nil {
		t.Fatalf("rotate mode accepted a slider move: %v", err)
	}

	state := controller.State()
	row, col := 0, 0
	if err := controller.RotateTile(row, col); err != nil {
		t.Fatal(err)
	}
	if !controller.TimerStarted() {
		t.Fatal("valid rotation did not start timer")
	}
	if controller.State().Rotations[row][col] != (state.Rotations[row][col]+1)%4 {
		t.Fatalf("RotateTile did not update orientation at (%d,%d)", row, col)
	}

	state = controller.State()
	for r, rotations := range state.Rotations {
		for c, rotation := range rotations {
			for i := 0; i < (4-rotation)%4; i++ {
				if err := controller.RotateTile(r, c); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if controller.Phase() != PhaseWon {
		t.Fatalf("Phase() = %v, want won", controller.Phase())
	}
	elapsed := controller.Elapsed()
	time.Sleep(10 * time.Millisecond)
	if controller.Elapsed() != elapsed {
		t.Fatal("winning rotation left timer running")
	}
}

func TestControllerClassicSelectionPromptAndReset(t *testing.T) {
	controller := NewController(controllerTestSession(t))

	if err := controller.SelectClassicTile(0, 0); err != nil {
		t.Fatal(err)
	}
	if got := controller.State().SelectionPrompt; got != "Select another tile to swap" {
		t.Fatalf("selection prompt = %q", got)
	}

	controller.Pause()
	if got := controller.State().SelectionPrompt; got != "" {
		t.Fatalf("paused selection prompt = %q, want empty", got)
	}
	controller.Resume()
	if _, _, selected := controller.Selection(); selected {
		t.Fatal("Pause left classic tile selected")
	}

	if err := controller.SelectClassicTile(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := controller.Next(); err != nil {
		t.Fatal(err)
	}
	if got := controller.State().SelectionPrompt; got != "" {
		t.Fatalf("Next image selection prompt = %q, want empty", got)
	}
}

func TestControllerRecordsPersonalBestOnWin(t *testing.T) {
	puzzleSession := controllerTestSession(t)
	puzzleSession.Play().Table = core.DefaultClassicTable(3, 3)
	store := scores.New(filepath.Join(t.TempDir(), "scores.json"))
	controller := NewControllerWithStore(puzzleSession, store)

	if err := controller.SwapClassicTiles(0, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	state := controller.State()
	if state.Phase != PhaseWon {
		t.Fatalf("Phase() = %v, want won", state.Phase)
	}
	if !state.IsPersonalBest {
		t.Fatal("first win was not marked as a personal best")
	}
	if state.BestMoveCount != 0 {
		t.Fatalf("BestMoveCount = %d, want 0", state.BestMoveCount)
	}

	result, ok, err := store.Get(puzzleSession.ImagePath(), string(core.ClassicMode), 3, 3)
	if !ok {
		t.Fatal("win was not persisted")
	}
	if err != nil {
		t.Fatal(err)
	}
	if result.Moves != 0 {
		t.Fatalf("persisted Moves = %d, want 0", result.Moves)
	}
}

func TestControllerWinContinuesWhenPersistenceFails(t *testing.T) {
	puzzleSession := controllerTestSession(t)
	puzzleSession.Play().Table = core.DefaultClassicTable(3, 3)
	blockingFile := filepath.Join(t.TempDir(), "blocking-file")
	if err := os.WriteFile(blockingFile, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := scores.New(filepath.Join(blockingFile, "scores.json"))
	controller := NewControllerWithStore(puzzleSession, store)

	if err := controller.SwapClassicTiles(0, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	state := controller.State()
	if state.Phase != PhaseWon {
		t.Fatalf("Phase() = %v, want won", state.Phase)
	}
	if state.IsPersonalBest {
		t.Fatal("failed persistence was marked as a personal best")
	}
	if state.PersistenceError == "" {
		t.Fatal("failed persistence did not expose an error")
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

func TestControllerStateDoesNotExpireTransientFeedback(t *testing.T) {
	controller := NewController(controllerTestSessionWithMode(t, core.SliderMode))
	controller.markInvalid(1, 1)
	controller.invalidUntil = time.Now().Add(-time.Millisecond)

	for i := 0; i < 2; i++ {
		state := controller.State()
		if state.HasInvalid {
			t.Fatal("State() reported expired invalid feedback")
		}
		if _, _, active := controller.InvalidSelection(); !active {
			t.Fatal("State() or InvalidSelection() expired invalid feedback as a side effect")
		}
	}

	if !controller.RefreshTransientState(time.Now()) {
		t.Fatal("RefreshTransientState() did not expire expired feedback")
	}
	if controller.State().HasInvalid {
		t.Fatal("RefreshTransientState() did not remove expired feedback")
	}
	if _, _, active := controller.InvalidSelection(); active {
		t.Fatal("InvalidSelection() remained active after explicit refresh")
	}
}

type fakeScoreStore struct {
	result       scores.Result
	found        bool
	getErr       error
	update       scores.Result
	personalBest bool
	updateErr    error
	updateCalls  int
}

func (s *fakeScoreStore) Get(_, _ string, _, _ int) (scores.Result, bool, error) {
	return s.result, s.found, s.getErr
}

func (s *fakeScoreStore) Update(_, _ string, _, _, _ int, _ time.Duration) (scores.Result, bool, error) {
	s.updateCalls++
	return s.update, s.personalBest, s.updateErr
}

func TestControllerUsesSubstitutedScoreStore(t *testing.T) {
	puzzleSession := controllerTestSession(t)
	store := &fakeScoreStore{
		result:       scores.Result{Moves: 9, Elapsed: 12 * time.Second},
		found:        true,
		update:       scores.Result{Moves: 5, Elapsed: 8 * time.Second},
		personalBest: true,
	}
	controller := NewControllerWithStore(puzzleSession, store)

	if got := controller.State().BestMoveCount; got != 9 {
		t.Fatalf("loaded BestMoveCount = %d, want 9", got)
	}

	puzzleSession.Play().Table = core.DefaultClassicTable(3, 3)
	if err := controller.SwapClassicTiles(0, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	if store.updateCalls != 1 {
		t.Fatalf("Update calls = %d, want 1", store.updateCalls)
	}
	state := controller.State()
	if state.Phase != PhaseWon || !state.IsPersonalBest {
		t.Fatalf("won state = phase %v personalBest %t", state.Phase, state.IsPersonalBest)
	}
}

func TestControllerSurfacesFakeStoreErrors(t *testing.T) {
	puzzleSession := controllerTestSession(t)
	store := &fakeScoreStore{getErr: errors.New("load denied")}
	controller := NewControllerWithStore(puzzleSession, store)
	if got := controller.State().PersistenceError; got == "" {
		t.Fatal("load error was not exposed")
	}

	puzzleSession.Play().Table = core.DefaultClassicTable(3, 3)
	store.updateErr = errors.New("save denied")
	if err := controller.SwapClassicTiles(0, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	state := controller.State()
	if state.IsPersonalBest {
		t.Fatal("failed fake-store save was marked as personal best")
	}
	if got := state.PersistenceError; got == "" {
		t.Fatal("save error was not exposed")
	}
}

func TestConcurrentStateReadsReturnCopies(t *testing.T) {
	controller := NewController(controllerTestSession(t))
	var wait sync.WaitGroup
	errorsCh := make(chan error, 16)

	for i := 0; i < 16; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			state := controller.State()
			if len(state.Table) == 0 || len(state.Table[0]) == 0 {
				errorsCh <- errors.New("snapshot returned an empty board")
				return
			}
			state.Table[0][0]++
			if controller.State().Table[0][0] == state.Table[0][0] {
				errorsCh <- errors.New("snapshot exposed mutable board storage")
			}
		}()
	}
	wait.Wait()
	close(errorsCh)
	for err := range errorsCh {
		t.Error(err)
	}
}
