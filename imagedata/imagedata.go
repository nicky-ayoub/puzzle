// Package imagedata defines prepared image data shared by image loaders and games.
package imagedata

import "image"

// ImageSet contains a source image, its tiles, and their dimensions.
type ImageSet struct {
	Image image.Image
	Tiles []image.Image
	Size  image.Point
	TSize image.Point
}
