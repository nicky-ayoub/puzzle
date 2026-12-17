package core_test

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"puzzle/core"
	"puzzle/imagedata"

	"github.com/golangFame/imageslicer"
	"github.com/stretchr/testify/assert"
)

func testImageAssets(t *testing.T, rows, cols int) imagedata.ImageSet {
	t.Helper()
	const tileSize = 10
	source := image.NewRGBA(image.Rect(0, 0, cols*tileSize, rows*tileSize))
	tiles := make([]image.Image, rows*cols)
	for i := range tiles {
		tiles[i] = image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
	}
	return imagedata.ImageSet{
		Image: source,
		Tiles: tiles,
		Size:  source.Bounds().Size(),
		TSize: image.Pt(tileSize, tileSize),
	}
}

func Test_NewPlay_ReturnAValidPlay(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	projectRoot := filepath.Dir(cwd)
	if err := os.Chdir(projectRoot); err != nil {
		t.Fatalf("failed to change to project root: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	p, err := core.NewPlay(testImageAssets(t, 3, 3), 3, 3, core.SliderMode)
	assert.NoError(t, err)

	assert.Equal(t, 3, p.Rows)
	assert.Equal(t, 3, p.Cols)
	assert.Len(t, p.Table, 3)
	assert.NotNil(t, p.Tiles)
	assert.NotEqual(t, p.Table, core.DefaultSolvedTable(3, 3))
}

func Test_NewPlayDoesNotStartSolved(t *testing.T) {
	imageSet := testImageAssets(t, 3, 3)
	for _, mode := range []core.GameType{core.SliderMode, core.ClassicMode, core.RotateMode} {
		for i := 0; i < 20; i++ {
			play, err := core.NewPlay(imageSet, 3, 3, mode)
			if err != nil {
				t.Fatal(err)
			}

			if play.IsWin() {
				t.Fatalf("NewPlay(%q) returned an already-solved board", mode)
			}
		}
	}
}

func Test_RotateModeStartsEveryTileAtNonZeroRotation(t *testing.T) {
	imageSet := testImageAssets(t, 3, 3)
	for i := 0; i < 20; i++ {
		play, err := core.NewPlay(imageSet, 3, 3, core.RotateMode)
		if err != nil {
			t.Fatal(err)
		}
		for row, rotations := range play.Rotations {
			for col, rotation := range rotations {
				if rotation == 0 {
					t.Fatalf("RotateMode tile at (%d,%d) starts at 0 degrees", row, col)
				}
			}
		}
	}
}

func Test_NewPlayWithSize_AllowsValidSizes(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	projectRoot := filepath.Dir(cwd)
	if err := os.Chdir(projectRoot); err != nil {
		t.Fatalf("failed to change to project root: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	p, err := core.NewPlay(testImageAssets(t, 4, 4), 4, 4, core.SliderMode)
	assert.NoError(t, err)
	assert.Equal(t, 4, p.Rows)
	assert.Equal(t, 4, p.Cols)
	assert.Len(t, p.Table, 4)
	assert.Len(t, p.Table[0], 4)
}

func Test_ImageslicerGridOrder_UsesRowsThenColumns(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1200, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 1200; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 255, A: 255})
		}
	}

	tiles := imageslicer.Slice(img, imageslicer.Grid{3, 5})
	assert.Len(t, tiles, 15)
	assert.Equal(t, 240, tiles[0].Bounds().Dx())
	assert.Equal(t, 100, tiles[0].Bounds().Dy())
}

func Test_NormalizeGameType_AllowsSupportedModes(t *testing.T) {
	mode, err := core.NormalizeGameType("slider")
	assert.NoError(t, err)
	assert.Equal(t, core.SliderMode, mode)

	mode, err = core.NormalizeGameType("classic")
	assert.NoError(t, err)
	assert.Equal(t, core.ClassicMode, mode)

	mode, err = core.NormalizeGameType("rotate")
	assert.NoError(t, err)
	assert.Equal(t, core.RotateMode, mode)

	_, err = core.NormalizeGameType("unknown")
	assert.Error(t, err)
}

func Test_RotateTile_UpdatesOrientationAndMoveCount(t *testing.T) {
	p := core.Play{
		Rows:      3,
		Cols:      3,
		Mode:      core.RotateMode,
		Rotations: [][]int{{0, 1, 2}, {3, 0, 1}, {2, 3, 0}},
	}

	assert.NoError(t, p.RotateTile(0, 1))
	assert.Equal(t, 2, p.Rotations[0][1])
	assert.Equal(t, 1, p.MoveCount)

	p.Rotations[0][1] = 3
	assert.NoError(t, p.RotateTile(0, 1))
	assert.Zero(t, p.Rotations[0][1])
	assert.Equal(t, 2, p.MoveCount)

	assert.Error(t, p.RotateTile(-1, 0))
	assert.Equal(t, 2, p.MoveCount)
}

func Test_RotateMode_IsWinWhenEveryTileIsUpright(t *testing.T) {
	p := core.Play{
		Rows:      2,
		Cols:      2,
		Mode:      core.RotateMode,
		Rotations: [][]int{{0, 0}, {0, 0}},
	}
	assert.True(t, p.IsWin())

	p.Rotations[1][1] = 1
	assert.False(t, p.IsWin())
}

func Test_NewPlayWithMode_ClassicUsesAllTilesWithoutEmptySlot(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	projectRoot := filepath.Dir(cwd)
	if err := os.Chdir(projectRoot); err != nil {
		t.Fatalf("failed to change to project root: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	p, err := core.NewPlay(testImageAssets(t, 3, 3), 3, 3, core.ClassicMode)
	assert.NoError(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, core.ClassicMode, p.Mode)
	for _, row := range p.Table {
		for _, value := range row {
			assert.NotZero(t, value)
		}
	}

	seen := make(map[int]bool)
	for _, row := range p.Table {
		for _, value := range row {
			assert.False(t, seen[value])
			seen[value] = true
		}
	}
	assert.Len(t, seen, 9)
	assert.Equal(t, 9, len(seen))
}

func Test_SwapWithEmpty_AllowsAdjacentClassicSwap(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 0, 5}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 1,
	}

	err := p.SwapWithEmpty(0, 1)
	assert.NoError(t, err)
	assert.Equal(t, [][]int{{1, 0, 3}, {4, 2, 5}, {6, 7, 8}}, p.Table)
	assert.Equal(t, 0, p.EmptyRow)
	assert.Equal(t, 1, p.EmptyCol)
}

func Test_PlayMoveCount_TracksValidMovesOnly(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 0, 5}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 1,
	}

	assert.Error(t, p.SwapWithEmpty(0, 0))
	assert.Zero(t, p.MoveCount)

	assert.NoError(t, p.SwapWithEmpty(0, 1))
	assert.Equal(t, 1, p.MoveCount)

	assert.Error(t, p.Up())
	assert.Equal(t, 1, p.MoveCount)

	assert.NoError(t, p.SwapTiles(0, 0, 2, 2))
	assert.Equal(t, 2, p.MoveCount)
}

func Test_SwapTiles_AllowsTwoTileSwap(t *testing.T) {
	p := core.Play{
		Rows: 3,
		Cols: 3,
		Table: [][]int{
			{1, 2, 3},
			{4, 5, 6},
			{7, 8, 0},
		},
		EmptyRow: 2,
		EmptyCol: 2,
	}

	err := p.SwapTiles(0, 0, 2, 2)
	assert.NoError(t, err)
	assert.Equal(t, [][]int{{0, 2, 3}, {4, 5, 6}, {7, 8, 1}}, p.Table)
}

func Test_NewPlayWithSize_RejectsInvalidSizes(t *testing.T) {
	_, err := core.NewPlay(imagedata.ImageSet{}, 2, 3, core.SliderMode)
	assert.Error(t, err)

	_, err = core.NewPlay(imagedata.ImageSet{}, 3, 16, core.SliderMode)
	assert.Error(t, err)
}

func Test_IsWin_FalseWhenPlayTableIsNotDefaultTable(t *testing.T) {
	p := core.Play{Rows: 3, Cols: 3, Table: [][]int{{3, 2, 1}, {4, 5, 6}, {7, 8, 0}}}

	assert.False(t, p.IsWin())
}

func Test_IsWin_TrueWhenPlayTableIsDefaultTable(t *testing.T) {
	p := core.Play{Rows: 3, Cols: 3, Table: core.DefaultSolvedTable(3, 3)}

	assert.True(t, p.IsWin())
}

func Test_Up(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 0, 5}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 1,
	}
	err := p.Up()
	assert.Nil(t, err)
	assert.Equal(t, [][]int{{1, 0, 3}, {4, 2, 5}, {6, 7, 8}}, p.Table)
	assert.Equal(t, 0, p.EmptyRow)
	assert.Equal(t, 1, p.EmptyCol)
}

func Test_Up_CantMoveZeroIfItIsAtRow0(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 0, 3}, {4, 2, 5}, {6, 7, 8}},
		EmptyRow: 0,
		EmptyCol: 1,
	}
	err := p.Up()
	assert.NotNil(t, err)
	assert.Equal(t, [][]int{{1, 0, 3}, {4, 2, 5}, {6, 7, 8}}, p.Table)
	assert.Equal(t, 0, p.EmptyRow)
	assert.Equal(t, 1, p.EmptyCol)
}

func Test_Right_IncrementsMoveCount(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 0, 5}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 1,
	}

	err := p.Right()
	assert.NoError(t, err)
	assert.Equal(t, 1, p.MoveCount)
}

func Test_Down(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 0, 5}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 1,
	}
	err := p.Down()
	assert.Nil(t, err)
	assert.Equal(t, [][]int{{1, 2, 3}, {4, 7, 5}, {6, 0, 8}}, p.Table)
	assert.Equal(t, 2, p.EmptyRow)
	assert.Equal(t, 1, p.EmptyCol)
}

func Test_Down_CantMoveZeroIfItIsAtRow2(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 7, 5}, {6, 0, 8}},
		EmptyRow: 2,
		EmptyCol: 1,
	}
	err := p.Down()
	assert.NotNil(t, err)
	assert.Equal(t, [][]int{{1, 2, 3}, {4, 7, 5}, {6, 0, 8}}, p.Table)
	assert.Equal(t, 2, p.EmptyRow)
	assert.Equal(t, 1, p.EmptyCol)
}

func Test_Left(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 0, 5}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 1,
	}
	err := p.Left()
	assert.Nil(t, err)
	assert.Equal(t, [][]int{{1, 2, 3}, {0, 4, 5}, {6, 7, 8}}, p.Table)
	assert.Equal(t, 1, p.EmptyRow)
	assert.Equal(t, 0, p.EmptyCol)
}

func Test_Left_CantMoveZeroIfItIsAtCol0(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {0, 4, 5}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 0,
	}
	err := p.Left()
	assert.NotNil(t, err)
	assert.Equal(t, [][]int{{1, 2, 3}, {0, 4, 5}, {6, 7, 8}}, p.Table)
	assert.Equal(t, 1, p.EmptyRow)
	assert.Equal(t, 0, p.EmptyCol)
}

func Test_Right(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 0, 5}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 1,
	}
	err := p.Right()
	assert.Nil(t, err)
	assert.Equal(t, [][]int{{1, 2, 3}, {4, 5, 0}, {6, 7, 8}}, p.Table)
	assert.Equal(t, 1, p.EmptyRow)
	assert.Equal(t, 2, p.EmptyCol)
}

func Test_Right_CantMoveZeroIfItIsAtCol2(t *testing.T) {
	p := core.Play{
		Rows:     3,
		Cols:     3,
		Table:    [][]int{{1, 2, 3}, {4, 5, 0}, {6, 7, 8}},
		EmptyRow: 1,
		EmptyCol: 2,
	}
	err := p.Right()
	assert.NotNil(t, err)
	assert.Equal(t, [][]int{{1, 2, 3}, {4, 5, 0}, {6, 7, 8}}, p.Table)
	assert.Equal(t, 1, p.EmptyRow)
	assert.Equal(t, 2, p.EmptyCol)
}
