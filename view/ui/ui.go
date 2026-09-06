// Package ui provides the user interface implementation for the puzzle game using Ebiten.
package ui

import (
	"embed"
	"fmt"
	"image"
	"image/color"

	// Import JPEG image formats for decoding.
	_ "image/jpeg"
	// Import PNG image format for decoding.
	_ "image/png"
	"log"
	"math"
	"path/filepath"
	"time"

	"puzzle/config"
	"puzzle/core"
	"puzzle/session"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed assets/*
var assets embed.FS

// distance between points a and b.
func distance(xa, ya, xb, yb int) float64 {
	x := math.Abs(float64(xa - xb))
	y := math.Abs(float64(ya - yb))
	return math.Sqrt(x*x + y*y)
}

type touch struct {
	originX, originY int
	currX, currY     int
}

type pan struct {
	id ebiten.TouchID

	prevX, prevY     int
	originX, originY int
}

// UI implements ebiten.UI interface.
type UI struct {
	Play         *core.Play
	Session      *session.Session
	layoutWidth  int
	layoutHeight int

	touchIDs []ebiten.TouchID
	touches  map[ebiten.TouchID]*touch
	pan      *pan

	currX, currY int
	selectedRow  int
	selectedCol  int
	selected     bool

	mousePressed bool
	mouseOriginX int
	mouseOriginY int
	invalidRow   int
	invalidCol   int
	invalidUntil time.Time
	startedAt    time.Time
	elapsed      time.Duration
	timerStarted bool
	timerRunning bool
	paused       bool
	imagePicker  bool
	imageChoice  int

	lastTouchTime  time.Time
	wonAt          time.Time
	winBannerUntil time.Time
	winScreen      bool
	nWasPressed    bool
	rWasPressed    bool
}

// NewUIWithSize creates a new UI instance with the specified image path and board size, using the default game mode (slider).
func NewUIWithSize(imagePath string, rows, cols int) (*UI, error) {
	return NewUIWithGame(imagePath, rows, cols, core.SliderMode)
}

// NewUIWithGame creates a new UI instance with the specified image path, board size, and game mode, using the default scale mode (fit).
func NewUIWithGame(imagePath string, rows, cols int, mode core.GameType) (*UI, error) {
	return NewUIWithGameAndImageDir(imagePath, rows, cols, mode, config.DefaultImageDir)
}

// NewUIWithGameAndImageDir creates a new UI instance with the specified image path, board size, game mode, and image directory.
func NewUIWithGameAndImageDir(imagePath string, rows, cols int, mode core.GameType, imageDir string) (*UI, error) {
	puzzleSession, err := session.New(imagePath, imageDir, rows, cols, mode)
	if err != nil {
		return nil, err
	}
	return &UI{
		Play:          puzzleSession.Play(),
		Session:       puzzleSession,
		touches:       map[ebiten.TouchID]*touch{},
		lastTouchTime: time.Time{},
	}, nil
}

func (u *UI) resetAfterSessionAction() {
	u.Play = u.Session.Play()
	u.selected = false
	u.wonAt = time.Time{}
	u.winBannerUntil = time.Time{}
	u.winScreen = false
	u.pan = nil
	u.mousePressed = false
	u.invalidUntil = time.Time{}
	u.startedAt = time.Time{}
	u.elapsed = 0
	u.timerStarted = false
	u.timerRunning = false
	u.paused = false
	u.imagePicker = false
}

func (u *UI) replayImage() error {
	if err := u.Session.Replay(); err != nil {
		return err
	}
	u.resetAfterSessionAction()
	return nil
}

func (u *UI) nextImage() error {
	if err := u.Session.Next(); err != nil {
		return err
	}
	u.resetAfterSessionAction()
	return nil
}

func (u *UI) pauseGame() {
	u.paused = true
	u.mousePressed = false
	u.pan = nil
	u.stopTimer()
}

func (u *UI) resumeGame() {
	u.paused = false
	if u.timerStarted && !u.winScreen {
		u.startedAt = time.Now()
		u.timerRunning = true
	}
}

func (u *UI) openImagePicker() {
	u.imagePicker = true
	u.imageChoice = u.Session.ImageIndex()
}

func (u *UI) selectImage(index int) error {
	images := u.Session.Images()
	if index < 0 || index >= len(images) {
		return fmt.Errorf("image selection out of bounds")
	}
	if err := u.Session.Select(images[index]); err != nil {
		return err
	}
	u.resetAfterSessionAction()
	return nil
}

func (u *UI) handleClassicSelection(x, y int) {
	if row, col, ok := u.tileAtPoint(x, y); ok {
		if !u.selected {
			u.selected = true
			u.selectedRow = row
			u.selectedCol = col
			return
		}
		if row == u.selectedRow && col == u.selectedCol {
			u.selected = false
			return
		}
		moveCount := u.Play.MoveCount
		err := u.Play.SwapTiles(u.selectedRow, u.selectedCol, row, col)
		u.recordMove(moveCount, err)
		if err == nil {
			u.selected = false
		}
	}
}

func (u *UI) handleSliderSelection(x, y int) {
	if row, col, ok := u.tileAtPoint(x, y); ok {
		moveCount := u.Play.MoveCount
		err := u.Play.SwapWithEmpty(row, col)
		u.recordMove(moveCount, err)
		if err != nil {
			u.markInvalid(row, col)
		}
	}
}

func (u *UI) recordMove(previousCount int, err error) {
	if err == nil && u.Play.MoveCount > previousCount && !u.timerStarted {
		u.startedAt = time.Now()
		u.timerStarted = true
		u.timerRunning = true
	}
}

func (u *UI) elapsedTime() time.Duration {
	if u.timerRunning {
		return u.elapsed + time.Since(u.startedAt)
	}
	return u.elapsed
}

func (u *UI) stopTimer() {
	if u.timerRunning {
		u.elapsed = u.elapsedTime()
		u.timerRunning = false
	}
}

func (u *UI) markInvalid(row, col int) {
	u.invalidRow = row
	u.invalidCol = col
	u.invalidUntil = time.Now().Add(250 * time.Millisecond)
}

func (u *UI) handleSliderDrag(x, y int) {
	deltaX, deltaY := x-u.mouseOriginX, y-u.mouseOriginY
	moveCount := u.Play.MoveCount
	var err error
	if abs(deltaX) < abs(deltaY) {
		if deltaY > 0 {
			err = u.Play.Up()
		} else {
			err = u.Play.Down()
		}
	} else {
		if deltaX > 0 {
			err = u.Play.Left()
		} else {
			err = u.Play.Right()
		}
	}
	u.recordMove(moveCount, err)
	if err != nil {
		if row, col, ok := u.tileAtPoint(u.mouseOriginX, u.mouseOriginY); ok {
			u.markInvalid(row, col)
		}
	}
}

func (u *UI) resolveTouches() {
	released := false

	// What touches have just ended?
	for id := range u.touches {
		if inpututil.IsTouchJustReleased(id) {
			released = true

			defer func() {
				if u.pan != nil && id == u.pan.id {
					u.pan = nil
				}

				delete(u.touches, id)
			}()
		}
	}

	// What touches are new in this frame?
	u.touchIDs = inpututil.AppendJustPressedTouchIDs(u.touchIDs[:0])
	for _, id := range u.touchIDs {
		x, y := ebiten.TouchPosition(id)
		u.touches[id] = &touch{
			originX: x, originY: y,
			currX: x, currY: y,
		}
	}

	u.touchIDs = ebiten.AppendTouchIDs(u.touchIDs[:0])

	// Update the current position of any touches that have
	// neither begun nor ended in this frame.
	for _, id := range u.touchIDs {
		t := u.touches[id]
		t.currX, t.currY = ebiten.TouchPosition(id)
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		u.mousePressed = true
		u.mouseOriginX, u.mouseOriginY = ebiten.CursorPosition()
	}
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) && u.mousePressed {
		u.mousePressed = false
		x, y := ebiten.CursorPosition()
		if u.Play.Mode == core.ClassicMode {
			u.handleClassicSelection(x, y)
		} else if abs(x-u.mouseOriginX) > 8 || abs(y-u.mouseOriginY) > 8 {
			u.handleSliderDrag(x, y)
		} else {
			u.handleSliderSelection(x, y)
		}
		return
	}

	if u.Play.Mode == core.ClassicMode {
		if released {
			for id := range u.touches {
				if !inpututil.IsTouchJustReleased(id) {
					continue
				}
				x, y := ebiten.TouchPosition(id)
				u.handleClassicSelection(x, y)
			}
			return
		}
	}

	if len(u.touches) == 1 && len(u.touchIDs) == 1 {
		id := u.touchIDs[0]
		t := u.touches[id]
		if u.pan == nil {

			diff := math.Abs(distance(t.originX, t.originY, t.currX, t.currY))
			if diff > 1 {
				u.pan = &pan{
					id:      id,
					originX: t.originX,
					originY: t.originY,
					prevX:   t.originX,
					prevY:   t.originY,
				}
			}
		}
	}

	// Trigger game moves when any pan touch has ended.
	if u.pan != nil {
		if !released {
			u.currX, u.currY = ebiten.TouchPosition(u.pan.id)
		}

		deltaX, deltaY := u.currX-u.pan.prevX, u.currY-u.pan.prevY

		switch {
		case deltaX > 0 && abs(deltaX) >= abs(deltaY) && released:
			if u.Play.Mode != core.ClassicMode {
				moveCount := u.Play.MoveCount
				err := u.Play.Left()
				u.recordMove(moveCount, err)
			}
		case deltaX < 0 && abs(deltaX) >= abs(deltaY) && released:
			if u.Play.Mode != core.ClassicMode {
				moveCount := u.Play.MoveCount
				err := u.Play.Right()
				u.recordMove(moveCount, err)
			}
		case deltaY > 0 && abs(deltaY) >= abs(deltaX) && released:
			if u.Play.Mode != core.ClassicMode {
				moveCount := u.Play.MoveCount
				err := u.Play.Up()
				u.recordMove(moveCount, err)
			}
		case deltaY < 0 && abs(deltaY) >= abs(deltaX) && released:
			if u.Play.Mode != core.ClassicMode {
				moveCount := u.Play.MoveCount
				err := u.Play.Down()
				u.recordMove(moveCount, err)
			}
		}
	}
}

func (u *UI) tileAtPoint(x, y int) (int, int, bool) {
	if u.Play == nil {
		return 0, 0, false
	}
	screenWidth, screenHeight := u.screenSize()
	boardX, boardY, _, _, scale := u.boardGeometry(screenWidth, screenHeight)
	if float64(x) < boardX || float64(y) < boardY {
		return 0, 0, false
	}
	col := int((float64(x) - boardX) / (float64(u.Play.TSize.X) * scale))
	row := int((float64(y) - boardY) / (float64(u.Play.TSize.Y) * scale))
	if row < 0 || row >= u.Play.Rows || col < 0 || col >= u.Play.Cols {
		return 0, 0, false
	}
	return row, col, true
}

func (u *UI) boardGeometry(screenWidth, screenHeight int) (boardX, boardY, boardWidth, boardHeight, scale float64) {
	imageWidth := float64(u.Play.Size.X)
	imageHeight := float64(u.Play.Size.Y)
	availableWidth := float64(screenWidth - 80)
	availableHeight := float64(screenHeight - 80)
	widthScale := availableWidth / imageWidth
	heightScale := availableHeight / imageHeight

	scale = math.Min(widthScale, heightScale)
	if scale > 1 {
		scale = 1
	}
	if scale <= 0 {
		scale = 1
	}

	boardWidth = imageWidth * scale
	boardHeight = imageHeight * scale
	boardX = (float64(screenWidth) - boardWidth) / 2
	boardY = (float64(screenHeight) - boardHeight) / 2
	return
}

const (
	winActionNext      = "next"
	winActionReplay    = "replay"
	pauseActionResume  = "resume"
	pauseActionRestart = "restart"
	pauseActionImages  = "images"
	pauseActionQuit    = "quit"
	pauseActionBack    = "back"
)

func (u *UI) winActionAt(x, y int) string {
	screenWidth, screenHeight := u.screenSize()
	buttonWidth := 180
	buttonHeight := 50
	buttonY := screenHeight/2 + 80
	if y < buttonY || y > buttonY+buttonHeight {
		return ""
	}
	if x >= screenWidth/2-buttonWidth-20 && x <= screenWidth/2-20 {
		return winActionNext
	}
	if x >= screenWidth/2+20 && x <= screenWidth/2+buttonWidth+20 {
		return winActionReplay
	}
	return ""
}

func (u *UI) updateWinActions() error {
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		switch u.winActionAt(x, y) {
		case winActionNext:
			return u.nextImage()
		case winActionReplay:
			return u.replayImage()
		}
	}
	return nil
}

func (u *UI) pauseActionAt(x, y int) string {
	screenWidth, screenHeight := u.screenSize()
	buttonWidth := 240
	buttonHeight := 44
	buttonX := screenWidth/2 - buttonWidth/2
	firstY := screenHeight/2 - 100
	actions := []string{pauseActionResume, pauseActionRestart, pauseActionImages, pauseActionQuit}
	for index, action := range actions {
		buttonY := firstY + index*60
		if x >= buttonX && x <= buttonX+buttonWidth && y >= buttonY && y <= buttonY+buttonHeight {
			return action
		}
	}
	return ""
}

func (u *UI) imageChoiceAt(x, y int) int {
	screenWidth, _ := u.screenSize()
	rowHeight := 36
	listWidth := 520
	listX := screenWidth/2 - listWidth/2
	listY := 100
	if x < listX || x > listX+listWidth || y < listY {
		return -1
	}
	index := (y - listY) / rowHeight
	if index < 0 || index >= len(u.Session.Images()) {
		return -1
	}
	return index
}

func (u *UI) imagePickerBackAt(x, y int) bool {
	screenWidth, screenHeight := u.screenSize()
	return x >= screenWidth/2-100 && x <= screenWidth/2+100 && y >= screenHeight-80 && y <= screenHeight-36
}

func (u *UI) handlePauseAction(action string) error {
	switch action {
	case pauseActionResume:
		u.resumeGame()
	case pauseActionRestart:
		return u.replayImage()
	case pauseActionImages:
		u.openImagePicker()
	case pauseActionQuit:
		return fmt.Errorf("Quit")
	}
	return nil
}

func (u *UI) updatePauseMenu() error {
	if u.imagePicker {
		images := u.Session.Images()
		if inpututil.IsKeyJustPressed(ebiten.KeyUp) && len(images) > 0 {
			u.imageChoice = (u.imageChoice - 1 + len(images)) % len(images)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyDown) && len(images) > 0 {
			u.imageChoice = (u.imageChoice + 1) % len(images)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			return u.selectImage(u.imageChoice)
		}
		if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			if index := u.imageChoiceAt(x, y); index >= 0 {
				return u.selectImage(index)
			}
			if u.imagePickerBackAt(x, y) {
				u.imagePicker = false
			}
		}
		u.touchIDs = inpututil.AppendJustReleasedTouchIDs(u.touchIDs[:0])
		for _, id := range u.touchIDs {
			x, y := ebiten.TouchPosition(id)
			if index := u.imageChoiceAt(x, y); index >= 0 {
				return u.selectImage(index)
			}
			if u.imagePickerBackAt(x, y) {
				u.imagePicker = false
			}
		}
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		u.resumeGame()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		return u.replayImage()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		u.openImagePicker()
		return nil
	}
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		return u.handlePauseAction(u.pauseActionAt(x, y))
	}
	u.touchIDs = inpututil.AppendJustReleasedTouchIDs(u.touchIDs[:0])
	for _, id := range u.touchIDs {
		x, y := ebiten.TouchPosition(id)
		if err := u.handlePauseAction(u.pauseActionAt(x, y)); err != nil {
			return err
		}
	}
	return nil
}

func (u *UI) enterWinScreen() {
	if u.winScreen {
		return
	}
	now := time.Now()
	u.stopTimer()
	u.winScreen = true
	u.wonAt = now
	u.winBannerUntil = now.Add(3 * time.Second)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Update proceeds the UI state.
// Update is called every tick (1/60 [s] by default).
func (u *UI) Update() error {
	// Write your UI's logical update.
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		log.Printf("key F11 pressed; toggling fullscreen")
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		log.Printf("key Q pressed; quitting")
		return fmt.Errorf("Quit")
	}

	if !u.winScreen && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if u.paused {
			if u.imagePicker {
				u.imagePicker = false
			} else {
				u.resumeGame()
			}
		} else {
			u.pauseGame()
		}
		return nil
	}
	if u.paused {
		return u.updatePauseMenu()
	}

	nPressed := ebiten.IsKeyPressed(ebiten.KeyN)
	if nPressed && !u.nWasPressed {
		u.nWasPressed = true
		log.Printf("key N pressed; current image=%q index=%d/%d", u.Session.ImagePath(), u.Session.ImageIndex(), u.Session.ImageCount())
		if err := u.nextImage(); err != nil {
			log.Printf("next image failed: %v", err)
			return err
		}
		log.Printf("next image started: %q", u.Session.ImagePath())
		return nil
	}
	if !nPressed {
		u.nWasPressed = false
	}

	rPressed := ebiten.IsKeyPressed(ebiten.KeyR)
	if rPressed && !u.rWasPressed {
		u.rWasPressed = true
		log.Printf("key R pressed; current image=%q", u.Session.ImagePath())
		if err := u.replayImage(); err != nil {
			log.Printf("replay failed: %v", err)
			return err
		}
		log.Printf("replay started: %q", u.Session.ImagePath())
		return nil
	}
	if !rPressed {
		u.rWasPressed = false
	}
	if u.winScreen {
		return u.updateWinActions()
	}

	u.resolveTouches()
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		if u.Play.Mode == core.ClassicMode {
			return nil
		}
		moveCount := u.Play.MoveCount
		err := u.Play.Up()
		u.recordMove(moveCount, err)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		if u.Play.Mode == core.ClassicMode {
			return nil
		}
		moveCount := u.Play.MoveCount
		err := u.Play.Down()
		u.recordMove(moveCount, err)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
		if u.Play.Mode == core.ClassicMode {
			return nil
		}
		moveCount := u.Play.MoveCount
		err := u.Play.Right()
		u.recordMove(moveCount, err)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		if u.Play.Mode == core.ClassicMode {
			return nil
		}
		moveCount := u.Play.MoveCount
		err := u.Play.Left()
		u.recordMove(moveCount, err)
	}
	if u.Play.IsWin() {
		u.enterWinScreen()
	}

	return nil
}

// Draw draws the UI screen.
// Draw is called every frame (typically 1/60[s] for 60Hz display).
func (u *UI) Draw(screen *ebiten.Image) {
	screenWidth, screenHeight := screen.Bounds().Dx(), screen.Bounds().Dy()
	boardX, boardY, _, _, scale := u.boardGeometry(screenWidth, screenHeight)

	if u.winScreen {
		if time.Now().Before(u.winBannerUntil) {
			screen.Clear()
			img := loadImage("win")
			screen.DrawImage(img, nil)
			return
		}

		full := ebiten.NewImageFromImage(u.Play.Image)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(boardX, boardY)
		screen.DrawImage(full, op)
		u.drawWinActions(screen, screenWidth, screenHeight)
		u.drawStats(screen)
		return
	}

	instructions := loadImage("instructions")
	opInstructions := &ebiten.DrawImageOptions{}
	opInstructions.GeoM.Translate(float64(screenWidth)-220, 20)
	opInstructions.GeoM.Scale(0.5, 0.5)

	screen.DrawImage(instructions, opInstructions)
	u.drawStats(screen)
	for x, row := range u.Play.Table {
		for y, value := range row {
			if value == 0 {
				continue
			}
			img := ebiten.NewImageFromImage(u.Play.Tiles[value-1])
			op := &ebiten.DrawImageOptions{}
			fX := float64(x)
			fY := float64(y)
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(boardX+float64(u.Play.TSize.X)*scale*fY, boardY+float64(u.Play.TSize.Y)*scale*fX)
			screen.DrawImage(img, op)

			if time.Now().Before(u.invalidUntil) && x == u.invalidRow && y == u.invalidCol {
				overlay := ebiten.NewImage(u.Play.TSize.X, u.Play.TSize.Y)
				overlay.Fill(color.RGBA{R: 255, G: 70, B: 70, A: 110})
				overlayOp := &ebiten.DrawImageOptions{}
				overlayOp.GeoM.Scale(scale, scale)
				overlayOp.GeoM.Translate(boardX+float64(u.Play.TSize.X)*scale*fY, boardY+float64(u.Play.TSize.Y)*scale*fX)
				screen.DrawImage(overlay, overlayOp)
			}

			if u.Play.Mode == core.ClassicMode && u.selected && x == u.selectedRow && y == u.selectedCol {
				overlay := ebiten.NewImage(u.Play.TSize.X, u.Play.TSize.Y)
				overlay.Fill(color.RGBA{R: 255, G: 235, B: 80, A: 90})
				overlayOp := &ebiten.DrawImageOptions{}
				overlayOp.GeoM.Scale(scale, scale)
				overlayOp.GeoM.Translate(boardX+float64(u.Play.TSize.X)*scale*fY, boardY+float64(u.Play.TSize.Y)*scale*fX)
				screen.DrawImage(overlay, overlayOp)

				border := ebiten.NewImage(u.Play.TSize.X, u.Play.TSize.Y)
				for ix := 0; ix < u.Play.TSize.X; ix++ {
					for iy := 0; iy < u.Play.TSize.Y; iy++ {
						if ix < 4 || ix > u.Play.TSize.X-5 || iy < 4 || iy > u.Play.TSize.Y-5 {
							border.Set(ix, iy, color.RGBA{R: 255, G: 128, B: 0, A: 255})
						} else {
							border.Set(ix, iy, color.RGBA{A: 0})
						}
					}
				}
				borderOp := &ebiten.DrawImageOptions{}
				borderOp.GeoM.Scale(scale, scale)
				borderOp.GeoM.Translate(boardX+float64(u.Play.TSize.X)*scale*fY, boardY+float64(u.Play.TSize.Y)*scale*fX)
				screen.DrawImage(border, borderOp)
			}
		}
	}
	if u.paused {
		u.drawPauseMenu(screen)
	}
}

func (u *UI) drawStats(screen *ebiten.Image) {
	totalSeconds := int(u.elapsedTime() / time.Second)
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60
	stats := fmt.Sprintf("Moves: %d\nTime: %02d:%02d", u.Play.MoveCount, minutes, seconds)
	ebitenutil.DebugPrintAt(screen, stats, 20, 20)
}

func (u *UI) drawPauseMenu(screen *ebiten.Image) {
	screenWidth, screenHeight := screen.Bounds().Dx(), screen.Bounds().Dy()
	vector.DrawFilledRect(screen, 0, 0, float32(screenWidth), float32(screenHeight), color.RGBA{A: 190}, true)
	if u.imagePicker {
		ebitenutil.DebugPrintAt(screen, "Choose image", screenWidth/2-55, 54)
		listWidth := 520
		listX := screenWidth/2 - listWidth/2
		listY := 100
		rowHeight := 36
		for index, path := range u.Session.Images() {
			rowY := listY + index*rowHeight
			if index == u.imageChoice {
				vector.DrawFilledRect(screen, float32(listX), float32(rowY), float32(listWidth), float32(rowHeight-2), color.RGBA{R: 55, G: 90, B: 150, A: 255}, true)
			}
			ebitenutil.DebugPrintAt(screen, filepath.Base(path), listX+16, rowY+10)
		}
		vector.DrawFilledRect(screen, float32(screenWidth/2-100), float32(screenHeight-80), 200, 44, color.RGBA{R: 90, G: 90, B: 90, A: 255}, true)
		ebitenutil.DebugPrintAt(screen, "Back", screenWidth/2-16, screenHeight-64)
		return
	}

	ebitenutil.DebugPrintAt(screen, "Paused", screenWidth/2-28, screenHeight/2-150)
	actions := []struct {
		label string
		color color.RGBA
	}{
		{"Resume", color.RGBA{R: 45, G: 120, B: 75, A: 255}},
		{"Restart", color.RGBA{R: 55, G: 90, B: 150, A: 255}},
		{"Choose image", color.RGBA{R: 95, G: 80, B: 145, A: 255}},
		{"Quit", color.RGBA{R: 145, G: 65, B: 65, A: 255}},
	}
	buttonWidth := 240
	buttonHeight := 44
	buttonX := screenWidth/2 - buttonWidth/2
	firstY := screenHeight/2 - 100
	for index, action := range actions {
		buttonY := firstY + index*60
		vector.DrawFilledRect(screen, float32(buttonX), float32(buttonY), float32(buttonWidth), float32(buttonHeight), action.color, true)
		ebitenutil.DebugPrintAt(screen, action.label, buttonX+buttonWidth/2-len(action.label)*3, buttonY+15)
	}
}

func (u *UI) drawWinActions(screen *ebiten.Image, screenWidth, screenHeight int) {
	buttonWidth := 180
	buttonHeight := 50
	buttonY := screenHeight/2 + 80
	nextX := screenWidth/2 - buttonWidth - 20
	replayX := screenWidth/2 + 20

	vector.DrawFilledRect(screen, 0, 0, float32(screenWidth), float32(screenHeight), color.RGBA{A: 150}, true)
	ebitenutil.DebugPrintAt(screen, "Puzzle solved!", screenWidth/2-70, screenHeight/2-50)
	vector.DrawFilledRect(screen, float32(nextX), float32(buttonY), float32(buttonWidth), float32(buttonHeight), color.RGBA{R: 45, G: 120, B: 75, A: 255}, true)
	vector.DrawFilledRect(screen, float32(replayX), float32(buttonY), float32(buttonWidth), float32(buttonHeight), color.RGBA{R: 55, G: 90, B: 150, A: 255}, true)
	ebitenutil.DebugPrintAt(screen, "N  Next image", nextX+35, buttonY+20)
	ebitenutil.DebugPrintAt(screen, "R  Replay", replayX+50, buttonY+20)
}

// Layout takes the outside size (e.u., the window size) and returns the (logical) screen size.
// If you don't have to adjust the screen size with the outside size, just return a fixed size.
func (u *UI) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	if u == nil || u.Play == nil {
		return 800, 600
	}

	if outsideWidth <= 0 || outsideHeight <= 0 {
		return u.screenSize()
	}
	screenWidth, screenHeight = outsideWidth, outsideHeight
	u.layoutWidth, u.layoutHeight = screenWidth, screenHeight
	return screenWidth, screenHeight
}

func (u *UI) screenSize() (screenWidth, screenHeight int) {
	if u.layoutWidth > 0 && u.layoutHeight > 0 {
		return u.layoutWidth, u.layoutHeight
	}

	const margin = 80
	if monitor := ebiten.Monitor(); monitor != nil {
		monitorWidth, monitorHeight := monitor.Size()
		availableWidth := float64(monitorWidth - margin)
		availableHeight := float64(monitorHeight - margin)
		widthScale := availableWidth / float64(u.Play.Size.X)
		heightScale := availableHeight / float64(u.Play.Size.Y)
		scale := math.Min(1, math.Min(widthScale, heightScale))
		if scale > 0 {
			return int(float64(u.Play.Size.X)*scale) + margin, int(float64(u.Play.Size.Y)*scale) + margin
		}
	}

	return u.Play.Size.X + margin, u.Play.Size.Y + margin
}

// Render initializes and runs the game window, setting the appropriate screen size and title.
func (u *UI) Render() {
	screenWidth, screenHeight := u.Layout(0, 0)
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Puzzle Game")
	if err := ebiten.RunGame(u); err != nil {
		log.Fatal(err)
	}
}

func loadImage(name string) *ebiten.Image {
	fName := fmt.Sprintf("assets/%s.png", name)
	f, err := assets.Open(fName)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}

	return ebiten.NewImageFromImage(img)
}
