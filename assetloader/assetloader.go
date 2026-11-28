// Package assetloader loads puzzle images and slices them into board tiles.
package assetloader

import (
	"fmt"

	// Register JPEG image formats for decoding.
	_ "image/jpeg"
	// Register PNG image format for decoding.
	_ "image/png"

	"github.com/golangFame/imageslicer"

	"puzzle/imagedata"
)

// Load decodes an image file and slices it into rows by cols tiles.
func Load(path string, rows, cols int) (imagedata.ImageSet, error) {
	img, err := imageslicer.GetImageFromPath(path)
	if err != nil {
		return imagedata.ImageSet{}, err
	}

	tiles := imageslicer.Slice(img, imageslicer.Grid{uint(rows), uint(cols)})
	if len(tiles) == 0 {
		return imagedata.ImageSet{}, fmt.Errorf("no tiles generated for image %s", path)
	}

	return imagedata.ImageSet{
		Image: img,
		Tiles: tiles,
		Size:  img.Bounds().Size(),
		TSize: tiles[0].Bounds().Size(),
	}, nil
}
