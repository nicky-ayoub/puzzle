// Package fyne provides the user interface implementation for the puzzle game using Fyne.
package fyne

import (
	"image/color"

	// Register JPEG image format for decoding.
	_ "image/jpeg"
	// Register PNG image format for decoding.
	_ "image/png"
	"log"
	"math"
	"time"

	"puzzle/application"
	"puzzle/config"
	"puzzle/core"
	"puzzle/session"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/fstanis/screenresolution"
)

// UI represents the Fyne-based user interface for the puzzle game.
type UI struct {
	app        fyne.App
	window     fyne.Window
	Controller *application.Controller

	board      *puzzleBoard
	statsLabel *widget.Label
	imageList  *widget.List

	imageChoice            int
	statusMessage          string
	suppressImageSelection bool
	wonAt                  time.Time
	winBannerUntil         time.Time
	renderedPhase          application.Phase
	renderedBanner         bool
	renderedPreview        bool
	contentBuilt           bool
	refreshStop            chan struct{}
	transientTimer         *time.Timer
}

var colorDim = color.NRGBA{A: 190}

const appName = "Puzzle"

var (
	appVersion    = "development"
	releaseDate   = "unreleased"
	copyrightYear = "2026"
)

// NewFyneUIWithSize creates a new UI instance with the specified image path and board size, using the default game mode (slider).
func NewFyneUIWithSize(imagePath string, rows, cols int) (*UI, error) {
	return NewFyneUIWithGame(imagePath, rows, cols, core.SliderMode)
}

// NewFyneUIWithGame creates a new UI instance with the specified image path, board size, and game mode.
func NewFyneUIWithGame(imagePath string, rows, cols int, mode core.GameType) (*UI, error) {
	return NewFyneUIWithGameAndImageDir(imagePath, rows, cols, mode, config.DefaultImageDir)
}

// NewFyneUIWithGameAndImageDir creates a new UI instance with the specified image path, board size, game mode, and image directory.
func NewFyneUIWithGameAndImageDir(imagePath string, rows, cols int, mode core.GameType, imageDir string) (*UI, error) {
	puzzleSession, err := session.New(imagePath, imageDir, rows, cols, mode)
	if err != nil {
		return nil, err
	}

	ui := &UI{
		app:         app.New(),
		Controller:  application.NewController(puzzleSession),
		imageChoice: -1,
	}
	if imagePath == "" {
		ui.Controller.OpenInitialImagePicker()
		ui.imageChoice = ui.Controller.ImageIndex()
	}
	return ui, nil
}

func (u *UI) currentState() application.State {
	return u.Controller.State()
}

func (u *UI) resetAfterSessionAction() {
	u.wonAt = time.Time{}
	u.winBannerUntil = time.Time{}
}

func (u *UI) replayImage() error {
	if err := u.Controller.Replay(); err != nil {
		return err
	}
	u.resetAfterSessionAction()
	u.refreshContent()
	return nil
}

func (u *UI) nextImage() error {
	if err := u.Controller.Next(); err != nil {
		return err
	}
	u.resetAfterSessionAction()
	u.refreshContent()
	return nil
}

func (u *UI) selectImage(index int) error {
	if err := u.Controller.SelectImage(index); err != nil {
		return err
	}
	u.resetAfterSessionAction()
	u.refreshContent()
	return nil
}

func (u *UI) setDifficulty(size int) error {
	if err := u.Controller.SetBoardSize(size, size); err != nil {
		return err
	}
	u.resetAfterSessionAction()
	return nil
}

func (u *UI) pauseGame() {
	u.Controller.Pause()
	u.refreshContent()
}

func (u *UI) resumeGame() {
	u.Controller.Resume()
	u.refreshContent()
}

func (u *UI) openImagePicker() {
	u.Controller.OpenImagePicker()
	u.imageChoice = u.Controller.ImageIndex()
	u.refreshContent()
}

func (u *UI) closeImagePicker() {
	u.Controller.CloseImagePicker()
	u.refreshContent()
}

func (u *UI) handleClassicSelection(row, col int) {
	_ = u.Controller.SelectClassicTile(row, col)
	u.afterMove()
}

func (u *UI) handleSliderSelection(row, col int) {
	_ = u.Controller.SelectSliderTile(row, col)
	u.afterMove()
}

func (u *UI) handleRotateSelection(row, col int) {
	_ = u.Controller.RotateTile(row, col)
	u.afterMove()
}

func (u *UI) afterMove() {
	u.statusMessage = ""
	if u.Controller.Phase() == application.PhaseWon {
		u.enterWinScreen()
		return
	}
	u.refreshContent()
}

func (u *UI) enterWinScreen() {
	if !u.wonAt.IsZero() {
		return
	}
	now := time.Now()
	u.wonAt = now
	u.winBannerUntil = now.Add(3 * time.Second)
	u.Controller.StopTimer()
	u.refreshContent()
}

func (u *UI) handleSliderDrag(deltaX, deltaY float32) {
	if math.Abs(float64(deltaX)) < 8 && math.Abs(float64(deltaY)) < 8 {
		return
	}
	direction := application.DirectionRight
	if math.Abs(float64(deltaX)) < math.Abs(float64(deltaY)) {
		if deltaY > 0 {
			direction = application.DirectionUp
		} else {
			direction = application.DirectionDown
		}
	} else if deltaX > 0 {
		direction = application.DirectionLeft
	}
	if err := u.Controller.Move(direction); err != nil {
		u.showError(err)
	}
	u.afterMove()
}

func (u *UI) showError(err error) {
	if err == nil {
		return
	}
	log.Printf("puzzle UI action failed: %v", err)
	u.statusMessage = err.Error()
	if u.statsLabel != nil {
		u.statsLabel.SetText(u.statusText(u.currentState()))
	}
}

func (u *UI) runAction(action func() error) {
	if err := action(); err != nil {
		u.showError(err)
	} else {
		u.statusMessage = ""
	}
	u.refreshContent()
}

func (u *UI) gameContent(state application.State) fyne.CanvasObject {
	u.board = newPuzzleBoard(u)
	u.statsLabel = widget.NewLabel(u.statusText(state))

	headerObjects := []fyne.CanvasObject{u.statsLabel, layout.NewSpacer()}
	switch state.Phase {
	case application.PhasePlaying:
		headerObjects = append(headerObjects,
			widget.NewButton(referencePreviewButtonLabel(state.ShowReferencePreview), u.toggleReferencePreview),
			widget.NewButton("Pause", u.pauseGame),
			widget.NewButton("Restart", func() { u.runAction(u.replayImage) }),
			widget.NewButton("Next image", func() { u.runAction(u.nextImage) }),
		)
	case application.PhaseWon:
		headerObjects = append(headerObjects,
			widget.NewButton("Next image", func() { u.runAction(u.nextImage) }),
			widget.NewButton("Replay", func() { u.runAction(u.replayImage) }),
			widget.NewButton("Quit", u.app.Quit),
		)
	}
	boardContent := fyne.CanvasObject(u.board)
	if state.ShowReferencePreview {
		referenceImage := canvas.NewImageFromImage(state.Image)
		referenceImage.FillMode = canvas.ImageFillContain
		referencePanel := container.NewVBox(
			widget.NewLabelWithStyle("Solved image", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
			container.NewGridWrap(fyne.NewSize(220, 220), referenceImage),
		)
		boardContent = container.NewBorder(
			nil,
			nil,
			nil,
			container.NewPadded(referencePanel),
			u.board,
		)
	}
	return container.NewBorder(container.NewHBox(headerObjects...), nil, nil, nil, boardContent)
}

func (u *UI) toggleReferencePreview() {
	u.Controller.ToggleReferencePreview()
	u.refreshContent()
}

func (u *UI) buildContent(state application.State, showBanner bool) fyne.CanvasObject {
	u.imageList = nil
	game := u.gameContent(state)
	if showBanner {
		background := canvas.NewRectangle(color.NRGBA{R: 24, G: 24, B: 24, A: 210})
		background.CornerRadius = 8
		message := canvas.NewText(winBannerText(state), color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		message.TextSize = 20
		message.TextStyle = fyne.TextStyle{Bold: true}
		toast := container.NewStack(background, container.NewPadded(container.NewCenter(message)))
		return container.NewStack(game, container.NewCenter(container.NewPadded(toast)))
	}

	switch state.Phase {
	case application.PhasePaused:
		return u.withOverlay(game, u.pauseMenu())
	case application.PhaseChoosingImage:
		return u.withOverlay(game, u.imagePicker(false))
	case application.PhaseChoosingInitialImage:
		return u.withOverlay(game, u.imagePicker(true))
	case application.PhaseWon:
		return game
	default:
		return game
	}
}

func (u *UI) scheduleTransientRefresh(state application.State, showBanner bool) {
	var next time.Time
	if state.HasInvalid {
		next = state.InvalidUntil
	}
	if showBanner && (next.IsZero() || u.winBannerUntil.Before(next)) {
		next = u.winBannerUntil
	}

	if u.transientTimer != nil {
		u.transientTimer.Stop()
		u.transientTimer = nil
	}
	if next.IsZero() {
		return
	}

	delay := time.Until(next)
	if delay <= 0 {
		return
	}
	u.transientTimer = time.AfterFunc(delay, func() {
		fyne.Do(func() {
			if u.isClosed() {
				return
			}
			u.Controller.RefreshTransientState(time.Now())
			u.refreshContent()
		})
	})
}

func (u *UI) isClosed() bool {
	select {
	case <-u.refreshStop:
		return true
	default:
		return false
	}
}

func (u *UI) refreshContent() {
	if u.window == nil {
		return
	}
	state := u.currentState()
	showBanner := state.Phase == application.PhaseWon && time.Now().Before(u.winBannerUntil)
	if !u.contentBuilt || state.Phase != u.renderedPhase ||
		showBanner != u.renderedBanner || state.ShowReferencePreview != u.renderedPreview {
		u.renderedPhase = state.Phase
		u.renderedBanner = showBanner
		u.renderedPreview = state.ShowReferencePreview
		u.contentBuilt = true
		u.window.SetContent(u.buildContent(state, showBanner))
		u.scheduleTransientRefresh(state, showBanner)
		return
	}

	u.refreshStats(state)
	if u.board != nil {
		u.board.Refresh()
	}
	u.scheduleTransientRefresh(state, showBanner)
}

func (u *UI) handleKey(event *fyne.KeyEvent) {
	if event == nil {
		return
	}
	if event.Name == fyne.KeyF11 {
		if u.window != nil {
			u.window.SetFullScreen(!u.window.FullScreen())
		}
		return
	}

	phase := u.Controller.Phase()
	if event.Name == fyne.KeyEscape {
		switch phase {
		case application.PhaseChoosingImage:
			u.closeImagePicker()
		case application.PhaseChoosingInitialImage:
			return
		case application.PhasePaused:
			u.resumeGame()
		case application.PhasePlaying:
			u.pauseGame()
		}
		return
	}

	if phase == application.PhaseChoosingImage || phase == application.PhaseChoosingInitialImage {
		images := u.Controller.Images()
		switch event.Name {
		case fyne.KeyDown:
			if len(images) > 0 {
				u.imageChoice = (u.imageChoice + 1) % len(images)
			}
		case fyne.KeyUp:
			if len(images) > 0 {
				u.imageChoice = (u.imageChoice - 1 + len(images)) % len(images)
			}
		case fyne.KeyReturn, fyne.KeyEnter:
			if u.imageChoice >= 0 {
				u.runAction(func() error { return u.selectImage(u.imageChoice) })
			}
		}
		if u.imageList != nil && u.imageChoice >= 0 {
			u.suppressImageSelection = true
			u.imageList.Select(widget.ListItemID(u.imageChoice))
			u.suppressImageSelection = false
		}
		return
	}

	if phase == application.PhasePaused {
		if event.Name == fyne.KeyQ {
			u.app.Quit()
		}
		return
	}

	switch event.Name {
	case fyne.KeyQ:
		u.app.Quit()
	case fyne.KeySpace:
		u.toggleReferencePreview()
	case fyne.KeyN:
		u.runAction(u.nextImage)
	case fyne.KeyR:
		u.runAction(u.replayImage)
	case fyne.KeyUp:
		u.move(application.DirectionDown)
	case fyne.KeyDown:
		u.move(application.DirectionUp)
	case fyne.KeyLeft:
		u.move(application.DirectionRight)
	case fyne.KeyRight:
		u.move(application.DirectionLeft)
	}
}

func (u *UI) move(direction application.Direction) {
	if u.Controller.Phase() != application.PhasePlaying {
		return
	}
	mode := u.currentState().Mode
	if mode == core.ClassicMode || mode == core.RotateMode {
		return
	}
	if err := u.Controller.Move(direction); err != nil {
		u.showError(err)
	}
	u.afterMove()
}

func (u *UI) screenSize() (int, int) {
	const fallbackWidth, fallbackHeight = 1000, 760
	resolution := screenresolution.GetPrimary()
	if resolution == nil || resolution.Width <= 0 || resolution.Height <= 0 {
		return fallbackWidth, fallbackHeight
	}
	return resolution.Width, resolution.Height
}

// Run initializes and runs the Fyne game window.
func (u *UI) Run() {
	screenWidth, screenHeight := u.screenSize()
	u.window = u.app.NewWindow(appName)
	u.window.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu("Help", fyne.NewMenuItem("About", u.showAbout)),
	))
	u.window.Resize(fyne.NewSize(float32(screenWidth), float32(screenHeight)))
	u.window.Canvas().SetOnTypedKey(u.handleKey)
	u.refreshStop = make(chan struct{})
	u.window.SetOnClosed(func() {
		close(u.refreshStop)
		if u.transientTimer != nil {
			u.transientTimer.Stop()
		}
	})
	u.refreshContent()
	go u.refreshLoop()
	u.window.ShowAndRun()
}

func (u *UI) refreshLoop() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-u.refreshStop:
			return
		case <-ticker.C:
			fyne.Do(func() {
				if u.isClosed() {
					return
				}
				if u.Controller.Phase() == application.PhasePlaying && u.Controller.TimerStarted() {
					u.refreshStats(u.currentState())
				}
			})
		}
	}
}
