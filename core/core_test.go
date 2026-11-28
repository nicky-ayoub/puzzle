package core_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"puzzle/assetloader"
	"puzzle/core"

	"github.com/golangFame/imageslicer"
	"github.com/stretchr/testify/assert"
)

func testImagePath(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 30, 30))); err != nil {
		t.Fatal(err)
	}
	return path
}

func testImageAssets(t *testing.T, rows, cols int) assetloader.ImageSet {
	t.Helper()
	imageSet, err := assetloader.Load(testImagePath(t), rows, cols)
	if err != nil {
		t.Fatal(err)
	}
	return assetloader.ImageSet{
		Image: imageSet.Image,
		Tiles: imageSet.Tiles,
		Size:  imageSet.Size,
		TSize: imageSet.TSize,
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
	for _, mode := range []core.GameType{core.SliderMode, core.ClassicMode} {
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

func Test_NormalizeGameType_AllowsSliderAndClassic(t *testing.T) {
	mode, err := core.NormalizeGameType("slider")
	assert.NoError(t, err)
	assert.Equal(t, core.SliderMode, mode)

	mode, err = core.NormalizeGameType("classic")
	assert.NoError(t, err)
	assert.Equal(t, core.ClassicMode, mode)

	_, err = core.NormalizeGameType("unknown")
	assert.Error(t, err)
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
	_, err := core.NewPlay(assetloader.ImageSet{}, 2, 3, core.SliderMode)
	assert.Error(t, err)

	_, err = core.NewPlay(assetloader.ImageSet{}, 3, 16, core.SliderMode)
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
