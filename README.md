# puzzle

Puzzle game in Go

## Dependencies
- Go 1.22
- [Ebiten](https://github.com/hajimehoshi/ebiten/v2)

## Image scaling

Images are automatically scaled without distortion when they are larger than the current window or fullscreen viewport. Smaller images remain at their natural size; upscaling is not supported. The board always uses the smallest scale needed to fit both dimensions while preserving its aspect ratio.

The initial window uses the current display dimensions to apply the same fit behavior immediately; fullscreen does not require a separate scaling rule.

When `--image` is omitted, the first supported image in the sorted `--image-dir` catalog is used. For example:

```sh
go run . --image /path/to/image.jpg
```

The `Next image` action reads supported image files from the top level of `assets/` by default. Use `--image-dir` to select another folder, or set `PUZZLE_IMAGE_DIR`:

```sh
go run . --image-dir /path/to/images
```

![Game image](game.jpeg)
