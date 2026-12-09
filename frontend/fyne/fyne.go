// Package fyne provides the user interface implementation for the puzzle game using Fyne.
package fyne

import (
	"fmt"
	"image/color"

	// Register JPEG image format for decoding.
	_ "image/jpeg"
	// Register PNG image format for decoding.
	_ "image/png"
	"log"
	"math"
	"path/filepath"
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

func (u *UI) tileAtPoint(x, y float32) (int, int, bool) {
	if u.board == nil {
		return 0, 0, false
	}
	state := u.currentState()
	boardX, boardY, boardWidth, boardHeight, scale := u.boardGeometry(
		int(u.board.Size().Width), int(u.board.Size().Height),
	)
	if scale <= 0 || x < float32(boardX) || y < float32(boardY) ||
		x >= float32(boardX+boardWidth) || y >= float32(boardY+boardHeight) {
		return 0, 0, false
	}

	col := int((float64(x) - boardX) / (float64(state.TSize.X) * scale))
	row := int((float64(y) - boardY) / (float64(state.TSize.Y) * scale))
	if row < 0 || row >= state.Rows || col < 0 || col >= state.Cols {
		return 0, 0, false
	}
	return row, col, true
}

func (u *UI) boardGeometry(screenWidth, screenHeight int) (boardX, boardY, boardWidth, boardHeight, scale float64) {
	state := u.currentState()
	if state.Size.X <= 0 || state.Size.Y <= 0 {
		return 0, 0, 0, 0, 0
	}

	availableWidth := float64(screenWidth - 80)
	availableHeight := float64(screenHeight - 80)
	scale = math.Min(availableWidth/float64(state.Size.X), availableHeight/float64(state.Size.Y))
	if scale > 1 {
		scale = 1
	}
	if scale <= 0 {
		scale = 1
	}

	boardWidth = float64(state.Size.X) * scale
	boardHeight = float64(state.Size.Y) * scale
	boardX = (float64(screenWidth) - boardWidth) / 2
	boardY = (float64(screenHeight) - boardHeight) / 2
	return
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

func referencePreviewButtonLabel(showing bool) string {
	if showing {
		return "Hide preview"
	}
	return "Reference preview"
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
		message := canvas.NewText("Puzzle solved!", color.NRGBA{R: 255, G: 255, B: 255, A: 255})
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

func (u *UI) withOverlay(background, panel fyne.CanvasObject) fyne.CanvasObject {
	dim := canvas.NewRectangle(colorDim)
	return container.NewStack(background, dim, container.NewCenter(container.NewPadded(panel)))
}

func (u *UI) pauseMenu() fyne.CanvasObject {
	presetButton := func(label string, size int) fyne.CanvasObject {
		return widget.NewButton(label, func() {
			u.runAction(func() error { return u.setDifficulty(size) })
		})
	}

	return container.NewVBox(
		widget.NewLabelWithStyle("Paused", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewButton("Resume", u.resumeGame),
		widget.NewButton("Restart", func() { u.runAction(u.replayImage) }),
		widget.NewButton("Choose image", u.openImagePicker),
		widget.NewButton("Quit", u.app.Quit),
		widget.NewSeparator(),
		widget.NewLabelWithStyle("Difficulty", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewGridWithColumns(2,
			presetButton("Easy (3x3)", 3),
			presetButton("Normal (4x4)", 4),
			presetButton("Hard (5x5)", 5),
			presetButton("Expert (6x6)", 6),
		),
	)
}

func (u *UI) imagePicker(initial bool) fyne.CanvasObject {
	images := u.Controller.Images()
	list := widget.NewList(
		func() int { return len(images) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, object fyne.CanvasObject) {
			object.(*widget.Label).SetText(filepath.Base(images[id]))
		},
	)
	u.imageList = list
	list.OnSelected = func(id widget.ListItemID) {
		if u.suppressImageSelection {
			return
		}
		if initial {
			u.imageChoice = int(id)
			return
		}
		u.runAction(func() error { return u.selectImage(int(id)) })
	}
	if u.imageChoice >= 0 && u.imageChoice < len(images) {
		u.suppressImageSelection = true
		list.Select(widget.ListItemID(u.imageChoice))
		u.suppressImageSelection = false
	}

	title := "Choose an image"
	actionLabel := "Back"
	action := u.closeImagePicker
	if initial {
		title = "Choose your first puzzle"
		actionLabel = "Start puzzle"
		action = func() {
			if u.imageChoice >= 0 {
				u.runAction(func() error { return u.selectImage(u.imageChoice) })
			}
		}
	}

	return container.NewVBox(
		widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewGridWrap(fyne.NewSize(520, 360), list),
		widget.NewButton(actionLabel, action),
	)
}

func statsText(state application.State) string {
	totalSeconds := int(state.Elapsed / time.Second)
	text := fmt.Sprintf("Moves: %d\nTime: %02d:%02d", state.MoveCount, totalSeconds/60, totalSeconds%60)
	if state.SelectionPrompt != "" {
		text += "\n" + state.SelectionPrompt
	}
	if state.BestMoveCount > 0 {
		bestSeconds := int(state.BestElapsed / time.Second)
		text += fmt.Sprintf("\nBest: %d moves / %02d:%02d",
			state.BestMoveCount, bestSeconds/60, bestSeconds%60)
	}
	if state.Phase == application.PhaseWon && state.IsPersonalBest {
		text += "\nNew personal best"
	}
	return text
}

func (u *UI) statusText(state application.State) string {
	text := statsText(state)
	if u.statusMessage != "" {
		text += "\nError: " + u.statusMessage
	}
	return text
}

func (u *UI) refreshStats(state application.State) {
	if u.statsLabel == nil {
		return
	}
	text := u.statusText(state)
	if u.statsLabel.Text != text {
		u.statsLabel.SetText(text)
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
	if u.Controller.Phase() != application.PhasePlaying || u.currentState().Mode == core.ClassicMode {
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
	u.window = u.app.NewWindow("Fyne Puzzle Game")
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

type puzzleBoard struct {
	widget.BaseWidget
	ui         *UI
	dragged    fyne.Delta
	isDragging bool
}

func newPuzzleBoard(ui *UI) *puzzleBoard {
	board := &puzzleBoard{ui: ui}
	board.ExtendBaseWidget(board)
	return board
}

func (b *puzzleBoard) CreateRenderer() fyne.WidgetRenderer {
	return &puzzleBoardRenderer{board: b}
}

func (b *puzzleBoard) Tapped(event *fyne.PointEvent) {
	if b.ui.Controller.Phase() != application.PhasePlaying {
		return
	}
	row, col, ok := b.ui.tileAtPoint(event.Position.X, event.Position.Y)
	if !ok {
		return
	}
	switch b.ui.currentState().Mode {
	case core.ClassicMode:
		b.ui.handleClassicSelection(row, col)
	default:
		b.ui.handleSliderSelection(row, col)
	}
}

func (b *puzzleBoard) Dragged(event *fyne.DragEvent) {
	b.isDragging = true
	b.dragged.DX += event.Dragged.DX
	b.dragged.DY += event.Dragged.DY
}

func (b *puzzleBoard) DragEnd() {
	if b.isDragging && b.ui.Controller.Phase() == application.PhasePlaying &&
		b.ui.currentState().Mode == core.SliderMode {
		b.ui.handleSliderDrag(b.dragged.DX, b.dragged.DY)
	}
	b.dragged = fyne.Delta{}
	b.isDragging = false
}

type puzzleBoardRenderer struct {
	board   *puzzleBoard
	objects []fyne.CanvasObject
}

func (r *puzzleBoardRenderer) Destroy() {}

func (r *puzzleBoardRenderer) Layout(size fyne.Size) {
	r.rebuild(size)
}

func (r *puzzleBoardRenderer) MinSize() fyne.Size {
	return fyne.NewSize(160, 160)
}

func (r *puzzleBoardRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *puzzleBoardRenderer) Refresh() {
	r.rebuild(r.board.Size())
	for _, object := range r.objects {
		object.Refresh()
	}
}

func (r *puzzleBoardRenderer) rebuild(size fyne.Size) {
	objects := []fyne.CanvasObject{}
	background := canvas.NewRectangle(color.NRGBA{R: 24, G: 24, B: 24, A: 255})
	background.Resize(size)
	objects = append(objects, background)

	state := r.board.ui.currentState()
	boardX, boardY, boardWidth, boardHeight, scale := r.board.ui.boardGeometry(
		int(size.Width), int(size.Height),
	)
	if scale <= 0 {
		r.objects = objects
		return
	}

	if state.Phase == application.PhaseWon {
		imageObject := canvas.NewImageFromImage(state.Image)
		imageObject.FillMode = canvas.ImageFillStretch
		imageObject.Move(fyne.NewPos(float32(boardX), float32(boardY)))
		imageObject.Resize(fyne.NewSize(float32(boardWidth), float32(boardHeight)))
		objects = append(objects, imageObject)
		r.objects = objects
		return
	}

	if state.HasInvalid &&
		state.InvalidRow >= 0 && state.InvalidRow < state.Rows &&
		state.InvalidCol >= 0 && state.InvalidCol < state.Cols {
		x := boardX + float64(state.InvalidCol)*float64(state.TSize.X)*scale
		y := boardY + float64(state.InvalidRow)*float64(state.TSize.Y)*scale
		objects = append(objects, boardRect(
			fyne.NewPos(float32(x), float32(y)),
			fyne.NewSize(
				float32(float64(state.TSize.X)*scale),
				float32(float64(state.TSize.Y)*scale),
			),
			color.NRGBA{R: 255, G: 70, B: 70, A: 110},
		))
	}

	for row, values := range state.Table {
		for col, value := range values {
			if value == 0 || value-1 < 0 || value-1 >= len(state.Tiles) {
				continue
			}
			x := boardX + float64(col)*float64(state.TSize.X)*scale
			y := boardY + float64(row)*float64(state.TSize.Y)*scale
			tileSize := fyne.NewSize(
				float32(float64(state.TSize.X)*scale),
				float32(float64(state.TSize.Y)*scale),
			)
			position := fyne.NewPos(float32(x), float32(y))
			misplacedClassicTile := state.Mode == core.ClassicMode &&
				!tileAtDestination(value, row, col, state.Cols)
			cornerRadius := float32(math.Min(
				12*scale,
				math.Min(float64(tileSize.Width/4), float64(tileSize.Height/4)),
			))

			tile := canvas.NewImageFromImage(state.Tiles[value-1])
			tile.FillMode = canvas.ImageFillStretch
			if misplacedClassicTile {
				tile.CornerRadius = cornerRadius
			}
			tile.Move(position)
			tile.Resize(tileSize)
			objects = append(objects, tile)

			if misplacedClassicTile {
				boundary := canvas.NewRectangle(color.NRGBA{})
				boundary.CornerRadius = cornerRadius
				boundary.StrokeColor = color.NRGBA{R: 255, G: 255, B: 255, A: 190}
				boundary.StrokeWidth = float32(math.Min(
					2*scale,
					math.Min(float64(tileSize.Width/8), float64(tileSize.Height/8)),
				))
				boundary.Move(position)
				boundary.Resize(tileSize)
				objects = append(objects, boundary)
			}

			if state.Mode == core.ClassicMode && state.HasSelection &&
				row == state.SelectedRow && col == state.SelectedCol {
				objects = append(objects, boardRect(position, tileSize, color.NRGBA{R: 255, G: 235, B: 80, A: 90}))
				border := float32(math.Min(4*scale, math.Min(float64(tileSize.Width/3), float64(tileSize.Height/3))))
				objects = append(objects,
					boardRect(position, fyne.NewSize(tileSize.Width, border), color.NRGBA{R: 255, G: 128, B: 0, A: 255}),
					boardRect(fyne.NewPos(position.X, position.Y+tileSize.Height-border), fyne.NewSize(tileSize.Width, border), color.NRGBA{R: 255, G: 128, B: 0, A: 255}),
					boardRect(position, fyne.NewSize(border, tileSize.Height), color.NRGBA{R: 255, G: 128, B: 0, A: 255}),
					boardRect(fyne.NewPos(position.X+tileSize.Width-border, position.Y), fyne.NewSize(border, tileSize.Height), color.NRGBA{R: 255, G: 128, B: 0, A: 255}),
				)
			}
		}
	}
	r.objects = objects
}

func tileAtDestination(value, row, col, cols int) bool {
	if value <= 0 || cols <= 0 {
		return false
	}
	destination := value - 1
	return destination/cols == row && destination%cols == col
}

func boardRect(position fyne.Position, size fyne.Size, fill color.Color) *canvas.Rectangle {
	rect := canvas.NewRectangle(fill)
	rect.Move(position)
	rect.Resize(size)
	return rect
}
