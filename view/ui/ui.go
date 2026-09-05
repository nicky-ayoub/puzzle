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
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"puzzle/config"
	"puzzle/core"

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

// ScaleMode represents the mode used to scale images within the UI.
type ScaleMode string

const (
	// ScaleFit represents the scale mode where the image fits within the layout while maintaining its aspect ratio.
	ScaleFit ScaleMode = "fit"
	// ScaleWidth represents the scale mode where the image is scaled to fit the layout width while maintaining its aspect ratio.
	ScaleWidth ScaleMode = "width"
	// ScaleHeight represents the scale mode where the image is scaled to fit the layout height while maintaining its aspect ratio.
	ScaleHeight ScaleMode = "height"
	// ScaleNone represents the scale mode where the image is not scaled.
	ScaleNone ScaleMode = "none"
)

// NormalizeScaleMode converts a string representation of the scale mode into a ScaleMode value.
func NormalizeScaleMode(mode string) (ScaleMode, error) {
	switch mode {
	case "", string(ScaleFit):
		return ScaleFit, nil
	case string(ScaleWidth):
		return ScaleWidth, nil
	case string(ScaleHeight):
		return ScaleHeight, nil
	case string(ScaleNone):
		return ScaleNone, nil
	default:
		return "", fmt.Errorf("unsupported scale mode %q: expected fit, width, height, or none", mode)
	}
}

// UI implements ebiten.UI interface.
type UI struct {
	Play         *core.Play
	ScaleMode    ScaleMode
	imagePath    string
	imageIndex   int
	images       []string
	layoutWidth  int
	layoutHeight int

	touchIDs []ebiten.TouchID
	touches  map[ebiten.TouchID]*touch
	pan      *pan

	currX, currY int
	selectedRow  int
	selectedCol  int
	selected     bool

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
	return NewUIWithGameAndScale(imagePath, rows, cols, mode, config.DefaultScale)
}

// NewUIWithGameAndScale creates a new UI instance with the specified image path, board size, game mode, and scale mode, using the default image directory ("assets").
func NewUIWithGameAndScale(imagePath string, rows, cols int, mode core.GameType, scaleMode string) (*UI, error) {
	return NewUIWithGameAndScaleAndImageDir(imagePath, rows, cols, mode, scaleMode, config.DefaultImageDir)
}

// NewUIWithGameAndScaleAndImageDir creates a new UI instance with the specified image path, board size, game mode, scale mode, and image directory.
func NewUIWithGameAndScaleAndImageDir(imagePath string, rows, cols int, mode core.GameType, scaleMode, imageDir string) (*UI, error) {
	imagePath, err := absoluteImagePath(imagePath)
	if err != nil {
		return nil, err
	}
	p, err := core.NewPlayWithMode(imagePath, rows, cols, mode)
	if err != nil {
		return nil, err
	}
	normalizedScaleMode, err := NormalizeScaleMode(scaleMode)
	if err != nil {
		return nil, err
	}
	images, err := discoverImages(imageDir)
	if err != nil {
		return nil, err
	}
	return &UI{
		Play:          p,
		ScaleMode:     normalizedScaleMode,
		imagePath:     imagePath,
		imageIndex:    imageIndex(imagePath, images),
		images:        images,
		touches:       map[ebiten.TouchID]*touch{},
		lastTouchTime: time.Time{},
	}, nil
}

func discoverImages(imageDir string) ([]string, error) {
	entries, err := os.ReadDir(imageDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read image directory %q: %w", imageDir, err)
	}

	images := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		extension := strings.ToLower(filepath.Ext(entry.Name()))
		if extension != ".png" && extension != ".jpg" && extension != ".jpeg" {
			continue
		}
		path, err := filepath.Abs(filepath.Join(imageDir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("failed to resolve image path %q: %w", entry.Name(), err)
		}
		images = append(images, filepath.Clean(path))
	}
	sort.Strings(images)
	return images, nil
}

func absoluteImagePath(path string) (string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to resolve image path %q: %w", path, err)
	}
	return filepath.Clean(absolutePath), nil
}

func imageIndex(path string, images []string) int {
	key, err := absoluteImagePath(path)
	if err != nil {
		return -1
	}
	for index, imagePath := range images {
		if key == filepath.Clean(imagePath) {
			return index
		}
	}
	return -1
}

func (u *UI) startImage(path string) error {
	path, err := absoluteImagePath(path)
	if err != nil {
		return err
	}
	play, err := core.NewPlayWithMode(path, u.Play.Rows, u.Play.Cols, u.Play.Mode)
	if err != nil {
		return err
	}
	u.Play = play
	u.imagePath = path
	u.imageIndex = imageIndex(path, u.images)
	u.selected = false
	u.wonAt = time.Time{}
	u.winBannerUntil = time.Time{}
	u.winScreen = false
	u.pan = nil
	return nil
}

func (u *UI) replayImage() error {
	return u.startImage(u.imagePath)
}

func (u *UI) nextImage() error {
	if len(u.images) == 0 {
		return fmt.Errorf("no images available for next image")
	}
	index := u.imageIndex + 1
	if index < 0 || index >= len(u.images) {
		index = 0
	}
	return u.startImage(u.images[index])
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
		if err := u.Play.SwapTiles(u.selectedRow, u.selectedCol, row, col); err == nil {
			u.selected = false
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

	if u.Play.Mode == core.ClassicMode {
		if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			u.handleClassicSelection(x, y)
			return
		}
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
				u.Play.Left()
			}
		case deltaX < 0 && abs(deltaX) >= abs(deltaY) && released:
			if u.Play.Mode != core.ClassicMode {
				u.Play.Right()
			}
		case deltaY > 0 && abs(deltaY) >= abs(deltaX) && released:
			if u.Play.Mode != core.ClassicMode {
				u.Play.Up()
			}
		case deltaY < 0 && abs(deltaY) >= abs(deltaX) && released:
			if u.Play.Mode != core.ClassicMode {
				u.Play.Down()
			}
		}
	}
}

func (u *UI) tileAtPoint(x, y int) (int, int, bool) {
	if u.Play == nil {
		return 0, 0, false
	}
	screenWidth, screenHeight := u.Layout(0, 0)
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

	switch u.ScaleMode {
	case ScaleWidth:
		scale = widthScale
	case ScaleHeight:
		scale = heightScale
	case ScaleNone:
		scale = 1
	default:
		scale = math.Min(widthScale, heightScale)
	}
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
	winActionNext   = "next"
	winActionReplay = "replay"
)

func (u *UI) winActionAt(x, y int) string {
	screenWidth, screenHeight := u.Layout(0, 0)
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

func (u *UI) enterWinScreen() {
	if u.winScreen {
		return
	}
	now := time.Now()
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

	nPressed := ebiten.IsKeyPressed(ebiten.KeyN)
	if nPressed && !u.nWasPressed {
		u.nWasPressed = true
		log.Printf("key N pressed; win screen active=%t; current image=%q index=%d/%d", u.winScreen, u.imagePath, u.imageIndex, len(u.images))
		if u.winScreen {
			if err := u.nextImage(); err != nil {
				log.Printf("next image failed: %v", err)
				return err
			}
			log.Printf("next image started: %q", u.imagePath)
			return nil
		}
		log.Printf("key N ignored because the win screen is inactive")
	}
	if !nPressed {
		u.nWasPressed = false
	}

	rPressed := ebiten.IsKeyPressed(ebiten.KeyR)
	if rPressed && !u.rWasPressed {
		u.rWasPressed = true
		log.Printf("key R pressed; win screen active=%t; current image=%q", u.winScreen, u.imagePath)
		if u.winScreen {
			if err := u.replayImage(); err != nil {
				log.Printf("replay failed: %v", err)
				return err
			}
			log.Printf("replay started: %q", u.imagePath)
			return nil
		}
		log.Printf("key R ignored because the win screen is inactive")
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
		u.Play.Up()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		if u.Play.Mode == core.ClassicMode {
			return nil
		}
		u.Play.Down()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
		if u.Play.Mode == core.ClassicMode {
			return nil
		}
		u.Play.Right()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		if u.Play.Mode == core.ClassicMode {
			return nil
		}
		u.Play.Left()
	}
	if u.Play.IsWin() {
		u.enterWinScreen()
	}

	return nil
}

// Draw draws the UI screen.
// Draw is called every frame (typically 1/60[s] for 60Hz display).
func (u *UI) Draw(screen *ebiten.Image) {
	screenWidth, screenHeight := u.Layout(0, 0)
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
		return
	}

	instructions := loadImage("instructions")
	opInstructions := &ebiten.DrawImageOptions{}
	opInstructions.GeoM.Translate(float64(screenWidth)-220, 20)
	opInstructions.GeoM.Scale(0.5, 0.5)

	screen.DrawImage(instructions, opInstructions)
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

	if u.ScaleMode == ScaleNone {
		screenWidth, screenHeight = u.Play.Size.X+80, u.Play.Size.Y+80
	} else if outsideWidth <= 0 || outsideHeight <= 0 {
		if u.layoutWidth > 0 && u.layoutHeight > 0 {
			return u.layoutWidth, u.layoutHeight
		}
		screenWidth, screenHeight = u.Play.Size.X+80, u.Play.Size.Y+80
	} else {
		_, _, boardWidth, boardHeight, _ := u.boardGeometry(outsideWidth, outsideHeight)
		screenWidth, screenHeight = int(boardWidth)+80, int(boardHeight)+80
	}
	u.layoutWidth, u.layoutHeight = screenWidth, screenHeight
	return screenWidth, screenHeight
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
