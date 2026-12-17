package fyne

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"puzzle/application"
	"puzzle/core"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"github.com/anthonynsimon/bild/transform"
)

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
	case core.RotateMode:
		b.ui.handleRotateSelection(row, col)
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
	board        *puzzleBoard
	objects      []fyne.CanvasObject
	rotatedTiles map[image.Image][]image.Image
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
	if r.rotatedTiles == nil {
		r.rotatedTiles = make(map[image.Image][]image.Image)
	}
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

			tile := canvas.NewImageFromImage(tileImageForState(
				state, value, row, col, r.rotatedTiles,
			))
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

func tileImageForState(
	state application.State,
	value, row, col int,
	rotatedTiles map[image.Image][]image.Image,
) image.Image {
	tile := state.Tiles[value-1]
	if state.Mode != core.RotateMode ||
		row < 0 || row >= len(state.Rotations) ||
		col < 0 || col >= len(state.Rotations[row]) ||
		state.Rotations[row][col] < 0 ||
		state.Rotations[row][col] > 3 {
		return tile
	}
	rotation := state.Rotations[row][col]
	variants := rotatedTiles[tile]
	if variants == nil {
		variants = precomputeRotatedTile(tile)
		rotatedTiles[tile] = variants
	}
	return variants[rotation]
}

func precomputeRotatedTile(tile image.Image) []image.Image {
	bounds := tile.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	normalized := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(normalized, normalized.Bounds(), tile, bounds.Min, draw.Src)
	variants := []image.Image{normalized}
	for angle := 90; angle <= 270; angle += 90 {
		rotated := transform.Rotate(
			normalized,
			float64(angle),
			&transform.RotationOptions{ResizeBounds: true},
		)
		variants = append(variants, transform.Resize(
			rotated, width, height, transform.NearestNeighbor,
		))
	}
	return variants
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
