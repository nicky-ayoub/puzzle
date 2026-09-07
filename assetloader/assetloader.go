// Package assetloader loads puzzle images and slices them into board tiles.
package assetloader

import (
	"fmt"
	"image"

	// Register JPEG image formats for decoding.
	_ "image/jpeg"
	// Register PNG image format for decoding.
	_ "image/png"

	"github.com/golangFame/imageslicer"
)

// ImageSet contains the source image and the tiles derived from it.
type ImageSet struct {
	Image image.Image
	Tiles []image.Image
	Size  image.Point
	TSize image.Point
}

// Load decodes an image file and slices it into rows by cols tiles.
func Load(path string, rows, cols int) (ImageSet, error) {
	img, err := imageslicer.GetImageFromPath(path)
	if err != nil {
		return ImageSet{}, err
	}

	tiles := imageslicer.Slice(img, imageslicer.Grid{uint(rows), uint(cols)})
	if len(tiles) == 0 {
		return ImageSet{}, fmt.Errorf("no tiles generated for image %s", path)
	}

	return ImageSet{
		Image: img,
		Tiles: tiles,
		Size:  img.Bounds().Size(),
		TSize: tiles[0].Bounds().Size(),
	}, nil
}
